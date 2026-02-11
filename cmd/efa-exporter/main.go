package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/alecthomas/kingpin/v2"
	"github.com/dmonakhov/efa-exporter/collector"
	"github.com/dmonakhov/efa-exporter/config"
	"github.com/dmonakhov/efa-exporter/sysfs"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	version = "dev"
)

func main() {
	var (
		port = kingpin.Flag("port", "HTTP listen port").
			Default("9101").
			Envar("EFA_EXPORTER_PORT").
			Int()
		metricsPath = kingpin.Flag("metrics-path", "Path for metrics endpoint").
			Default("/metrics").
			Envar("EFA_EXPORTER_METRICS_PATH").
			String()
		metricsPrefix = kingpin.Flag("metrics-prefix", "Prefix for metric names (e.g. node_amazonefa_ for drop-in replacement)").
			Default("").
			Envar("EFA_EXPORTER_METRICS_PREFIX").
			String()
		include = kingpin.Flag("include", "Comma-separated counter names to include (empty = all)").
			Default("").
			Envar("EFA_EXPORTER_INCLUDE").
			String()
		exclude = kingpin.Flag("exclude", "Comma-separated counter names to exclude").
			Default("").
			Envar("EFA_EXPORTER_EXCLUDE").
			String()
		collectInterval = kingpin.Flag("collect-interval", "Interval between collections in ms").
			Default("30000").
			Envar("EFA_EXPORTER_INTERVAL").
			Int()
		enablePortLabel = kingpin.Flag("enable-port-label", "Add port label to metrics").
			Default("false").
			Envar("EFA_EXPORTER_PORT_LABEL").
			Bool()
		enableDeviceInfo = kingpin.Flag("enable-device-info", "Export efa_device_info metric").
			Default("false").
			Envar("EFA_EXPORTER_DEVICE_INFO").
			Bool()
		debug = kingpin.Flag("debug", "Enable debug logging").
			Default("false").
			Envar("EFA_EXPORTER_DEBUG").
			Bool()
	)

	kingpin.Version(version)
	kingpin.HelpFlag.Short('h')
	kingpin.Parse()

	cfg := config.New(*port, *metricsPath, *metricsPrefix, *include, *exclude, *collectInterval, *enablePortLabel, *enableDeviceInfo, *debug)

	if cfg.Debug {
		slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug})))
	}

	slog.Info("Starting EFA exporter",
		"version", version,
		"port", cfg.Port,
		"metrics_path", cfg.MetricsPath,
		"collect_interval_ms", cfg.CollectInterval,
	)

	if len(cfg.Include) > 0 {
		slog.Info("Include filter", "counters", cfg.Include)
	}
	if len(cfg.Exclude) > 0 {
		slog.Info("Exclude filter", "counters", cfg.Exclude)
	}

	reader := sysfs.NewReader()

	// Probe devices at startup to give early feedback
	devices, err := reader.ReadDevices()
	if err != nil {
		slog.Error("Failed to read sysfs", "path", "/sys/class/infiniband", "error", err)
	} else if len(devices) == 0 {
		slog.Warn("No EFA devices found at /sys/class/infiniband")
	} else {
		// Count unique counter names across all devices
		counterSet := make(map[string]struct{})
		for _, d := range devices {
			for name := range d.Counters {
				counterSet[name] = struct{}{}
			}
		}
		slog.Info("Discovered EFA devices", "devices", len(devices), "counters", len(counterSet))
		for _, d := range devices {
			slog.Debug("Device",
				"name", d.Name,
				"port", d.Port,
				"fw_ver", d.FwVersion,
				"counters", len(d.Counters),
			)
		}
	}

	efaCollector := collector.NewEFACollector(cfg, reader)

	registry := prometheus.NewRegistry()
	registry.MustRegister(efaCollector)

	http.Handle(cfg.MetricsPath, promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`<html>
<head><title>EFA Exporter</title></head>
<body>
<h1>EFA Exporter</h1>
<p><a href="` + cfg.MetricsPath + `">Metrics</a></p>
</body>
</html>`))
	})

	addr := fmt.Sprintf(":%d", cfg.Port)
	slog.Info("Listening", "address", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		slog.Error("HTTP server error", "error", err)
		os.Exit(1)
	}
}
