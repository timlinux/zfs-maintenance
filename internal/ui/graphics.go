// Copyright (c) 2025 ZFS Status Panel Contributors

package ui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"zfs-status-panel/internal/models"

	"github.com/charmbracelet/lipgloss"
)

// Color scheme inspired by btop
var (
	// Main colors
	primaryColor = lipgloss.Color("#00D7FF") // Cyan
	accentColor  = lipgloss.Color("#4ECDC4") // Teal
	successColor = lipgloss.Color("#45B7D1") // Light Blue
	warningColor = lipgloss.Color("#FFA07A") // Light Salmon
	errorColor   = lipgloss.Color("#FF6B6B") // Light Red
	textColor    = lipgloss.Color("#E1E1E1") // Light Gray
	dimColor     = lipgloss.Color("#696969") // Dim Gray
	borderColor  = lipgloss.Color("#404040") // Dark Gray

	// Neon color palette for rich graphics
	neonGreen  = lipgloss.Color("#39FF14")
	neonBlue   = lipgloss.Color("#1F51FF")
	neonPink   = lipgloss.Color("#FF1493")
	neonOrange = lipgloss.Color("#FF6600")
	neonPurple = lipgloss.Color("#BF00FF")
	neonYellow = lipgloss.Color("#CCFF00")
	neonCyan   = lipgloss.Color("#00FFFF")
	neonRed    = lipgloss.Color("#FF073A")

	// Background colors
	darkBg   = lipgloss.Color("#0D1117")
	mediumBg = lipgloss.Color("#161B22")
	lightBg  = lipgloss.Color("#21262D")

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
)

// Advanced box styles for rich graphics
var (
	neonBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(neonCyan).
			Background(darkBg).
			Padding(1, 2).
			Margin(1, 1)

	glowBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.ThickBorder()).
			BorderForeground(neonGreen).
			Background(mediumBg).
			Padding(1, 2).
			Margin(0, 1)

	dataCardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(neonBlue).
			Background(lightBg).
			Padding(1, 1).
			Margin(0, 1)
)

// createAdvancedSystemStatus creates a comprehensive system status widget
func createAdvancedSystemStatus(lastRefresh time.Time, width int) string {
	var content strings.Builder

	// System header with timestamp
	now := time.Now()
	header := lipgloss.NewStyle().
		Foreground(neonCyan).
		Background(darkBg).
		Bold(true).
		Padding(0, 1).
		Border(lipgloss.DoubleBorder()).
		BorderForeground(neonCyan).
		Render("⚡ SYSTEM STATUS ⚡")

	content.WriteString(header)
	content.WriteString("\n\n")

	// Current time with neon styling
	timeDisplay := lipgloss.NewStyle().
		Foreground(neonGreen).
		Bold(true).
		Render(fmt.Sprintf("🕐 %s", now.Format("15:04:05")))

	content.WriteString(timeDisplay)
	content.WriteString("\n")

	// Last refresh indicator
	refreshAge := now.Sub(lastRefresh)
	var refreshColor lipgloss.Color
	var refreshStatus string

	if refreshAge < 30*time.Second {
		refreshColor = neonGreen
		refreshStatus = "FRESH"
	} else if refreshAge < 2*time.Minute {
		refreshColor = neonYellow
		refreshStatus = "RECENT"
	} else {
		refreshColor = neonOrange
		refreshStatus = "STALE"
	}

	refreshDisplay := lipgloss.NewStyle().
		Foreground(refreshColor).
		Bold(true).
		Render(fmt.Sprintf("🔄 %s (%s ago)", refreshStatus, refreshAge.Truncate(time.Second)))

	content.WriteString(refreshDisplay)
	content.WriteString("\n\n")

	// Add animated status indicators
	statusLine := createStatusLine(width - 6)
	content.WriteString(statusLine)

	return neonBoxStyle.Width(width - 4).Render(content.String())
}

// createStatusLine creates an animated status indicator line
func createStatusLine(width int) string {
	var line strings.Builder

	colors := []lipgloss.Color{neonGreen, neonBlue, neonPurple, neonCyan}
	chars := []string{"▓", "▒", "░", "▒"}

	for i := 0; i < width; i++ {
		colorIndex := i % len(colors)
		charIndex := (i / 4) % len(chars)

		styled := lipgloss.NewStyle().
			Foreground(colors[colorIndex]).
			Render(chars[charIndex])

		line.WriteString(styled)
	}

	return line.String()
}

// createAdvancedCapacityWidget creates a rich capacity display with animated bars
func createAdvancedCapacityWidget(capacity models.Capacity, width int, poolName string) string {
	var content strings.Builder

	// Pool name with neon glow effect
	poolHeader := lipgloss.NewStyle().
		Foreground(neonCyan).
		Background(darkBg).
		Bold(true).
		Padding(0, 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(neonCyan).
		Render(fmt.Sprintf("🔵 %s POOL", strings.ToUpper(poolName)))

	content.WriteString(poolHeader)
	content.WriteString("\n\n")

	// Create multi-level capacity bars
	barWidth := width - 8
	if barWidth < 20 {
		barWidth = 20
	}

	// Main capacity bar with gradient
	mainBar := createGradientBar(capacity.Percent, barWidth, "CAPACITY")
	content.WriteString(mainBar)
	content.WriteString("\n\n")

	// Used space breakdown
	usedBar := createDataBar(capacity.Used, capacity.Total, barWidth, "USED", neonOrange)
	content.WriteString(usedBar)
	content.WriteString("\n")

	// Available space bar
	availBar := createDataBar(capacity.Available, capacity.Total, barWidth, "FREE", neonGreen)
	content.WriteString(availBar)
	content.WriteString("\n\n")

	// Statistics grid
	stats := createStatsGrid(capacity)
	content.WriteString(stats)

	return neonBoxStyle.Width(width - 4).Render(content.String())
}

// createGradientBar creates a beautiful gradient progress bar
func createGradientBar(percent float64, width int, label string) string {
	filled := int(float64(width) * percent / 100.0)

	var bar strings.Builder

	// Create rainbow gradient effect
	for i := 0; i < width; i++ {
		char := "░"
		color := lipgloss.Color("#2A2A2A")

		if i < filled {
			char = "█"
			// Rainbow gradient based on position
			hue := float64(i) / float64(width) * 360
			color = hslToRGB(hue, 1.0, 0.6)
		}

		styled := lipgloss.NewStyle().Foreground(color).Render(char)
		bar.WriteString(styled)
	}

	labelStyle := lipgloss.NewStyle().
		Foreground(neonCyan).
		Bold(true).
		Background(darkBg).
		Padding(0, 1)

	percentStyle := lipgloss.NewStyle().
		Foreground(neonYellow).
		Bold(true).
		Background(darkBg).
		Padding(0, 1)

	return fmt.Sprintf("%s %s %s",
		labelStyle.Render(label),
		bar.String(),
		percentStyle.Render(fmt.Sprintf("%.1f%%", percent)))
}

// createDataBar creates a data visualization bar
func createDataBar(value, total uint64, width int, label string, color lipgloss.Color) string {
	percent := (float64(value) / float64(total)) * 100
	filled := int(float64(width) * percent / 100.0)

	var bar strings.Builder

	// Filled portion with specified color
	for i := 0; i < filled; i++ {
		styled := lipgloss.NewStyle().Foreground(color).Render("▓")
		bar.WriteString(styled)
	}

	// Empty portion
	for i := filled; i < width; i++ {
		styled := lipgloss.NewStyle().Foreground(lipgloss.Color("#333333")).Render("░")
		bar.WriteString(styled)
	}

	labelStyle := lipgloss.NewStyle().
		Foreground(color).
		Bold(true).
		Padding(0, 1)

	valueStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#CCCCCC")).
		Padding(0, 1)

	return fmt.Sprintf("%s %s %s",
		labelStyle.Render(label),
		bar.String(),
		valueStyle.Render(formatSize(value)))
}

// createStatsGrid creates a statistics grid display
func createStatsGrid(capacity models.Capacity) string {
	usedPct := capacity.Percent
	freePct := 100.0 - usedPct

	col1 := lipgloss.NewStyle().
		Foreground(neonOrange).
		Bold(true).
		Render(fmt.Sprintf("USED: %.1f%%", usedPct))

	col2 := lipgloss.NewStyle().
		Foreground(neonGreen).
		Bold(true).
		Render(fmt.Sprintf("FREE: %.1f%%", freePct))

	col3 := lipgloss.NewStyle().
		Foreground(neonCyan).
		Bold(true).
		Render(fmt.Sprintf("TOTAL: %s", formatSize(capacity.Total)))

	return lipgloss.JoinHorizontal(lipgloss.Left, col1, "  |  ", col2, "  |  ", col3)
}

// createAdvancedHealthWidget creates a rich health status display
func createAdvancedHealthWidget(health models.Health, status models.PoolStatus, width int) string {
	var content strings.Builder

	// Status header with pulsing effect simulation
	var statusEmoji string
	var statusColor lipgloss.Color
	var bgColor lipgloss.Color

	switch status {
	case models.PoolOnline:
		statusEmoji = "🟢"
		statusColor = neonGreen
		bgColor = darkBg
	case models.PoolDegraded:
		statusEmoji = "🟡"
		statusColor = neonYellow
		bgColor = mediumBg
	case models.PoolFaulted, models.PoolOffline:
		statusEmoji = "🔴"
		statusColor = neonRed
		bgColor = lightBg
	default:
		statusEmoji = "⚪"
		statusColor = lipgloss.Color("#888888")
		bgColor = darkBg
	}

	header := lipgloss.NewStyle().
		Foreground(statusColor).
		Background(bgColor).
		Bold(true).
		Padding(1, 2).
		Border(lipgloss.ThickBorder()).
		BorderForeground(statusColor).
		Render(fmt.Sprintf("%s %s STATUS", statusEmoji, strings.ToUpper(string(status))))

	content.WriteString(header)
	content.WriteString("\n\n")

	// Error visualization
	if health.ReadErrors > 0 || health.WriteErrors > 0 || health.CksumErrors > 0 {
		content.WriteString(createErrorVisualization(health, width-6))
	} else {
		// Healthy status with animated elements
		healthyMsg := lipgloss.NewStyle().
			Foreground(neonGreen).
			Background(darkBg).
			Bold(true).
			Padding(1).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(neonGreen).
			Render("✨ ALL SYSTEMS OPERATIONAL ✨")

		content.WriteString(healthyMsg)
		content.WriteString("\n\n")

		// Add some visual flair with fake "scanning" animation
		scanLine := createScanningAnimation(width - 6)
		content.WriteString(scanLine)
	}

	return glowBoxStyle.Width(width - 4).Render(content.String())
}

// createErrorVisualization creates a visual representation of errors
func createErrorVisualization(health models.Health, width int) string {
	var content strings.Builder

	errors := []struct {
		name  string
		count uint64
		color lipgloss.Color
		icon  string
	}{
		{"READ", health.ReadErrors, neonRed, "📖"},
		{"WRITE", health.WriteErrors, neonOrange, "✏️"},
		{"CHECKSUM", health.CksumErrors, neonPink, "🔍"},
	}

	for i, err := range errors {
		if i > 0 {
			content.WriteString("\n")
		}

		if err.count > 0 {
			// Create a visual representation of error count
			intensity := math.Min(float64(err.count)/100.0, 1.0) // Cap at 100 for visualization
			barLength := int(intensity * 20)                     // Max 20 characters

			var errorBar strings.Builder
			for j := 0; j < barLength; j++ {
				errorBar.WriteString(lipgloss.NewStyle().Foreground(err.color).Render("▓"))
			}
			for j := barLength; j < 20; j++ {
				errorBar.WriteString("░")
			}

			errorLine := fmt.Sprintf("%s %s %s [%d]",
				err.icon,
				lipgloss.NewStyle().Foreground(err.color).Bold(true).Render(err.name),
				errorBar.String(),
				err.count)

			content.WriteString(errorLine)
		}
	}

	return content.String()
}

// createScanningAnimation creates a fake scanning animation effect
func createScanningAnimation(width int) string {
	var scanLine strings.Builder

	// Create a "scanning" pattern
	for i := 0; i < width; i++ {
		var char string
		var color lipgloss.Color

		switch i % 8 {
		case 0, 1:
			char = "▓"
			color = neonCyan
		case 6, 7:
			char = "░"
			color = neonBlue
		default:
			char = "▒"
			color = lipgloss.Color("#4A5568")
		}

		styled := lipgloss.NewStyle().Foreground(color).Render(char)
		scanLine.WriteString(styled)
	}

	label := lipgloss.NewStyle().
		Foreground(neonCyan).
		Italic(true).
		Render("SCANNING... ")

	return label + scanLine.String()
}

// createAdvancedIOWidget creates a rich I/O statistics display
func createAdvancedIOWidget(iostats []models.IOStats, width int) string {
	var content strings.Builder

	header := lipgloss.NewStyle().
		Foreground(neonPurple).
		Background(darkBg).
		Bold(true).
		Padding(0, 1).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(neonPurple).
		Render("📊 I/O PERFORMANCE METRICS")

	content.WriteString(header)
	content.WriteString("\n\n")

	if len(iostats) == 0 {
		noData := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888")).
			Italic(true).
			Render("No I/O data available")
		content.WriteString(noData)
		return dataCardStyle.Width(width - 4).Render(content.String())
	}

	for i, stat := range iostats {
		if i > 0 {
			content.WriteString("\n")
		}

		poolHeader := lipgloss.NewStyle().
			Foreground(neonBlue).
			Bold(true).
			Render(fmt.Sprintf("🔷 %s", strings.ToUpper(stat.Pool)))

		content.WriteString(poolHeader)
		content.WriteString("\n")

		// Create visual I/O meters
		maxOps := math.Max(float64(stat.ReadOps), float64(stat.WriteOps))
		if maxOps == 0 {
			maxOps = 1 // Prevent division by zero
		}

		readPercent := (float64(stat.ReadOps) / maxOps) * 100
		writePercent := (float64(stat.WriteOps) / maxOps) * 100

		// Read operations bar
		readBar := createIOBar(readPercent, 25, "READ", neonGreen)
		content.WriteString(readBar)
		content.WriteString(fmt.Sprintf(" %d ops/s (%s/s)", stat.ReadOps, formatSize(stat.ReadBW)))
		content.WriteString("\n")

		// Write operations bar
		writeBar := createIOBar(writePercent, 25, "WRITE", neonOrange)
		content.WriteString(writeBar)
		content.WriteString(fmt.Sprintf(" %d ops/s (%s/s)", stat.WriteOps, formatSize(stat.WriteBW)))

		if i < len(iostats)-1 {
			content.WriteString("\n")
		}
	}

	return dataCardStyle.Width(width - 4).Render(content.String())
}

// createIOBar creates an I/O performance bar
func createIOBar(percent float64, width int, label string, color lipgloss.Color) string {
	filled := int(float64(width) * percent / 100.0)

	var bar strings.Builder

	for i := 0; i < filled; i++ {
		bar.WriteString(lipgloss.NewStyle().Foreground(color).Render("▰"))
	}
	for i := filled; i < width; i++ {
		bar.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#333333")).Render("▱"))
	}

	labelStyle := lipgloss.NewStyle().
		Foreground(color).
		Bold(true).
		Padding(0, 1)

	return fmt.Sprintf("%s %s", labelStyle.Render(label), bar.String())
}

// hslToRGB converts HSL to RGB color for lipgloss
func hslToRGB(h, s, l float64) lipgloss.Color {
	h = h / 360.0
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h*6, 2)-1))
	m := l - c/2

	var r, g, b float64
	switch {
	case h < 1.0/6.0:
		r, g, b = c, x, 0
	case h < 2.0/6.0:
		r, g, b = x, c, 0
	case h < 3.0/6.0:
		r, g, b = 0, c, x
	case h < 4.0/6.0:
		r, g, b = 0, x, c
	case h < 5.0/6.0:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}

	R := int((r + m) * 255)
	G := int((g + m) * 255)
	B := int((b + m) * 255)

	return lipgloss.Color(fmt.Sprintf("#%02X%02X%02X", R, G, B))
}

// Compact widget functions for responsive design

// createCompactSystemStatus creates a minimal system status display
func createCompactSystemStatus(lastRefresh time.Time, width int) string {
	now := time.Now()
	refreshAge := now.Sub(lastRefresh)

	var refreshColor lipgloss.Color
	if refreshAge < 30*time.Second {
		refreshColor = successColor
	} else if refreshAge < 2*time.Minute {
		refreshColor = warningColor
	} else {
		refreshColor = errorColor
	}

	timeDisplay := lipgloss.NewStyle().
		Foreground(primaryColor).
		Bold(true).
		Render(fmt.Sprintf("⚡ ZFS Status - %s", now.Format("15:04:05")))

	refreshDisplay := lipgloss.NewStyle().
		Foreground(refreshColor).
		Render(fmt.Sprintf("Updated %s ago", refreshAge.Truncate(time.Second)))

	if width > 60 {
		return lipgloss.JoinHorizontal(lipgloss.Left, timeDisplay, "  ", refreshDisplay)
	}

	// Very compact mode - just time
	return timeDisplay
}

// createCompactCapacityWidget creates a minimal capacity display
func createCompactCapacityWidget(capacity models.Capacity, width int, poolName string) string {
	var content strings.Builder

	header := lipgloss.NewStyle().
		Foreground(primaryColor).
		Bold(true).
		Render(fmt.Sprintf("💾 %s", poolName))
	content.WriteString(header)
	content.WriteString("\n")

	// Simple progress bar
	barWidth := width - 20
	if barWidth < 10 {
		barWidth = 10
	}

	filled := int(float64(barWidth) * capacity.Percent / 100.0)
	var bar strings.Builder

	// Progress portion
	for i := 0; i < filled; i++ {
		bar.WriteString(lipgloss.NewStyle().Foreground(accentColor).Render("█"))
	}

	// Empty portion
	for i := filled; i < barWidth; i++ {
		bar.WriteString(lipgloss.NewStyle().Foreground(borderColor).Render("░"))
	}

	content.WriteString(fmt.Sprintf("Capacity: %s %.1f%% (%s used)",
		bar.String(), capacity.Percent, formatSize(capacity.Used)))

	return content.String()
}

// createCompactHealthWidget creates a minimal health status display
func createCompactHealthWidget(health models.Health, status models.PoolStatus, width int) string {
	var statusEmoji string
	var statusColor lipgloss.Color

	switch status {
	case models.PoolOnline:
		statusEmoji = "✅"
		statusColor = successColor
	case models.PoolDegraded:
		statusEmoji = "⚠️"
		statusColor = warningColor
	default:
		statusEmoji = "❌"
		statusColor = errorColor
	}

	statusDisplay := lipgloss.NewStyle().
		Foreground(statusColor).
		Bold(true).
		Render(fmt.Sprintf("%s %s", statusEmoji, strings.ToUpper(string(status))))

	if health.ReadErrors > 0 || health.WriteErrors > 0 || health.CksumErrors > 0 {
		errorInfo := lipgloss.NewStyle().
			Foreground(errorColor).
			Render(fmt.Sprintf(" (R:%d W:%d C:%d)", health.ReadErrors, health.WriteErrors, health.CksumErrors))
		return statusDisplay + errorInfo
	}

	return statusDisplay
}

// createCompactIOWidget creates a minimal I/O display
func createCompactIOWidget(iostats []models.IOStats, width int) string {
	if len(iostats) == 0 {
		return lipgloss.NewStyle().
			Foreground(dimColor).
			Render("No I/O data available")
	}

	var content strings.Builder

	header := lipgloss.NewStyle().
		Foreground(primaryColor).
		Bold(true).
		Render("📊 I/O Stats")
	content.WriteString(header)
	content.WriteString("\n")

	for i, stat := range iostats {
		if i > 0 {
			content.WriteString(", ")
		}

		ioInfo := fmt.Sprintf("%s: %d R/s %d W/s",
			stat.Pool, stat.ReadOps, stat.WriteOps)

		content.WriteString(lipgloss.NewStyle().
			Foreground(textColor).
			Render(ioInfo))

		if width < 80 && i >= 0 { // Show only first pool in very compact mode
			break
		}
	}

	return content.String()
}

// createPoolHealthSummaryWidget creates a health summary for all pools
func createPoolHealthSummaryWidget(pools []models.Pool, width int) string {
	var content strings.Builder

	header := lipgloss.NewStyle().
		Foreground(neonPink).
		Background(darkBg).
		Bold(true).
		Padding(0, 1).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(neonPink).
		Render("🏥 POOL HEALTH OVERVIEW")

	content.WriteString(header)
	content.WriteString("\n\n")

	if len(pools) == 0 {
		noData := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888")).
			Italic(true).
			Render("No pools available")
		content.WriteString(noData)
		return dataCardStyle.Width(width - 4).Render(content.String())
	}

	// Count pools by status
	statusCounts := map[models.PoolStatus]int{}
	var totalErrors uint64

	for _, pool := range pools {
		statusCounts[pool.Status]++
		totalErrors += pool.Health.ReadErrors + pool.Health.WriteErrors + pool.Health.CksumErrors
	}

	// Overall health indicator
	var overallStatus string
	var overallColor lipgloss.Color
	var overallIcon string

	if statusCounts[models.PoolFaulted] > 0 || statusCounts[models.PoolOffline] > 0 {
		overallStatus = "CRITICAL"
		overallColor = neonRed
		overallIcon = "🔴"
	} else if statusCounts[models.PoolDegraded] > 0 {
		overallStatus = "WARNING"
		overallColor = neonYellow
		overallIcon = "🟡"
	} else if totalErrors > 0 {
		overallStatus = "CAUTION"
		overallColor = neonOrange
		overallIcon = "🟠"
	} else {
		overallStatus = "HEALTHY"
		overallColor = neonGreen
		overallIcon = "🟢"
	}

	overallDisplay := lipgloss.NewStyle().
		Foreground(overallColor).
		Background(darkBg).
		Bold(true).
		Padding(1, 2).
		Border(lipgloss.ThickBorder()).
		BorderForeground(overallColor).
		Render(fmt.Sprintf("%s %s", overallIcon, overallStatus))

	content.WriteString(overallDisplay)
	content.WriteString("\n\n")

	// Pool status breakdown
	content.WriteString(lipgloss.NewStyle().
		Foreground(neonCyan).
		Bold(true).
		Render("STATUS BREAKDOWN:"))
	content.WriteString("\n")

	if statusCounts[models.PoolOnline] > 0 {
		content.WriteString(fmt.Sprintf("✅ Online: %d\n", statusCounts[models.PoolOnline]))
	}
	if statusCounts[models.PoolDegraded] > 0 {
		content.WriteString(lipgloss.NewStyle().
			Foreground(neonYellow).
			Render(fmt.Sprintf("⚠️  Degraded: %d\n", statusCounts[models.PoolDegraded])))
	}
	if statusCounts[models.PoolFaulted] > 0 {
		content.WriteString(lipgloss.NewStyle().
			Foreground(neonRed).
			Render(fmt.Sprintf("❌ Faulted: %d\n", statusCounts[models.PoolFaulted])))
	}
	if statusCounts[models.PoolOffline] > 0 {
		content.WriteString(lipgloss.NewStyle().
			Foreground(neonRed).
			Render(fmt.Sprintf("🔴 Offline: %d\n", statusCounts[models.PoolOffline])))
	}

	// Error summary
	if totalErrors > 0 {
		content.WriteString("\n")
		content.WriteString(lipgloss.NewStyle().
			Foreground(neonRed).
			Bold(true).
			Render(fmt.Sprintf("⚠️  Total Errors: %d", totalErrors)))
		content.WriteString("\n")
	}

	// Individual pool status (limited to first few pools for space)
	content.WriteString("\n")
	content.WriteString(lipgloss.NewStyle().
		Foreground(neonCyan).
		Bold(true).
		Render("POOL STATUS:"))
	content.WriteString("\n")

	maxPoolsToShow := 4
	if width < 60 {
		maxPoolsToShow = 2
	} else if width < 100 {
		maxPoolsToShow = 3
	}

	for i, pool := range pools {
		if i >= maxPoolsToShow {
			remainingCount := len(pools) - i
			content.WriteString(lipgloss.NewStyle().
				Foreground(lipgloss.Color("245")).
				Italic(true).
				Render(fmt.Sprintf("  ... and %d more pools", remainingCount)))
			break
		}

		var statusIcon string
		var statusColor lipgloss.Color
		switch pool.Status {
		case models.PoolOnline:
			statusIcon = "✅"
			statusColor = neonGreen
		case models.PoolDegraded:
			statusIcon = "⚠️"
			statusColor = neonYellow
		default:
			statusIcon = "❌"
			statusColor = neonRed
		}

		poolLine := fmt.Sprintf("%s %s", statusIcon, pool.Name)
		if pool.Health.ReadErrors > 0 || pool.Health.WriteErrors > 0 || pool.Health.CksumErrors > 0 {
			poolLine += lipgloss.NewStyle().
				Foreground(neonRed).
				Render(fmt.Sprintf(" (E:%d)",
					pool.Health.ReadErrors+pool.Health.WriteErrors+pool.Health.CksumErrors))
		}

		content.WriteString(lipgloss.NewStyle().
			Foreground(statusColor).
			Render(poolLine))
		content.WriteString("\n")
	}

	return glowBoxStyle.Width(width - 4).Render(content.String())
}
