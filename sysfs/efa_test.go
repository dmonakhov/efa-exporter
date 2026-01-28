package sysfs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadDevices(t *testing.T) {
	// Create temp directory structure mimicking sysfs
	tmpDir, err := os.MkdirTemp("", "efa-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create device structure: tmpDir/rdmap16s27/ports/1/hw_counters/
	device := "rdmap16s27"
	hwCountersPath := filepath.Join(tmpDir, device, "ports", "1", "hw_counters")
	if err := os.MkdirAll(hwCountersPath, 0755); err != nil {
		t.Fatal(err)
	}

	// Create fw_ver file
	fwVerPath := filepath.Join(tmpDir, device, "fw_ver")
	if err := os.WriteFile(fwVerPath, []byte("1.2.3\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Create counter files
	counters := map[string]string{
		"tx_bytes":       "123456789",
		"rx_bytes":       "987654321",
		"tx_pkts":        "1000",
		"rx_pkts":        "2000",
		"retrans_pkts":   "42",
		"lifespan":       "3600",
	}
	for name, value := range counters {
		path := filepath.Join(hwCountersPath, name)
		if err := os.WriteFile(path, []byte(value+"\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// Test reader
	reader := NewReaderWithPath(tmpDir)
	devices, err := reader.ReadDevices()
	if err != nil {
		t.Fatal(err)
	}

	if len(devices) != 1 {
		t.Fatalf("expected 1 device, got %d", len(devices))
	}

	d := devices[0]
	if d.Name != device {
		t.Errorf("expected device name %q, got %q", device, d.Name)
	}
	if d.Port != "1" {
		t.Errorf("expected port %q, got %q", "1", d.Port)
	}
	if d.FwVersion != "1.2.3" {
		t.Errorf("expected fw_ver %q, got %q", "1.2.3", d.FwVersion)
	}

	// Check counters
	if len(d.Counters) != len(counters) {
		t.Errorf("expected %d counters, got %d", len(counters), len(d.Counters))
	}

	if d.Counters["tx_bytes"] != 123456789 {
		t.Errorf("expected tx_bytes=123456789, got %d", d.Counters["tx_bytes"])
	}
	if d.Counters["retrans_pkts"] != 42 {
		t.Errorf("expected retrans_pkts=42, got %d", d.Counters["retrans_pkts"])
	}
}

func TestReadDevicesNoPath(t *testing.T) {
	reader := NewReaderWithPath("/nonexistent/path")
	devices, err := reader.ReadDevices()
	if err != nil {
		t.Fatal(err)
	}
	if devices != nil {
		t.Errorf("expected nil devices for nonexistent path, got %v", devices)
	}
}

func TestReadDevicesMultiple(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "efa-test-multi")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create 3 devices
	deviceNames := []string{"rdmap16s27", "rdmap32s27", "rdmap48s27"}
	for _, device := range deviceNames {
		hwCountersPath := filepath.Join(tmpDir, device, "ports", "1", "hw_counters")
		if err := os.MkdirAll(hwCountersPath, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(hwCountersPath, "tx_bytes"), []byte("100"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	reader := NewReaderWithPath(tmpDir)
	devices, err := reader.ReadDevices()
	if err != nil {
		t.Fatal(err)
	}

	if len(devices) != 3 {
		t.Fatalf("expected 3 devices, got %d", len(devices))
	}
}
