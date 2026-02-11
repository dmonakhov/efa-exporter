package sysfs

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	sysClassInfiniband = "/sys/class/infiniband"
)

type Device struct {
	Name      string
	Port      string
	FwVersion string
	Counters  map[string]uint64
}

type Reader struct {
	basePath string
}

func NewReader() *Reader {
	return &Reader{basePath: sysClassInfiniband}
}

func NewReaderWithPath(basePath string) *Reader {
	return &Reader{basePath: basePath}
}

func (r *Reader) ReadDevices() ([]Device, error) {
	entries, err := os.ReadDir(r.basePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil // No infiniband devices
		}
		return nil, err
	}

	var devices []Device
	for _, entry := range entries {
		// Entries in /sys/class/infiniband/ are symlinks, not directories
		if !entry.IsDir() && entry.Type()&os.ModeSymlink == 0 {
			continue
		}
		deviceName := entry.Name()
		devicePath := filepath.Join(r.basePath, deviceName)

		// Read firmware version (optional)
		fwVersion := readFileString(filepath.Join(devicePath, "fw_ver"))

		// Read ports
		portsPath := filepath.Join(devicePath, "ports")
		portEntries, err := os.ReadDir(portsPath)
		if err != nil {
			continue
		}

		for _, portEntry := range portEntries {
			if !portEntry.IsDir() {
				continue
			}
			portName := portEntry.Name()

			// Read hw_counters
			hwCountersPath := filepath.Join(portsPath, portName, "hw_counters")
			counters, err := readHwCounters(hwCountersPath)
			if err != nil {
				continue
			}

			devices = append(devices, Device{
				Name:      deviceName,
				Port:      portName,
				FwVersion: fwVersion,
				Counters:  counters,
			})
		}
	}

	return devices, nil
}

func readHwCounters(path string) (map[string]uint64, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	counters := make(map[string]uint64)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		filePath := filepath.Join(path, name)

		data, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}

		valueStr := strings.TrimSpace(string(data))
		value, err := strconv.ParseUint(valueStr, 10, 64)
		if err != nil {
			continue // Skip non-numeric files
		}

		counters[name] = value
	}

	return counters, nil
}

func readFileString(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}
