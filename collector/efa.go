package collector

import (
	"log/slog"
	"sync"
	"time"

	"github.com/dmonakhov/efa-exporter/config"
	"github.com/dmonakhov/efa-exporter/sysfs"
	"github.com/prometheus/client_golang/prometheus"
)

const defaultNamespace = "efa"

type EFACollector struct {
	config    *config.Config
	reader    *sysfs.Reader
	namespace string

	mu              sync.Mutex
	lastCollectTime time.Time
	cachedDevices   []sysfs.Device

	deviceInfo *prometheus.Desc
}

func NewEFACollector(cfg *config.Config, reader *sysfs.Reader) *EFACollector {
	c := &EFACollector{
		config:    cfg,
		reader:    reader,
		namespace: defaultNamespace,
	}

	if cfg.MetricsPrefix != "" {
		c.namespace = cfg.MetricsPrefix
	}

	if cfg.EnableDeviceInfo {
		c.deviceInfo = prometheus.NewDesc(
			c.metricName("device_info"),
			"EFA device information",
			[]string{"device", "fw_ver"}, nil,
		)
	}

	return c
}

func (c *EFACollector) metricName(name string) string {
	if c.config.MetricsPrefix != "" {
		return c.namespace + name
	}
	return prometheus.BuildFQName(c.namespace, "hw", name)
}

func (c *EFACollector) Describe(ch chan<- *prometheus.Desc) {
	// We use dynamic metrics, so we only describe the device_info if enabled
	if c.deviceInfo != nil {
		ch <- c.deviceInfo
	}
}

func (c *EFACollector) Collect(ch chan<- prometheus.Metric) {
	devices, err := c.getDevices()
	if err != nil {
		slog.Error("Failed to read EFA devices", "error", err)
		return
	}

	slog.Debug("Collect called", "devices", len(devices))

	labelNames := []string{"device"}
	if c.config.EnablePortLabel {
		labelNames = append(labelNames, "port")
	}

	// Track which counters we've seen for dynamic desc creation
	seenCounters := make(map[string]*prometheus.Desc)
	exported := 0

	for _, device := range devices {
		labelValues := []string{device.Name}
		if c.config.EnablePortLabel {
			labelValues = append(labelValues, device.Port)
		}

		// Export device info if enabled
		if c.deviceInfo != nil {
			ch <- prometheus.MustNewConstMetric(
				c.deviceInfo,
				prometheus.GaugeValue,
				1,
				device.Name, device.FwVersion,
			)
		}

		// Export hw_counters
		for counterName, value := range device.Counters {
			if !c.config.ShouldExport(counterName) {
				continue
			}

			desc, ok := seenCounters[counterName]
			if !ok {
				desc = prometheus.NewDesc(
					c.metricName(counterName),
					"EFA hardware counter: "+counterName,
					labelNames, nil,
				)
				seenCounters[counterName] = desc
			}

			ch <- prometheus.MustNewConstMetric(
				desc,
				prometheus.CounterValue,
				float64(value),
				labelValues...,
			)
			exported++
		}
	}

	slog.Debug("Collect done", "devices", len(devices), "metrics_exported", exported)
}

func (c *EFACollector) getDevices() ([]sysfs.Device, error) {
	if c.config.CollectInterval <= 0 {
		return c.reader.ReadDevices()
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	interval := time.Duration(c.config.CollectInterval) * time.Millisecond

	if now.Sub(c.lastCollectTime) >= interval || c.cachedDevices == nil {
		devices, err := c.reader.ReadDevices()
		if err != nil {
			return nil, err
		}
		c.cachedDevices = devices
		c.lastCollectTime = now
	}

	return c.cachedDevices, nil
}
