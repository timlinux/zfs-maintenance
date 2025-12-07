// Copyright (c) 2025 ZFS Status Panel Contributors

package ui

import (
	"fmt"
	"math"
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

	tabNames := []string{"Overview", "Pools", "Filesystems", "Snapshots", "Maintenance"}
	for i, name := range tabNames {
		if tab(i) == m.activeTab {
			tabs = append(tabs, activeTabStyle.Render(name))
		} else {
			tabs = append(tabs, tabStyle.Render(name))
		}
	}

	// Add view toggle indicator
	viewMode := "Enhanced"
	if !m.useEnhancedView {
		viewMode = "Basic"
	}
	viewIndicator := lipgloss.NewStyle().
		Foreground(lipgloss.Color("69")).
		Italic(true).
		Render(fmt.Sprintf("  [v: %s]", viewMode))

	return lipgloss.JoinHorizontal(lipgloss.Top,
		lipgloss.JoinHorizontal(lipgloss.Top, tabs...),
		viewIndicator)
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
	case snapshotsTab:
		return m.renderSnapshots()
	case maintenanceTab:
		return m.renderMaintenance()
	}

	return ""
}

func (m Model) renderOverview() string {
	if m.systemInfo == nil {
		return borderStyle.Width(m.width - 4).Height(m.height - 8).Render("No data available")
	}

	if m.useEnhancedView {
		return m.renderEnhancedOverview()
	}

	// Use the basic overview helper function
	return m.renderBasicOverview()
}

func (m Model) renderEnhancedOverview() string {
	width := m.width
	height := m.height - 8

	// Responsive fallback - use basic view for very narrow terminals
	if width < 60 {
		// Fall back to basic view for narrow terminals
		return m.renderBasicOverview()
	}

	// For medium width terminals (60-100), use simplified enhanced view
	if width < 100 {
		return m.renderSimplifiedEnhancedOverview()
	}

	// Create a rich, graphical layout with multiple panels
	var content strings.Builder

	// Top section: System status banner
	systemStatus := createAdvancedSystemStatus(m.systemInfo.LastRefresh, width)
	content.WriteString(systemStatus)
	content.WriteString("\n")

	// Calculate responsive column widths for main content
	// Use vertical layout for narrower screens
	if width < 120 {
		return m.renderVerticalEnhancedOverview()
	}

	leftColumn := width / 3
	rightColumn := width - leftColumn

	var leftContent, rightContent strings.Builder

	// Left column: Pool capacity displays with advanced graphics
	if len(m.systemInfo.Pools) > 0 {
		for i, pool := range m.systemInfo.Pools {
			if i > 0 {
				leftContent.WriteString("\n")
			}
			capacityWidget := createAdvancedCapacityWidget(pool.Capacity, leftColumn, pool.Name)
			leftContent.WriteString(capacityWidget)

			// Show all pools, but limit display space for many pools
			if i >= 3 && len(m.systemInfo.Pools) > 4 {
				remainingCount := len(m.systemInfo.Pools) - i - 1
				if remainingCount > 0 {
					leftContent.WriteString("\n")
					moreStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Italic(true)
					leftContent.WriteString(moreStyle.Render(fmt.Sprintf("  ... and %d more pools", remainingCount)))
				}
				break
			}
		}
	}

	// Right column: Health status and I/O metrics
	if len(m.systemInfo.Pools) > 0 {
		// Show health summary for all pools
		healthSummaryWidget := createPoolHealthSummaryWidget(m.systemInfo.Pools, rightColumn)
		rightContent.WriteString(healthSummaryWidget)

		if len(m.systemInfo.IOStats) > 0 {
			rightContent.WriteString("\n")
			ioWidget := createAdvancedIOWidget(m.systemInfo.IOStats, rightColumn)
			rightContent.WriteString(ioWidget)
		}
	}

	// Combine main content columns
	mainContent := lipgloss.JoinHorizontal(lipgloss.Top,
		leftContent.String(),
		rightContent.String())

	content.WriteString(mainContent)

	// Bottom section: Summary statistics with visual flair
	content.WriteString("\n")
	summaryWidget := createSummaryDashboard(m.systemInfo, width)
	content.WriteString(summaryWidget)

	// Apply responsive container styling
	containerStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("#0D1117")).
		Foreground(lipgloss.Color("#F0F6FC")).
		Padding(1).
		Width(width - 2)

	if height > 10 {
		containerStyle = containerStyle.Height(height)
	}

	return containerStyle.Render(content.String())
}

// renderSimplifiedEnhancedOverview creates a simplified enhanced view for medium-width terminals
func (m Model) renderSimplifiedEnhancedOverview() string {
	width := m.width
	height := m.height - 8

	var content strings.Builder

	// Compact system status
	systemStatus := createCompactSystemStatus(m.systemInfo.LastRefresh, width)
	content.WriteString(systemStatus)
	content.WriteString("\n")

	// Single column layout with essential info for all pools
	if len(m.systemInfo.Pools) > 0 {
		for i, pool := range m.systemInfo.Pools {
			if i > 0 {
				content.WriteString("\n")
			}
			capacityWidget := createCompactCapacityWidget(pool.Capacity, width-4, pool.Name)
			content.WriteString(capacityWidget)
			content.WriteString("\n")

			healthWidget := createCompactHealthWidget(pool.Health, pool.Status, width-4)
			content.WriteString(healthWidget)

			// Limit to first 3 pools in simplified view to avoid overcrowding
			if i >= 2 && len(m.systemInfo.Pools) > 3 {
				remainingCount := len(m.systemInfo.Pools) - i - 1
				if remainingCount > 0 {
					content.WriteString("\n")
					moreStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Italic(true)
					content.WriteString(moreStyle.Render(fmt.Sprintf("... and %d more pools", remainingCount)))
				}
				break
			}
		}

		if len(m.systemInfo.IOStats) > 0 {
			content.WriteString("\n")
			ioWidget := createCompactIOWidget(m.systemInfo.IOStats, width-4)
			content.WriteString(ioWidget)
		}
	}

	containerStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("#0D1117")).
		Foreground(lipgloss.Color("#F0F6FC")).
		Padding(1).
		Width(width - 2)

	if height > 5 {
		containerStyle = containerStyle.Height(height)
	}

	return containerStyle.Render(content.String())
}

// renderVerticalEnhancedOverview creates a vertical layout for narrow terminals
func (m Model) renderVerticalEnhancedOverview() string {
	width := m.width
	height := m.height - 8

	var content strings.Builder

	// Minimal header
	header := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#00D7FF")).
		Bold(true).
		Render("⚡ ZFS STATUS")
	content.WriteString(header)
	content.WriteString("\n\n")

	// Stack all components vertically for all pools
	if len(m.systemInfo.Pools) > 0 {
		for i, pool := range m.systemInfo.Pools {
			if i > 0 {
				content.WriteString("\n")
			}

			// Pool name
			poolName := lipgloss.NewStyle().
				Foreground(lipgloss.Color("#4ECDC4")).
				Bold(true).
				Render(fmt.Sprintf("💾 %s", pool.Name))
			content.WriteString(poolName)
			content.WriteString("\n")

			// Capacity bar
			capacityBar := m.createSimpleProgressBar(pool.Capacity.Percent, width-6)
			content.WriteString(fmt.Sprintf("Capacity: %s %.1f%%", capacityBar, pool.Capacity.Percent))
			content.WriteString("\n")

			// Health status
			var statusStyle lipgloss.Style
			var statusIcon string
			switch pool.Status {
			case models.PoolOnline:
				statusStyle = successStyle
				statusIcon = "✅"
			case models.PoolDegraded:
				statusStyle = warningStyle
				statusIcon = "⚠️"
			default:
				statusStyle = errorStyle
				statusIcon = "❌"
			}

			content.WriteString(fmt.Sprintf("Status: %s %s", statusIcon, statusStyle.Render(string(pool.Status))))
			content.WriteString("\n")

			// Limit pools in narrow view to avoid overwhelming display
			if i >= 1 && len(m.systemInfo.Pools) > 2 {
				remainingCount := len(m.systemInfo.Pools) - i - 1
				if remainingCount > 0 {
					content.WriteString("\n")
					moreStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Italic(true)
					content.WriteString(moreStyle.Render(fmt.Sprintf("... and %d more pools", remainingCount)))
				}
				break
			}
		}

		// I/O stats (if available) - show summary for all pools
		if len(m.systemInfo.IOStats) > 0 {
			content.WriteString("\n")
			var totalReadOps, totalWriteOps uint64
			for _, iostat := range m.systemInfo.IOStats {
				totalReadOps += iostat.ReadOps
				totalWriteOps += iostat.WriteOps
			}
			content.WriteString(fmt.Sprintf("Total I/O: %d R/s, %d W/s", totalReadOps, totalWriteOps))
			content.WriteString("\n")
		}
	}

	return borderStyle.Width(width - 4).Height(height).Render(content.String())
}

// createSummaryDashboard creates a visual summary of all ZFS components
func createSummaryDashboard(systemInfo *models.SystemInfo, width int) string {
	var content strings.Builder

	// Dashboard header
	header := lipgloss.NewStyle().
		Foreground(neonPurple).
		Background(darkBg).
		Bold(true).
		Padding(0, 2).
		Border(lipgloss.DoubleBorder()).
		BorderForeground(neonPurple).
		Render("🎯 ZFS ECOSYSTEM DASHBOARD 🎯")

	content.WriteString(lipgloss.NewStyle().Width(width).Align(lipgloss.Center).Render(header))
	content.WriteString("\n\n")

	// Create visual metrics bars
	totalPools := len(systemInfo.Pools)
	totalFS := len(systemInfo.Filesystems)
	totalSnapshots := len(systemInfo.Snapshots)
	totalBookmarks := len(systemInfo.Bookmarks)

	// Calculate percentages for visual bars (relative to some reasonable maximums)
	poolPercent := math.Min(float64(totalPools)*10, 100)        // Max 10 pools = 100%
	fsPercent := math.Min(float64(totalFS)*2, 100)              // Max 50 filesystems = 100%
	snapPercent := math.Min(float64(totalSnapshots)*0.1, 100)   // Max 1000 snapshots = 100%
	bookmarkPercent := math.Min(float64(totalBookmarks)*1, 100) // Max 100 bookmarks = 100%

	metricsContent := createMetricsVisualization([]metricData{
		{"POOLS", totalPools, poolPercent, neonBlue},
		{"FILESYSTEMS", totalFS, fsPercent, neonGreen},
		{"SNAPSHOTS", totalSnapshots, snapPercent, neonYellow},
		{"BOOKMARKS", totalBookmarks, bookmarkPercent, neonPink},
	}, width-6)

	content.WriteString(metricsContent)

	return dataCardStyle.Width(width - 2).Render(content.String())
}

type metricData struct {
	name    string
	count   int
	percent float64
	color   lipgloss.Color
}

// createMetricsVisualization creates a visual representation of metrics
func createMetricsVisualization(metrics []metricData, width int) string {
	var content strings.Builder

	barWidth := (width - 20) / len(metrics) // Distribute width among metrics
	if barWidth < 15 {
		barWidth = 15
	}

	for i, metric := range metrics {
		if i > 0 {
			content.WriteString("  ")
		}

		// Create vertical bar representation
		var column strings.Builder

		// Metric name
		nameStyle := lipgloss.NewStyle().
			Foreground(metric.color).
			Bold(true).
			Width(barWidth).
			Align(lipgloss.Center)

		column.WriteString(nameStyle.Render(metric.name))
		column.WriteString("\n")

		// Visual bar (horizontal representation of vertical bar)
		filled := int((metric.percent / 100.0) * 10) // 10 character height
		for j := 9; j >= 0; j-- {                    // Top to bottom
			if j < (10 - filled) {
				char := lipgloss.NewStyle().Foreground(metric.color).Render("█")
				column.WriteString(lipgloss.NewStyle().Width(barWidth).Align(lipgloss.Center).Render(char))
			} else {
				char := lipgloss.NewStyle().Foreground(lipgloss.Color("#333333")).Render("▒")
				column.WriteString(lipgloss.NewStyle().Width(barWidth).Align(lipgloss.Center).Render(char))
			}
			column.WriteString("\n")
		}

		// Count display
		countStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#CCCCCC")).
			Bold(true).
			Width(barWidth).
			Align(lipgloss.Center)

		column.WriteString(countStyle.Render(fmt.Sprintf("%d", metric.count)))

		content.WriteString(column.String())
	}

	return content.String()
}

// Helper function for basic overview fallback
func (m Model) renderBasicOverview() string {
	var content strings.Builder
	width := m.width

	// Responsive title
	var title string
	if width < 50 {
		title = "ZFS Overview"
	} else {
		title = "ZFS System Overview"
	}

	content.WriteString(titleStyle.Render(title))
	content.WriteString("\n")

	// Last updated indicator (compact for narrow screens)
	lastUpdateStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Italic(true)
	if width < 60 {
		content.WriteString(lastUpdateStyle.Render(fmt.Sprintf("Updated: %s",
			m.systemInfo.LastRefresh.Format("15:04"))))
	} else {
		content.WriteString(lastUpdateStyle.Render(fmt.Sprintf("Last Updated: %s",
			m.systemInfo.LastRefresh.Format("15:04:05"))))
	}
	content.WriteString("\n\n")

	// System Summary Section
	content.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39")).Render("📊 SYSTEM SUMMARY"))
	content.WriteString("\n")
	summaryStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("252")).Padding(0, 2)
	content.WriteString(summaryStyle.Render(fmt.Sprintf("• Pools: %d  • Filesystems: %d  • Snapshots: %d  • Bookmarks: %d",
		len(m.systemInfo.Pools), len(m.systemInfo.Filesystems), len(m.systemInfo.Snapshots), len(m.systemInfo.Bookmarks))))
	content.WriteString("\n\n")

	// Pool Status Section
	content.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39")).Render("💾 POOL STATUS"))
	content.WriteString("\n")

	if len(m.systemInfo.Pools) == 0 {
		content.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Italic(true).Render("  No pools found"))
		content.WriteString("\n")
	}

	for _, pool := range m.systemInfo.Pools {
		// Pool header
		poolHeaderStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("46"))
		content.WriteString(poolHeaderStyle.Render(fmt.Sprintf("  %s", pool.Name)))

		// Status indicator
		var statusStyle lipgloss.Style
		var statusIcon string
		switch pool.Status {
		case models.PoolOnline:
			statusStyle = successStyle
			statusIcon = "✅"
		case models.PoolDegraded:
			statusStyle = warningStyle
			statusIcon = "⚠️"
		default:
			statusStyle = errorStyle
			statusIcon = "❌"
		}

		content.WriteString(fmt.Sprintf(" %s %s", statusIcon, statusStyle.Render(string(pool.Status))))
		content.WriteString("\n")

		// Capacity info with visual bar (responsive width)
		usedPercent := pool.Capacity.Percent
		barWidth := width / 3
		if barWidth < 15 {
			barWidth = 15
		} else if barWidth > 40 {
			barWidth = 40
		}
		capacityBar := m.createSimpleProgressBar(usedPercent, barWidth)

		// Responsive capacity display
		if width < 80 {
			content.WriteString(fmt.Sprintf("    Capacity: %s %.1f%% (%s used)\n",
				capacityBar,
				usedPercent,
				formatSize(pool.Capacity.Used)))
		} else {
			content.WriteString(fmt.Sprintf("    Capacity: %s %.1f%% (%s used / %s total)\n",
				capacityBar,
				usedPercent,
				formatSize(pool.Capacity.Used),
				formatSize(pool.Capacity.Total)))
		}

		// Space available
		availableSpace := formatSize(pool.Capacity.Available)
		freeStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("46"))
		content.WriteString(fmt.Sprintf("    Available: %s\n", freeStyle.Render(availableSpace)))

		// Health status
		if pool.Health.ReadErrors > 0 || pool.Health.WriteErrors > 0 || pool.Health.CksumErrors > 0 {
			errorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
			content.WriteString(fmt.Sprintf("    Health: %s (R:%d W:%d C:%d)\n",
				errorStyle.Render("ERRORS"),
				pool.Health.ReadErrors,
				pool.Health.WriteErrors,
				pool.Health.CksumErrors))
		} else {
			healthyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("46"))
			content.WriteString(fmt.Sprintf("    Health: %s\n", healthyStyle.Render("HEALTHY")))
		}

		// Scrub status
		scrubStatus := m.formatScrubStatus(pool.Scrub)
		content.WriteString(fmt.Sprintf("    Scrub:  %s\n", scrubStatus))

		content.WriteString("\n")
	}

	// I/O Statistics (if available)
	if len(m.systemInfo.IOStats) > 0 {
		content.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39")).Render("📈 I/O ACTIVITY"))
		content.WriteString("\n")

		for _, iostat := range m.systemInfo.IOStats {
			ioStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("252")).Padding(0, 2)
			content.WriteString(ioStyle.Render(fmt.Sprintf("• %s: %d read ops/s, %d write ops/s (%s read, %s write)",
				iostat.Pool, iostat.ReadOps, iostat.WriteOps, formatSize(iostat.ReadBW), formatSize(iostat.WriteBW))))
			content.WriteString("\n")
		}
		content.WriteString("\n")
	}

	// Quick actions reminder
	content.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39")).Render("⚡ QUICK ACTIONS"))
	content.WriteString("\n")
	actionStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("252")).Padding(0, 2)
	content.WriteString(actionStyle.Render("• Press 'v' to toggle enhanced view  • Press 'r' to refresh data"))
	content.WriteString("\n")
	content.WriteString(actionStyle.Render("• Use Tab/Shift+Tab to navigate tabs  • Press 's' to scrub pools"))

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

func (m Model) renderSnapshots() string {
	if m.systemInfo == nil {
		return borderStyle.Width(m.width - 4).Height(m.height - 8).Render("No data available")
	}

	if m.useEnhancedView {
		return m.renderEnhancedSnapshots()
	}

	// Basic snapshot view
	var content strings.Builder

	content.WriteString(titleStyle.Render("ZFS Snapshots & Bookmarks"))
	content.WriteString("\n\n")

	// Summary statistics
	content.WriteString(fmt.Sprintf("Total Snapshots: %d\n", len(m.systemInfo.Snapshots)))
	content.WriteString(fmt.Sprintf("Total Bookmarks: %d\n", len(m.systemInfo.Bookmarks)))
	content.WriteString("\n")

	// Show snapshot table
	content.WriteString("Recent Snapshots:\n")
	content.WriteString(m.snapshotTable.View())

	return borderStyle.Width(m.width - 4).Height(m.height - 8).Render(content.String())
}

func (m Model) renderEnhancedSnapshots() string {
	width := m.width
	height := m.height - 8

	// Use single column for narrow screens
	if width < 80 {
		return m.renderCompactSnapshots()
	}

	// Create two-column layout for wider screens
	leftColumn := width / 2

	var leftContent, rightContent strings.Builder

	// Left column: Snapshot summary and statistics
	summary := m.systemInfo.SnapshotSummary
	bookmarkSummary := m.systemInfo.BookmarkSummary

	snapshotSummaryContent := fmt.Sprintf(
		"📸 Snapshot Summary\n\n"+
			"Total Snapshots: %d\n"+
			"Total Space: %s\n",
		summary.TotalSnapshots,
		formatSize(summary.TotalSpace))

	if !summary.OldestSnapshot.IsZero() && !summary.NewestSnapshot.IsZero() {
		snapshotSummaryContent += fmt.Sprintf(
			"Oldest: %s\n"+
				"Newest: %s\n",
			summary.OldestSnapshot.Format("2006-01-02"),
			summary.NewestSnapshot.Format("2006-01-02"))
	}

	leftContent.WriteString(dataBoxStyle.Width(leftColumn - 2).Render(snapshotSummaryContent))
	leftContent.WriteString("\n")

	bookmarkSummaryContent := fmt.Sprintf(
		"🔖 Bookmark Summary\n\n"+
			"Total Bookmarks: %d\n",
		bookmarkSummary.TotalBookmarks)

	if !bookmarkSummary.OldestBookmark.IsZero() && !bookmarkSummary.NewestBookmark.IsZero() {
		bookmarkSummaryContent += fmt.Sprintf(
			"Oldest: %s\n"+
				"Newest: %s\n",
			bookmarkSummary.OldestBookmark.Format("2006-01-02"),
			bookmarkSummary.NewestBookmark.Format("2006-01-02"))
	}

	leftContent.WriteString(dataBoxStyle.Width(leftColumn - 2).Render(bookmarkSummaryContent))

	// Right column: Tables
	rightContent.WriteString(headerBoxStyle.Render("Recent Snapshots"))
	rightContent.WriteString("\n")
	rightContent.WriteString(m.snapshotTable.View())
	rightContent.WriteString("\n\n")

	rightContent.WriteString(headerBoxStyle.Render("Recent Bookmarks"))
	rightContent.WriteString("\n")
	rightContent.WriteString(m.bookmarkTable.View())

	// Combine columns
	result := lipgloss.JoinHorizontal(
		lipgloss.Top,
		leftContent.String(),
		rightContent.String(),
	)

	return lipgloss.NewStyle().Width(width - 4).Height(height).Render(result)
}

// renderCompactSnapshots creates a single-column snapshot view for narrow screens
func (m Model) renderCompactSnapshots() string {
	width := m.width
	height := m.height - 8

	var content strings.Builder

	// Compact title
	content.WriteString(titleStyle.Render("Snapshots"))
	content.WriteString("\n\n")

	// Summary in compact format
	if m.systemInfo != nil {
		summary := m.systemInfo.SnapshotSummary
		bookmarkSummary := m.systemInfo.BookmarkSummary

		summaryText := fmt.Sprintf("📸 Snapshots: %d  🔖 Bookmarks: %d",
			summary.TotalSnapshots, bookmarkSummary.TotalBookmarks)

		if width > 60 && summary.TotalSpace > 0 {
			summaryText += fmt.Sprintf("  💾 Total: %s", formatSize(summary.TotalSpace))
		}

		content.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("39")).Render(summaryText))
		content.WriteString("\n\n")
	}

	// Show table
	content.WriteString("Recent Snapshots:")
	content.WriteString("\n")
	content.WriteString(m.snapshotTable.View())

	return borderStyle.Width(width - 4).Height(height).Render(content.String())
}

// createSimpleProgressBar creates a simple ASCII progress bar
func (m Model) createSimpleProgressBar(percent float64, width int) string {
	if width < 5 {
		width = 5
	}

	filled := int(float64(width) * percent / 100.0)
	if filled > width {
		filled = width
	}

	var bar strings.Builder
	bar.WriteString("[")

	// Progress portion
	greenStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("46"))
	for i := 0; i < filled; i++ {
		bar.WriteString(greenStyle.Render("█"))
	}

	// Empty portion
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	for i := filled; i < width; i++ {
		bar.WriteString(grayStyle.Render("░"))
	}

	bar.WriteString("]")
	return bar.String()
}

// formatScrubStatus formats scrub status with appropriate styling
func (m Model) formatScrubStatus(scrub models.ScrubInfo) string {
	switch scrub.Status {
	case models.ScrubNone:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Render("None scheduled")
	case models.ScrubInProgress:
		progressStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true)
		return progressStyle.Render(fmt.Sprintf("IN PROGRESS (%.1f%%)", scrub.Progress))
	case models.ScrubCompleted:
		completedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("46"))
		if scrub.EndTime != nil {
			return completedStyle.Render(fmt.Sprintf("Completed %s", scrub.Duration))
		}
		return completedStyle.Render("Completed")
	case models.ScrubCanceled:
		canceledStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
		return canceledStyle.Render("Canceled")
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Render("Unknown")
	}
}

func (m Model) renderFooter() string {
	width := m.width

	// Responsive footer content
	if width < 50 {
		// Ultra compact - just basic controls
		return "Tab: Navigate | v: View | r: Refresh | q: Quit"
	} else if width < 80 {
		// Compact - essential info
		left := "ZFS Panel v0.1.0"
		center := "Tab: Navigate | v: Toggle | r: Refresh | q: Quit"

		footerWidth := width
		leftWidth := lipgloss.Width(left)
		centerWidth := lipgloss.Width(center)

		if leftWidth+centerWidth+2 > footerWidth {
			return center // Just show controls if too narrow
		}

		padding := footerWidth - leftWidth - centerWidth
		if padding < 0 {
			padding = 0
		}

		return lipgloss.JoinHorizontal(lipgloss.Bottom,
			left,
			strings.Repeat(" ", padding),
			center,
		)
	} else {
		// Full footer for wide screens
		left := "ZFS Status Panel v0.1.0"

		var right string
		if !m.lastUpdate.IsZero() {
			right = fmt.Sprintf("Updated: %s", m.lastUpdate.Format("15:04:05"))
		}

		center := "Tab/Shift+Tab: Navigate | v: Toggle View | r: Refresh | q: Quit"

		footerWidth := width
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
}
