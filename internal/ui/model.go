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
	maintenanceTab
)

type Model struct {
	activeTab    tab
	systemInfo   *models.SystemInfo
	monitor      *zfs.Monitor
	maintenance  *zfs.MaintenanceManager
	poolTable    table.Model
	fsTable      table.Model
	width        int
	height       int
	lastUpdate   time.Time
	updateTicker *time.Ticker
	error        string
	loading      bool
}

type tickMsg time.Time
type dataUpdateMsg *models.SystemInfo
type errorMsg string

func NewModel() Model {
	poolTable := table.New(
		table.WithColumns([]table.Column{
			{Title: "Pool", Width: 12},
			{Title: "Status", Width: 10},
			{Title: "Capacity", Width: 15},
			{Title: "Health", Width: 15},
			{Title: "Scrub", Width: 20},
		}),
	)

	fsTable := table.New(
		table.WithColumns([]table.Column{
			{Title: "Filesystem", Width: 20},
			{Title: "Used", Width: 10},
			{Title: "Available", Width: 10},
			{Title: "Mountpoint", Width: 20},
		}),
	)

	return Model{
		activeTab:   overviewTab,
		monitor:     zfs.NewMonitor(),
		maintenance: zfs.NewMaintenanceManager(),
		poolTable:   poolTable,
		fsTable:     fsTable,
		loading:     true,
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
			m.activeTab = tab((int(m.activeTab) + 1) % 4)

		case "shift+tab":
			m.activeTab = tab((int(m.activeTab) + 3) % 4)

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

	return m, tea.Batch(cmds...)
}

func (m *Model) updateTableSizes() {
	m.poolTable.SetWidth(m.width - 4)
	m.poolTable.SetHeight(m.height/2 - 5)

	m.fsTable.SetWidth(m.width - 4)
	m.fsTable.SetHeight(m.height/2 - 5)
}

func (m *Model) updateTables() {
	if m.systemInfo == nil {
		return
	}

	m.updatePoolTable()
	m.updateFilesystemTable()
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
	if m.updateTicker == nil {
		m.updateTicker = time.NewTicker(5 * time.Second)
	}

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
