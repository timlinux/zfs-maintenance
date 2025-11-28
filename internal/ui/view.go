// Copyright (c) 2025 ZFS Status Panel Contributors

package ui

import (
	"fmt"
	"strings"

	"zfs-status-panel/internal/models"

	"github.com/charmbracelet/lipgloss"
)

var (
	tabStyle = lipgloss.NewStyle().
			Padding(0, 1).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240"))

	activeTabStyle = lipgloss.NewStyle().
			Padding(0, 1).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("69")).
			Bold(true)

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("69")).
			Padding(1, 0)

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)

	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("46")).
			Bold(true)

	warningStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")).
			Bold(true)

	infoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("39"))

	borderStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(1)
)

func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	tabs := m.renderTabs()
	content := m.renderContent()
	footer := m.renderFooter()

	return lipgloss.JoinVertical(lipgloss.Left, tabs, content, footer)
}

func (m Model) renderTabs() string {
	tabs := []string{}

	tabNames := []string{"Overview", "Pools", "Filesystems", "Maintenance"}
	for i, name := range tabNames {
		if tab(i) == m.activeTab {
			tabs = append(tabs, activeTabStyle.Render(name))
		} else {
			tabs = append(tabs, tabStyle.Render(name))
		}
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
}

func (m Model) renderContent() string {
	if m.loading {
		return borderStyle.Width(m.width - 4).Height(m.height - 8).Render("Loading ZFS data...")
	}

	if m.error != "" {
		return borderStyle.Width(m.width - 4).Height(m.height - 8).Render(
			errorStyle.Render("Error: ") + m.error)
	}

	switch m.activeTab {
	case overviewTab:
		return m.renderOverview()
	case poolsTab:
		return m.renderPools()
	case filesystemsTab:
		return m.renderFilesystems()
	case maintenanceTab:
		return m.renderMaintenance()
	}

	return ""
}

func (m Model) renderOverview() string {
	if m.systemInfo == nil {
		return borderStyle.Width(m.width - 4).Height(m.height - 8).Render("No data available")
	}

	var content strings.Builder

	content.WriteString(titleStyle.Render("ZFS System Overview"))
	content.WriteString("\n\n")

	content.WriteString(fmt.Sprintf("Last Updated: %s\n",
		m.systemInfo.LastRefresh.Format("15:04:05")))
	content.WriteString("\n")

	content.WriteString("Pools:\n")
	for _, pool := range m.systemInfo.Pools {
		status := pool.Status
		var statusStyle lipgloss.Style
		switch status {
		case models.PoolOnline:
			statusStyle = successStyle
		case models.PoolDegraded:
			statusStyle = warningStyle
		default:
			statusStyle = errorStyle
		}

		content.WriteString(fmt.Sprintf("  %s: %s (%.1f%% used)\n",
			pool.Name,
			statusStyle.Render(string(status)),
			pool.Capacity.Percent))

		if pool.Health.ReadErrors > 0 || pool.Health.WriteErrors > 0 || pool.Health.CksumErrors > 0 {
			content.WriteString(fmt.Sprintf("    Errors: R:%d W:%d C:%d\n",
				pool.Health.ReadErrors,
				pool.Health.WriteErrors,
				pool.Health.CksumErrors))
		}

		if pool.Scrub.Status == models.ScrubInProgress {
			content.WriteString(fmt.Sprintf("    Scrub: %.1f%% complete\n",
				pool.Scrub.Progress))
		} else if pool.Scrub.Status == models.ScrubCompleted {
			content.WriteString("    Last scrub: completed\n")
		}
	}

	content.WriteString("\n")
	content.WriteString(fmt.Sprintf("Filesystems: %d total\n", len(m.systemInfo.Filesystems)))

	if len(m.systemInfo.IOStats) > 0 {
		content.WriteString("\nI/O Statistics:\n")
		for _, stat := range m.systemInfo.IOStats {
			content.WriteString(fmt.Sprintf("  %s: %d/%d ops/s, %s/%s/s\n",
				stat.Pool,
				stat.ReadOps,
				stat.WriteOps,
				formatSize(stat.ReadBW),
				formatSize(stat.WriteBW)))
		}
	}

	return borderStyle.Width(m.width - 4).Height(m.height - 8).Render(content.String())
}

func (m Model) renderPools() string {
	var content strings.Builder

	content.WriteString(titleStyle.Render("ZFS Pools"))
	content.WriteString("\n\n")
	content.WriteString(infoStyle.Render("Use 's' to start scrub, 't' to trim selected pool"))
	content.WriteString("\n\n")
	content.WriteString(m.poolTable.View())

	return borderStyle.Width(m.width - 4).Height(m.height - 8).Render(content.String())
}

func (m Model) renderFilesystems() string {
	var content strings.Builder

	content.WriteString(titleStyle.Render("ZFS Filesystems"))
	content.WriteString("\n\n")
	content.WriteString(m.fsTable.View())

	return borderStyle.Width(m.width - 4).Height(m.height - 8).Render(content.String())
}

func (m Model) renderMaintenance() string {
	var content strings.Builder

	content.WriteString(titleStyle.Render("ZFS Maintenance"))
	content.WriteString("\n\n")

	if m.systemInfo == nil || len(m.systemInfo.Pools) == 0 {
		content.WriteString("No pools available for maintenance")
		return borderStyle.Width(m.width - 4).Height(m.height - 8).Render(content.String())
	}

	content.WriteString("Available Maintenance Operations:\n\n")

	for i, pool := range m.systemInfo.Pools {
		content.WriteString(fmt.Sprintf("%d. Pool: %s\n", i+1, pool.Name))
		content.WriteString(fmt.Sprintf("   Status: %s\n", string(pool.Status)))

		switch pool.Scrub.Status {
		case models.ScrubNone:
			content.WriteString("   Scrub: " + infoStyle.Render("Available") + "\n")
		case models.ScrubInProgress:
			content.WriteString(fmt.Sprintf("   Scrub: %s (%.1f%%)\n",
				warningStyle.Render("In Progress"), pool.Scrub.Progress))
		case models.ScrubCompleted:
			content.WriteString("   Scrub: " + successStyle.Render("Completed") + "\n")
		}

		if pool.Health.ReadErrors > 0 || pool.Health.WriteErrors > 0 || pool.Health.CksumErrors > 0 {
			content.WriteString(fmt.Sprintf("   Health: %s\n",
				errorStyle.Render(m.getHealthStatusText(pool))))
		} else {
			content.WriteString("   Health: " + successStyle.Render("Good") + "\n")
		}

		content.WriteString("\n")
	}

	content.WriteString("Commands:\n")
	content.WriteString("  s - Start scrub on selected pool\n")
	content.WriteString("  t - Trim selected pool\n")
	content.WriteString("  r - Refresh data\n")

	return borderStyle.Width(m.width - 4).Height(m.height - 8).Render(content.String())
}

func (m Model) renderFooter() string {
	left := "ZFS Status Panel v0.1.0"

	var right string
	if !m.lastUpdate.IsZero() {
		right = fmt.Sprintf("Updated: %s", m.lastUpdate.Format("15:04:05"))
	}

	center := "Tab/Shift+Tab: Navigate | r: Refresh | q: Quit"

	footerWidth := m.width
	leftWidth := lipgloss.Width(left)
	centerWidth := lipgloss.Width(center)
	rightWidth := lipgloss.Width(right)

	padding1 := (footerWidth - leftWidth - centerWidth - rightWidth) / 2
	padding2 := footerWidth - leftWidth - centerWidth - rightWidth - padding1

	if padding1 < 0 {
		padding1 = 0
	}
	if padding2 < 0 {
		padding2 = 0
	}

	return lipgloss.JoinHorizontal(lipgloss.Bottom,
		left,
		strings.Repeat(" ", padding1),
		center,
		strings.Repeat(" ", padding2),
		right,
	)
}
