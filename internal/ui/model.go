// Copyright (c) 2025 ZFS Status Panel Contributors

package ui

import (
	"time"

	"zfs-status-panel/internal/models"
	"zfs-status-panel/internal/zfs"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
)

type tab int

const (
	overviewTab tab = iota
	poolsTab
	filesystemsTab
	snapshotsTab
	maintenanceTab
)

type Model struct {
	activeTab       tab
	systemInfo      *models.SystemInfo
	monitor         *zfs.Monitor
	maintenance     *zfs.MaintenanceManager
	poolTable       table.Model
	fsTable         table.Model
	snapshotTable   table.Model
	bookmarkTable   table.Model
	width           int
	height          int
	lastUpdate      time.Time
	updateTicker    *time.Ticker
	error           string
	loading         bool
	ioHistory       [][]models.IOStats // Historical data for sparklines
	useEnhancedView bool               // Toggle between basic and enhanced views
}

type tickMsg time.Time
type dataUpdateMsg *models.SystemInfo
type errorMsg string

func NewModel() Model {
	// Create tables with minimal initial widths - will be updated in updateTableSizes
	poolTable := table.New(
		table.WithColumns([]table.Column{
			{Title: "Pool", Width: 8},
			{Title: "Status", Width: 8},
			{Title: "Capacity", Width: 12},
			{Title: "Health", Width: 8},
			{Title: "Scrub", Width: 12},
		}),
	)

	fsTable := table.New(
		table.WithColumns([]table.Column{
			{Title: "Filesystem", Width: 12},
			{Title: "Used", Width: 8},
			{Title: "Available", Width: 8},
			{Title: "Mountpoint", Width: 12},
		}),
	)

	snapshotTable := table.New(
		table.WithColumns([]table.Column{
			{Title: "Dataset", Width: 12},
			{Title: "Snapshot", Width: 12},
			{Title: "Used", Width: 8},
			{Title: "Created", Width: 12},
			{Title: "Clones", Width: 6},
		}),
	)

	bookmarkTable := table.New(
		table.WithColumns([]table.Column{
			{Title: "Dataset", Width: 12},
			{Title: "Bookmark", Width: 12},
			{Title: "Created", Width: 12},
			{Title: "TX", Width: 8},
		}),
	)

	return Model{
		activeTab:       overviewTab,
		monitor:         zfs.NewMonitor(),
		maintenance:     zfs.NewMaintenanceManager(),
		poolTable:       poolTable,
		fsTable:         fsTable,
		snapshotTable:   snapshotTable,
		bookmarkTable:   bookmarkTable,
		loading:         true,
		useEnhancedView: true, // Default to enhanced view
		ioHistory:       make([][]models.IOStats, 0),
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.fetchData(),
		m.tick(),
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updateTableSizes()

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			if m.updateTicker != nil {
				m.updateTicker.Stop()
			}
			return m, tea.Quit

		case "tab":
			m.activeTab = tab((int(m.activeTab) + 1) % 5)

		case "shift+tab":
			m.activeTab = tab((int(m.activeTab) + 4) % 5)

		case "v":
			m.useEnhancedView = !m.useEnhancedView

		case "r":
			m.loading = true
			cmds = append(cmds, m.fetchData())

		case "s":
			if m.activeTab == poolsTab && m.systemInfo != nil && len(m.systemInfo.Pools) > 0 {
				selectedPool := m.getSelectedPool()
				if selectedPool != nil {
					cmds = append(cmds, m.startScrub(selectedPool.Name))
				}
			}

		case "t":
			if m.activeTab == poolsTab && m.systemInfo != nil && len(m.systemInfo.Pools) > 0 {
				selectedPool := m.getSelectedPool()
				if selectedPool != nil {
					cmds = append(cmds, m.trimPool(selectedPool.Name))
				}
			}
		}

	case tickMsg:
		cmds = append(cmds, m.tick(), m.fetchData())

	case dataUpdateMsg:
		m.systemInfo = (*models.SystemInfo)(msg)
		m.lastUpdate = time.Now()
		m.loading = false
		m.error = ""
		m.updateTables()

	case errorMsg:
		m.error = string(msg)
		m.loading = false
	}

	var cmd tea.Cmd
	m.poolTable, cmd = m.poolTable.Update(msg)
	cmds = append(cmds, cmd)

	m.fsTable, cmd = m.fsTable.Update(msg)
	cmds = append(cmds, cmd)

	m.snapshotTable, cmd = m.snapshotTable.Update(msg)
	cmds = append(cmds, cmd)

	m.bookmarkTable, cmd = m.bookmarkTable.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m *Model) updateTableSizes() {
	tableHeight := m.height/3 - 3
	tableWidth := m.width - 4

	// Ensure minimum dimensions
	if tableHeight < 5 {
		tableHeight = 5
	}
	if tableWidth < 30 {
		tableWidth = 30
	}

	// Update responsive column widths based on available space
	m.updateResponsiveColumns(tableWidth)

	m.poolTable.SetWidth(tableWidth)
	m.poolTable.SetHeight(tableHeight)

	m.fsTable.SetWidth(tableWidth)
	m.fsTable.SetHeight(tableHeight)

	m.snapshotTable.SetWidth(tableWidth)
	m.snapshotTable.SetHeight(tableHeight)

	m.bookmarkTable.SetWidth(tableWidth)
	m.bookmarkTable.SetHeight(tableHeight)
}

// updateResponsiveColumns adjusts table column widths based on available space
func (m *Model) updateResponsiveColumns(availableWidth int) {
	// For very narrow terminals, use compact layouts
	if availableWidth < 50 {
		// Ultra-compact mode
		m.poolTable.SetColumns([]table.Column{
			{Title: "Pool", Width: 8},
			{Title: "Status", Width: 6},
			{Title: "Used%", Width: 6},
			{Title: "Health", Width: 6},
		})
		m.fsTable.SetColumns([]table.Column{
			{Title: "Filesystem", Width: 12},
			{Title: "Used", Width: 8},
			{Title: "Avail", Width: 8},
		})
		m.snapshotTable.SetColumns([]table.Column{
			{Title: "Dataset", Width: 12},
			{Title: "Snapshot", Width: 12},
			{Title: "Size", Width: 8},
		})
		m.bookmarkTable.SetColumns([]table.Column{
			{Title: "Dataset", Width: 12},
			{Title: "Bookmark", Width: 12},
			{Title: "Created", Width: 10},
		})
	} else if availableWidth < 80 {
		// Compact mode
		m.poolTable.SetColumns([]table.Column{
			{Title: "Pool", Width: 10},
			{Title: "Status", Width: 8},
			{Title: "Capacity", Width: 12},
			{Title: "Health", Width: 8},
			{Title: "Scrub", Width: 10},
		})
		m.fsTable.SetColumns([]table.Column{
			{Title: "Filesystem", Width: 16},
			{Title: "Used", Width: 8},
			{Title: "Available", Width: 8},
			{Title: "Mountpoint", Width: 16},
		})
		m.snapshotTable.SetColumns([]table.Column{
			{Title: "Dataset", Width: 16},
			{Title: "Snapshot", Width: 14},
			{Title: "Used", Width: 8},
			{Title: "Created", Width: 12},
		})
		m.bookmarkTable.SetColumns([]table.Column{
			{Title: "Dataset", Width: 16},
			{Title: "Bookmark", Width: 14},
			{Title: "Created", Width: 12},
			{Title: "TX", Width: 8},
		})
	} else {
		// Full mode - distribute remaining width proportionally
		remainingWidth := availableWidth - 10 // Account for borders and padding

		// Pool table - 5 columns
		poolColWidth := remainingWidth / 5
		m.poolTable.SetColumns([]table.Column{
			{Title: "Pool", Width: poolColWidth},
			{Title: "Status", Width: poolColWidth},
			{Title: "Capacity", Width: poolColWidth},
			{Title: "Health", Width: poolColWidth},
			{Title: "Scrub", Width: poolColWidth},
		})

		// Filesystem table - 4 columns
		fsColWidth := remainingWidth / 4
		m.fsTable.SetColumns([]table.Column{
			{Title: "Filesystem", Width: fsColWidth},
			{Title: "Used", Width: fsColWidth},
			{Title: "Available", Width: fsColWidth},
			{Title: "Mountpoint", Width: fsColWidth},
		})

		// Snapshot table - 5 columns
		snapColWidth := remainingWidth / 5
		m.snapshotTable.SetColumns([]table.Column{
			{Title: "Dataset", Width: snapColWidth},
			{Title: "Snapshot", Width: snapColWidth},
			{Title: "Used", Width: snapColWidth},
			{Title: "Created", Width: snapColWidth},
			{Title: "Clones", Width: snapColWidth},
		})

		// Bookmark table - 4 columns
		bookmarkColWidth := remainingWidth / 4
		m.bookmarkTable.SetColumns([]table.Column{
			{Title: "Dataset", Width: bookmarkColWidth},
			{Title: "Bookmark", Width: bookmarkColWidth},
			{Title: "Created", Width: bookmarkColWidth},
			{Title: "TX", Width: bookmarkColWidth},
		})
	}
}

func (m *Model) updateTables() {
	if m.systemInfo == nil {
		return
	}

	m.updatePoolTable()
	m.updateFilesystemTable()
	m.updateSnapshotTable()
	m.updateBookmarkTable()

	// Update I/O history for sparklines
	if len(m.systemInfo.IOStats) > 0 {
		m.ioHistory = append(m.ioHistory, m.systemInfo.IOStats)
		// Keep only last 60 data points for sparklines
		if len(m.ioHistory) > 60 {
			m.ioHistory = m.ioHistory[1:]
		}
	}
}

func (m *Model) getSelectedPool() *models.Pool {
	if m.systemInfo == nil || len(m.systemInfo.Pools) == 0 {
		return nil
	}

	cursor := m.poolTable.Cursor()
	if cursor >= 0 && cursor < len(m.systemInfo.Pools) {
		return &m.systemInfo.Pools[cursor]
	}

	return nil
}

func (m Model) fetchData() tea.Cmd {
	return func() tea.Msg {
		data, err := m.monitor.GetSystemInfo()
		if err != nil {
			return errorMsg(err.Error())
		}
		return dataUpdateMsg(data)
	}
}

func (m Model) tick() tea.Cmd {
	return tea.Tick(5*time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) startScrub(poolName string) tea.Cmd {
	return func() tea.Msg {
		err := m.maintenance.StartScrub(poolName)
		if err != nil {
			return errorMsg("Failed to start scrub: " + err.Error())
		}
		return tea.Msg(nil)
	}
}

func (m Model) trimPool(poolName string) tea.Cmd {
	return func() tea.Msg {
		err := m.maintenance.TrimPool(poolName)
		if err != nil {
			return errorMsg("Failed to trim pool: " + err.Error())
		}
		return tea.Msg(nil)
	}
}
