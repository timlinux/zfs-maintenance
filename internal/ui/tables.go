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
	width := m.width

	for _, pool := range m.systemInfo.Pools {
		status := string(pool.Status)

		// Responsive capacity formatting
		var capacity string
		if width < 50 {
			// Ultra-compact: just percentage
			capacity = fmt.Sprintf("%.1f%%", pool.Capacity.Percent)
		} else if width < 80 {
			// Compact: percentage and used space
			capacity = fmt.Sprintf("%.1f%% (%s)",
				pool.Capacity.Percent,
				formatSize(pool.Capacity.Used))
		} else {
			// Full: percentage and both used/total
			capacity = fmt.Sprintf("%.1f%% (%s/%s)",
				pool.Capacity.Percent,
				formatSize(pool.Capacity.Used),
				formatSize(pool.Capacity.Total))
		}

		// Responsive health formatting
		health := "OK"
		if pool.Health.ReadErrors > 0 || pool.Health.WriteErrors > 0 || pool.Health.CksumErrors > 0 {
			if width < 50 {
				// Ultra-compact: just error indicator
				health = "ERR"
			} else {
				health = fmt.Sprintf("R:%d W:%d C:%d",
					pool.Health.ReadErrors,
					pool.Health.WriteErrors,
					pool.Health.CksumErrors)
			}
		}

		// Responsive scrub formatting
		var scrub string
		if width < 50 && len(m.poolTable.Columns()) <= 4 {
			// Skip scrub column in ultra-compact mode
		} else {
			scrub = string(pool.Scrub.Status)
			if pool.Scrub.Status == models.ScrubInProgress {
				scrub = fmt.Sprintf("%.1f%%", pool.Scrub.Progress)
			} else if pool.Scrub.Status == models.ScrubCompleted && pool.Scrub.EndTime != nil && width > 60 {
				scrub = fmt.Sprintf("Completed %s", pool.Scrub.Duration)
			}
		}

		// Build row based on current column count
		if width < 50 && len(m.poolTable.Columns()) <= 4 {
			rows = append(rows, table.Row{
				pool.Name,
				status,
				capacity,
				health,
			})
		} else {
			rows = append(rows, table.Row{
				pool.Name,
				status,
				capacity,
				health,
				scrub,
			})
		}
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

func (m *Model) updateSnapshotTable() {
	rows := []table.Row{}

	for _, snapshot := range m.systemInfo.Snapshots {
		cloneCount := fmt.Sprintf("%d", len(snapshot.Clones))

		rows = append(rows, table.Row{
			snapshot.Dataset,
			snapshot.Name,
			formatSize(snapshot.Used),
			snapshot.Created.Format("2006-01-02 15:04"),
			cloneCount,
		})
	}

	m.snapshotTable.SetRows(rows)
}

func (m *Model) updateBookmarkTable() {
	rows := []table.Row{}

	for _, bookmark := range m.systemInfo.Bookmarks {
		rows = append(rows, table.Row{
			bookmark.Dataset,
			bookmark.Name,
			bookmark.Created.Format("2006-01-02 15:04"),
			fmt.Sprintf("#%d", bookmark.CreatedTX),
		})
	}

	m.bookmarkTable.SetRows(rows)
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
