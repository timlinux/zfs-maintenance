// Copyright (c) 2025 ZFS Status Panel Contributors

package zfs

import (
	"testing"
)

func TestMonitor(t *testing.T) {
	monitor := NewMonitor()
	if monitor == nil {
		t.Fatal("NewMonitor() returned nil")
	}
}

func TestParseSize(t *testing.T) {
	monitor := NewMonitor()

	tests := []struct {
		input    string
		expected uint64
	}{
		{"1K", 1024},
		{"1M", 1024 * 1024},
		{"1G", 1024 * 1024 * 1024},
		{"1T", 1024 * 1024 * 1024 * 1024},
		{"1.5G", 1536 * 1024 * 1024},
		{"100", 100},
		{"-", 0},
		{"", 0},
	}

	for _, test := range tests {
		result := monitor.parseSize(test.input)
		if result != test.expected {
			t.Errorf("parseSize(%q) = %d, expected %d", test.input, result, test.expected)
		}
	}
}

func TestMaintenanceManager(t *testing.T) {
	manager := NewMaintenanceManager()
	if manager == nil {
		t.Fatal("NewMaintenanceManager() returned nil")
	}
}
