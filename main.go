// Copyright (c) 2025 ZFS Status Panel Contributors

package main

import (
	"fmt"
	"log"
	"os"

	"zfs-status-panel/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--help", "-h":
			printHelp()
			return
		case "--version", "-v":
			fmt.Println("ZFS Status Panel v0.1.0")
			return
		}
	}

	p := tea.NewProgram(
		ui.NewModel(),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		log.Fatal("Error running program:", err)
	}
}

func printHelp() {
	fmt.Println(`ZFS Status Panel - Monitor and maintain your ZFS filesystems

Usage:
  zfs-status-panel [options]

Options:
  -h, --help     Show this help message
  -v, --version  Show version information

Features:
  - Real-time ZFS pool status monitoring
  - Filesystem health indicators
  - I/O statistics and performance metrics
  - Maintenance utilities (scrub, trim)
  - Interactive terminal UI

Controls:
  Tab/Shift+Tab  Navigate between panels
  Space          Trigger actions
  q/Ctrl+C       Quit application
  r              Refresh data
  s              Start scrub
  t              Start trim

Requires root privileges for maintenance operations.`)
}
