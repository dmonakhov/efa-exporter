package config

import (
	"strings"
)

type Config struct {
	Port            int
	MetricsPath     string
	MetricsPrefix   string
	Include         []string
	Exclude         []string
	CollectInterval int // milliseconds, 0 = every scrape
	EnablePortLabel  bool
	EnableDeviceInfo bool
	Debug            bool

	includeSet map[string]struct{}
	excludeSet map[string]struct{}
}

func New(port int, metricsPath, metricsPrefix string, include, exclude string, collectInterval int, enablePortLabel, enableDeviceInfo, debug bool) *Config {
	c := &Config{
		Port:             port,
		MetricsPath:      metricsPath,
		MetricsPrefix:    metricsPrefix,
		CollectInterval:  collectInterval,
		EnablePortLabel:  enablePortLabel,
		EnableDeviceInfo: enableDeviceInfo,
		Debug:            debug,
		includeSet:       make(map[string]struct{}),
		excludeSet:       make(map[string]struct{}),
	}

	if include != "" {
		for _, name := range strings.Split(include, ",") {
			name = strings.TrimSpace(name)
			if name != "" {
				c.Include = append(c.Include, name)
				c.includeSet[name] = struct{}{}
			}
		}
	}

	if exclude != "" {
		for _, name := range strings.Split(exclude, ",") {
			name = strings.TrimSpace(name)
			if name != "" {
				c.Exclude = append(c.Exclude, name)
				c.excludeSet[name] = struct{}{}
			}
		}
	}

	return c
}

func (c *Config) ShouldExport(counterName string) bool {
	// If exclude list contains counter, skip it
	if _, excluded := c.excludeSet[counterName]; excluded {
		return false
	}

	// If include list is empty, export all (that aren't excluded)
	if len(c.includeSet) == 0 {
		return true
	}

	// Otherwise, only export if in include list
	_, included := c.includeSet[counterName]
	return included
}
