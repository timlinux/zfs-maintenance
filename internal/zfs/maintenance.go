// Copyright (c) 2025 ZFS Status Panel Contributors

package zfs

import (
	"fmt"
	"os/exec"
	"strings"
)

type MaintenanceManager struct{}

func NewMaintenanceManager() *MaintenanceManager {
	return &MaintenanceManager{}
}

func (m *MaintenanceManager) StartScrub(poolName string) error {
	cmd := exec.Command("zpool", "scrub", poolName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to start scrub on pool %s: %w\nOutput: %s", poolName, err, string(output))
	}
	return nil
}

func (m *MaintenanceManager) StopScrub(poolName string) error {
	cmd := exec.Command("zpool", "scrub", "-s", poolName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to stop scrub on pool %s: %w\nOutput: %s", poolName, err, string(output))
	}
	return nil
}

func (m *MaintenanceManager) TrimPool(poolName string) error {
	cmd := exec.Command("zpool", "trim", poolName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to trim pool %s: %w\nOutput: %s", poolName, err, string(output))
	}
	return nil
}

func (m *MaintenanceManager) CheckPrivileges() error {
	cmd := exec.Command("zpool", "list")
	err := cmd.Run()
	if err != nil {
		if strings.Contains(err.Error(), "permission denied") {
			return fmt.Errorf("insufficient privileges: ZFS commands require root access")
		}
		return fmt.Errorf("failed to check ZFS access: %w", err)
	}
	return nil
}

func (m *MaintenanceManager) ClearErrors(poolName string) error {
	cmd := exec.Command("zpool", "clear", poolName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to clear errors on pool %s: %w\nOutput: %s", poolName, err, string(output))
	}
	return nil
}

func (m *MaintenanceManager) ExportPool(poolName string) error {
	cmd := exec.Command("zpool", "export", poolName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to export pool %s: %w\nOutput: %s", poolName, err, string(output))
	}
	return nil
}

func (m *MaintenanceManager) ImportPool(poolName string) error {
	cmd := exec.Command("zpool", "import", poolName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to import pool %s: %w\nOutput: %s", poolName, err, string(output))
	}
	return nil
}

func (m *MaintenanceManager) GetHistory(poolName string) (string, error) {
	cmd := exec.Command("zpool", "history", poolName)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get history for pool %s: %w", poolName, err)
	}
	return string(output), nil
}
