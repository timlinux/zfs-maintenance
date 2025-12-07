// Copyright (c) 2025 ZFS Status Panel Contributors

package ui

import (
	"fmt"
	"strings"
	"time"

	"zfs-status-panel/internal/models"

	"github.com/charmbracelet/lipgloss"
)

// Color scheme inspired by btop
var (
	// Main colors
	primaryColor   = lipgloss.Color("#00D7FF")    // Cyan
	secondaryColor = lipgloss.Color("#FF6B6B")    // Light Red
	accentColor    = lipgloss.Color("#4ECDC4")    // Teal
	successColor   = lipgloss.Color("#45B7D1")    // Light Blue
	warningColor   = lipgloss.Color("#FFA07A")    // Light Salmon
	errorColor     = lipgloss.Color("#FF6B6B")    // Light Red
	textColor      = lipgloss.Color("#E1E1E1")    // Light Gray
	dimColor       = lipgloss.Color("#696969")    // Dim Gray
	borderColor    = lipgloss.Color("#404040")    // Dark Gray

	// Gradient colors for bars
	gradientColors = []lipgloss.Color{
		lipgloss.Color("#00FF00"),  // Green
		lipgloss.Color("#7FFF00"),  // Lime
		lipgloss.Color("#FFFF00"),  // Yellow
		lipgloss.Color("#FF7F00"),  // Orange
		lipgloss.Color("#FF0000"),  // Red
	}

	// Box styles
	headerBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(primaryColor).
			Padding(0, 1).
			Foreground(primaryColor).
			Bold(true)

	dataBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderColor).
			Padding(1).
			Foreground(textColor)

	metricBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(accentColor).
			Padding(0, 1).
			Margin(0, 1, 0, 0)

	alertBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.ThickBorder()).
			BorderForeground(errorColor).
			Padding(0, 1).
			Foreground(errorColor).
			Bold(true)
)

// createProgressBar creates a visual progress bar like btop
func createProgressBar(percent float64, width int, label string) string {
	if width < 10 {
		width = 10
	}

	// Calculate progress bar parts
	barWidth := width - len(label) - 10 // Leave space for label and percentage
	if barWidth < 4 {
		barWidth = 4
	}

	filled := int(float64(barWidth) * percent / 100.0)
	if filled > barWidth {
		filled = barWidth
	}

	// Choose color based on percentage
	var barColor lipgloss.Color
	switch {
	case percent < 25:
		barColor = gradientColors[0] // Green
	case percent < 50:
		barColor = gradientColors[1] // Lime  
	case percent < 75:
		barColor = gradientColors[2] // Yellow
	case percent < 90:
		barColor = gradientColors[3] // Orange
	default:
		barColor = gradientColors[4] // Red
	}

	// Create the bar
	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)

	// Style the components
	labelStyle := lipgloss.NewStyle().Foreground(textColor).Bold(true)
	barStyle := lipgloss.NewStyle().Foreground(barColor)
	percentStyle := lipgloss.NewStyle().Foreground(dimColor)

	return fmt.Sprintf("%s %s %s",
		labelStyle.Render(label),
		barStyle.Render(bar),
		percentStyle.Render(fmt.Sprintf("%5.1f%%", percent)))
}

// createSparkline creates a small sparkline chart
func createSparkline(values []float64, width int) string {
	if len(values) == 0 || width <= 0 {
		return strings.Repeat("▁", width)
	}

	// Normalize values to 0-8 range for spark characters
	max := values[0]
	min := values[0]
	for _, v := range values {
		if v > max {
			max = v
		}
		if v < min {
			min = v
		}
	}

	sparkChars := []rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}
	
	var spark strings.Builder
	step := float64(len(values)) / float64(width)
	
	for i := 0; i < width; i++ {
		idx := int(float64(i) * step)
		if idx >= len(values) {
			idx = len(values) - 1
		}
		
		// Normalize to 0-7 index
		var normalized int
		if max > min {
			normalized = int(((values[idx] - min) / (max - min)) * 7)
		} else {
			normalized = 0
		}
		
		if normalized < 0 {
			normalized = 0
		}
		if normalized > 7 {
			normalized = 7
		}
		
		spark.WriteRune(sparkChars[normalized])
	}
	
	return spark.String()
}

// createCapacityDisplay creates a btop-style capacity display
func createCapacityDisplay(capacity models.Capacity, width int, poolName string) string {
	var content strings.Builder
	
	// Pool header
	header := headerBoxStyle.Render(fmt.Sprintf("💾 %s", poolName))
	content.WriteString(header)
	content.WriteString("\n")
	
	// Capacity bar
	progressBar := createProgressBar(capacity.Percent, width-4, "Used")
	content.WriteString(progressBar)
	content.WriteString("\n")
	
	// Detailed info in columns
	usedStr := fmt.Sprintf("Used: %s", formatSize(capacity.Used))
	availStr := fmt.Sprintf("Free: %s", formatSize(capacity.Available))
	totalStr := fmt.Sprintf("Total: %s", formatSize(capacity.Total))
	
	usedStyle := lipgloss.NewStyle().Foreground(accentColor)
	availStyle := lipgloss.NewStyle().Foreground(successColor)
	totalStyle := lipgloss.NewStyle().Foreground(textColor)
	
	infoLine := lipgloss.JoinHorizontal(lipgloss.Left,
		metricBoxStyle.Render(usedStyle.Render(usedStr)),
		metricBoxStyle.Render(availStyle.Render(availStr)),
		metricBoxStyle.Render(totalStyle.Render(totalStr)),
	)
	
	content.WriteString(infoLine)
	
	return dataBoxStyle.Width(width-2).Render(content.String())
}

// createHealthDisplay creates a health status display with visual indicators
func createHealthDisplay(health models.Health, status models.PoolStatus, width int) string {
	var content strings.Builder
	
	// Status indicator with emoji
	var statusEmoji, statusColor string
	switch status {
	case models.PoolOnline:
		statusEmoji = "✅"
		statusColor = string(successColor)
	case models.PoolDegraded:
		statusEmoji = "⚠️"
		statusColor = string(warningColor)
	case models.PoolFaulted, models.PoolOffline:
		statusEmoji = "❌"
		statusColor = string(errorColor)
	default:
		statusEmoji = "❓"
		statusColor = string(dimColor)
	}
	
	header := fmt.Sprintf("%s %s", statusEmoji, strings.ToUpper(string(status)))
	headerStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(statusColor)).Bold(true)
	content.WriteString(headerStyle.Render(header))
	content.WriteString("\n")
	
	// Error counters
	if health.ReadErrors > 0 || health.WriteErrors > 0 || health.CksumErrors > 0 {
		content.WriteString("\n")
		
		readStyle := lipgloss.NewStyle().Foreground(errorColor)
		writeStyle := lipgloss.NewStyle().Foreground(warningColor)
		cksumStyle := lipgloss.NewStyle().Foreground(secondaryColor)
		
		errorInfo := lipgloss.JoinVertical(lipgloss.Left,
			readStyle.Render(fmt.Sprintf("📖 Read Errors:     %d", health.ReadErrors)),
			writeStyle.Render(fmt.Sprintf("✏️  Write Errors:    %d", health.WriteErrors)),
			cksumStyle.Render(fmt.Sprintf("🔍 Checksum Errors: %d", health.CksumErrors)),
		)
		content.WriteString(errorInfo)
	} else {
		healthyStyle := lipgloss.NewStyle().Foreground(successColor).Italic(true)
		content.WriteString("\n")
		content.WriteString(healthyStyle.Render("💚 All systems healthy"))
	}
	
	return dataBoxStyle.Width(width-2).Render(content.String())
}

// createIODisplay creates an I/O statistics display with sparklines
func createIODisplay(iostats []models.IOStats, width int) string {
	var content strings.Builder
	
	header := headerBoxStyle.Render("📊 I/O Statistics")
	content.WriteString(header)
	content.WriteString("\n\n")
	
	if len(iostats) == 0 {
		noDataStyle := lipgloss.NewStyle().Foreground(dimColor).Italic(true)
		content.WriteString(noDataStyle.Render("No I/O data available"))
		return dataBoxStyle.Width(width-2).Render(content.String())
	}
	
	for _, stat := range iostats {
		poolStyle := lipgloss.NewStyle().Foreground(primaryColor).Bold(true)
		content.WriteString(poolStyle.Render(fmt.Sprintf("Pool: %s", stat.Pool)))
		content.WriteString("\n")
		
		// Create mock historical data for sparkline (in real implementation, you'd track this)
		readValues := []float64{float64(stat.ReadOps)}
		writeValues := []float64{float64(stat.WriteOps)}
		
		readSparkline := createSparkline(readValues, 20)
		writeSparkline := createSparkline(writeValues, 20)
		
		readStyle := lipgloss.NewStyle().Foreground(accentColor)
		writeStyle := lipgloss.NewStyle().Foreground(warningColor)
		
		content.WriteString(readStyle.Render(fmt.Sprintf("📥 Read:  %s %d ops/s (%s/s)",
			readSparkline, stat.ReadOps, formatSize(stat.ReadBW))))
		content.WriteString("\n")
		content.WriteString(writeStyle.Render(fmt.Sprintf("📤 Write: %s %d ops/s (%s/s)",
			writeSparkline, stat.WriteOps, formatSize(stat.WriteBW))))
		content.WriteString("\n\n")
	}
	
	return dataBoxStyle.Width(width-2).Render(content.String())
}

// createScrubDisplay creates a scrub status display
func createScrubDisplay(scrub models.ScrubInfo, poolName string, width int) string {
	var content strings.Builder
	
	header := headerBoxStyle.Render(fmt.Sprintf("🧹 Scrub Status - %s", poolName))
	content.WriteString(header)
	content.WriteString("\n")
	
	switch scrub.Status {
	case models.ScrubNone:
		noScrubStyle := lipgloss.NewStyle().Foreground(dimColor)
		content.WriteString(noScrubStyle.Render("No scrub in progress"))
		
		if scrub.NextScrub != nil && !scrub.NextScrub.IsZero() {
			nextStyle := lipgloss.NewStyle().Foreground(accentColor)
			content.WriteString("\n")
			content.WriteString(nextStyle.Render(fmt.Sprintf("Next scheduled: %s", scrub.NextScrub.Format("2006-01-02 15:04"))))
		}
		
	case models.ScrubInProgress:
		progressStyle := lipgloss.NewStyle().Foreground(warningColor).Bold(true)
		content.WriteString(progressStyle.Render("🚀 Scrub in progress"))
		content.WriteString("\n\n")
		
		// Progress bar
		progressBar := createProgressBar(scrub.Progress, width-4, "Progress")
		content.WriteString(progressBar)
		content.WriteString("\n")
		
		if scrub.StartTime != nil {
			elapsed := time.Since(*scrub.StartTime)
			timeStyle := lipgloss.NewStyle().Foreground(textColor)
			content.WriteString(timeStyle.Render(fmt.Sprintf("⏱️  Elapsed: %s", elapsed.Truncate(time.Second))))
			content.WriteString("\n")
		}
		
	case models.ScrubCompleted:
		completedStyle := lipgloss.NewStyle().Foreground(successColor).Bold(true)
		content.WriteString(completedStyle.Render("✅ Scrub completed"))
		content.WriteString("\n")
		
		if scrub.EndTime != nil {
			completedTime := scrub.EndTime.Format("2006-01-02 15:04")
			timeStyle := lipgloss.NewStyle().Foreground(textColor)
			content.WriteString(timeStyle.Render(fmt.Sprintf("🏁 Completed: %s", completedTime)))
			content.WriteString("\n")
			content.WriteString(timeStyle.Render(fmt.Sprintf("⏰ Duration: %s", scrub.Duration)))
		}
		
		if scrub.Repaired > 0 {
			content.WriteString("\n")
			repairStyle := lipgloss.NewStyle().Foreground(warningColor)
			content.WriteString(repairStyle.Render(fmt.Sprintf("🔧 Data repaired: %s", formatSize(scrub.Repaired))))
		}
		
	case models.ScrubCanceled:
		canceledStyle := lipgloss.NewStyle().Foreground(errorColor)
		content.WriteString(canceledStyle.Render("⭕ Scrub canceled"))
	}
	
	return dataBoxStyle.Width(width-2).Render(content.String())
}

// createUptime creates a system uptime display
func createUptimeDisplay(lastRefresh time.Time, width int) string {
	now := time.Now()
	uptimeDuration := now.Sub(lastRefresh)
	
	var content strings.Builder
	
	header := headerBoxStyle.Render("⏰ System Status")
	content.WriteString(header)
	content.WriteString("\n")
	
	timeStyle := lipgloss.NewStyle().Foreground(accentColor)
	content.WriteString(timeStyle.Render(fmt.Sprintf("🕐 Current Time: %s", now.Format("2006-01-02 15:04:05"))))
	content.WriteString("\n")
	content.WriteString(timeStyle.Render(fmt.Sprintf("🔄 Last Refresh: %s ago", uptimeDuration.Truncate(time.Second))))
	
	return dataBoxStyle.Width(width-2).Render(content.String())
}