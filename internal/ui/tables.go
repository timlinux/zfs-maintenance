// Copyright (c) 2025 ZFS Status Panel Contributors

package ui

import (
	"fmt"
	"strings"

	"zfs-status-panel/internal/models"

	"github.com/charmbracelet/bubbles/table"
)

func (m *Model) updatePoolTable() {
	rows := []table.Row{}

	for _, pool := range m.systemInfo.Pools {
		status := string(pool.Status)
		capacity := fmt.Sprintf("%.1f%% (%s/%s)",
			pool.Capacity.Percent,
			formatSize(pool.Capacity.Used),
			formatSize(pool.Capacity.Total))

		health := "OK"
		if pool.Health.ReadErrors > 0 || pool.Health.WriteErrors > 0 || pool.Health.CksumErrors > 0 {
			health = fmt.Sprintf("R:%d W:%d C:%d",
				pool.Health.ReadErrors,
				pool.Health.WriteErrors,
				pool.Health.CksumErrors)
		}

		scrub := string(pool.Scrub.Status)
		if pool.Scrub.Status == models.ScrubInProgress {
			scrub = fmt.Sprintf("%.1f%%", pool.Scrub.Progress)
		} else if pool.Scrub.Status == models.ScrubCompleted && pool.Scrub.EndTime != nil {
			scrub = fmt.Sprintf("Completed %s", pool.Scrub.Duration)
		}

		rows = append(rows, table.Row{
			pool.Name,
			status,
			capacity,
			health,
			scrub,
		})
	}

	m.poolTable.SetRows(rows)
}

func (m *Model) updateFilesystemTable() {
	rows := []table.Row{}

	for _, fs := range m.systemInfo.Filesystems {
		mountpoint := fs.Mountpoint
		if mountpoint == "-" {
			mountpoint = "not mounted"
		}

		rows = append(rows, table.Row{
			fs.Name,
			formatSize(fs.Used),
			formatSize(fs.Available),
			mountpoint,
		})
	}

	m.fsTable.SetRows(rows)
}

func formatSize(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := uint64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func (m *Model) getPoolStatusColor(status models.PoolStatus) string {
	switch status {
	case models.PoolOnline:
		return "green"
	case models.PoolDegraded:
		return "yellow"
	case models.PoolFaulted:
		return "red"
	case models.PoolOffline:
		return "red"
	default:
		return "gray"
	}
}

func (m *Model) getHealthStatusText(pool models.Pool) string {
	if pool.Health.ReadErrors == 0 && pool.Health.WriteErrors == 0 && pool.Health.CksumErrors == 0 {
		return "Healthy"
	}

	var issues []string
	if pool.Health.ReadErrors > 0 {
		issues = append(issues, fmt.Sprintf("%d read errors", pool.Health.ReadErrors))
	}
	if pool.Health.WriteErrors > 0 {
		issues = append(issues, fmt.Sprintf("%d write errors", pool.Health.WriteErrors))
	}
	if pool.Health.CksumErrors > 0 {
		issues = append(issues, fmt.Sprintf("%d checksum errors", pool.Health.CksumErrors))
	}

	return strings.Join(issues, ", ")
}
