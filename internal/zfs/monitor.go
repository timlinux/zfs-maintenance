package zfs

import (
	"bufio"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"zfs-status-panel/internal/models"
)

type Monitor struct{}

func NewMonitor() *Monitor {
	return &Monitor{}
}

func (m *Monitor) GetSystemInfo() (*models.SystemInfo, error) {
	pools, err := m.GetPools()
	if err != nil {
		return nil, fmt.Errorf("failed to get pools: %w", err)
	}

	filesystems, err := m.GetFilesystems()
	if err != nil {
		return nil, fmt.Errorf("failed to get filesystems: %w", err)
	}

	ioStats, err := m.GetIOStats()
	if err != nil {
		return nil, fmt.Errorf("failed to get I/O stats: %w", err)
	}

	return &models.SystemInfo{
		Pools:       pools,
		Filesystems: filesystems,
		IOStats:     ioStats,
		LastRefresh: time.Now(),
	}, nil
}

func (m *Monitor) GetPools() ([]models.Pool, error) {
	cmd := exec.Command("zpool", "status", "-v")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run zpool status: %w", err)
	}

	return m.parsePoolStatus(string(output))
}

func (m *Monitor) GetFilesystems() ([]models.Filesystem, error) {
	cmd := exec.Command("zfs", "list", "-H", "-o", "name,used,avail,refer,mountpoint")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run zfs list: %w", err)
	}

	return m.parseFilesystems(string(output))
}

func (m *Monitor) GetIOStats() ([]models.IOStats, error) {
	cmd := exec.Command("zpool", "iostat", "-H")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run zpool iostat: %w", err)
	}

	return m.parseIOStats(string(output))
}

func (m *Monitor) parsePoolStatus(output string) ([]models.Pool, error) {
	var pools []models.Pool
	lines := strings.Split(output, "\n")
	
	var currentPool *models.Pool
	var inConfig bool
	
	for i, line := range lines {
		line = strings.TrimSpace(line)
		
		if strings.HasPrefix(line, "pool:") {
			if currentPool != nil {
				pools = append(pools, *currentPool)
			}
			
			poolName := strings.TrimSpace(strings.TrimPrefix(line, "pool:"))
			currentPool = &models.Pool{
				Name:        poolName,
				LastUpdated: time.Now(),
				Devices:     []models.Device{},
			}
			inConfig = false
			continue
		}
		
		if currentPool == nil {
			continue
		}
		
		if strings.HasPrefix(line, "state:") {
			status := strings.TrimSpace(strings.TrimPrefix(line, "state:"))
			currentPool.Status = models.PoolStatus(status)
		}
		
		if strings.HasPrefix(line, "scan:") {
			scrubInfo := m.parseScrubInfo(line)
			currentPool.Scrub = scrubInfo
		}
		
		if line == "config:" {
			inConfig = true
			continue
		}
		
		if inConfig && strings.Contains(line, "ONLINE") {
			device := m.parseDeviceLine(line)
			if device.Name != "" {
				currentPool.Devices = append(currentPool.Devices, device)
				
				currentPool.Health.ReadErrors += device.ReadErrors
				currentPool.Health.WriteErrors += device.WriteErrors
				currentPool.Health.CksumErrors += device.CksumErrors
			}
		}
		
		if strings.HasPrefix(line, "errors:") && i == len(lines)-1 || (i < len(lines)-1 && strings.HasPrefix(lines[i+1], "pool:")) {
			if currentPool != nil {
				pools = append(pools, *currentPool)
				currentPool = nil
			}
		}
	}
	
	if currentPool != nil {
		pools = append(pools, *currentPool)
	}
	
	for i := range pools {
		capacity, err := m.getPoolCapacity(pools[i].Name)
		if err == nil {
			pools[i].Capacity = capacity
		}
	}
	
	return pools, nil
}

func (m *Monitor) parseScrubInfo(line string) models.ScrubInfo {
	scrubInfo := models.ScrubInfo{
		Status: models.ScrubNone,
	}
	
	if strings.Contains(line, "scrub repaired") {
		scrubInfo.Status = models.ScrubCompleted
		
		re := regexp.MustCompile(`scrub repaired (\w+) in (\S+) with (\d+) errors on (.+)`)
		matches := re.FindStringSubmatch(line)
		if len(matches) > 4 {
			scrubInfo.Duration = matches[2]
			if endTime, err := time.Parse("Mon Jan _2 15:04:05 2006", matches[4]); err == nil {
				scrubInfo.EndTime = &endTime
			}
		}
	} else if strings.Contains(line, "scrub in progress") {
		scrubInfo.Status = models.ScrubInProgress
		
		re := regexp.MustCompile(`(\d+\.?\d*)% done`)
		matches := re.FindStringSubmatch(line)
		if len(matches) > 1 {
			if progress, err := strconv.ParseFloat(matches[1], 64); err == nil {
				scrubInfo.Progress = progress
			}
		}
	}
	
	return scrubInfo
}

func (m *Monitor) parseDeviceLine(line string) models.Device {
	parts := regexp.MustCompile(`\s+`).Split(strings.TrimSpace(line), -1)
	if len(parts) < 5 {
		return models.Device{}
	}
	
	device := models.Device{
		Name:   parts[0],
		Status: models.PoolStatus(parts[1]),
	}
	
	if len(parts) >= 5 {
		if read, err := strconv.ParseUint(parts[2], 10, 64); err == nil {
			device.ReadErrors = read
		}
		if write, err := strconv.ParseUint(parts[3], 10, 64); err == nil {
			device.WriteErrors = write
		}
		if cksum, err := strconv.ParseUint(parts[4], 10, 64); err == nil {
			device.CksumErrors = cksum
		}
	}
	
	return device
}

func (m *Monitor) getPoolCapacity(poolName string) (models.Capacity, error) {
	cmd := exec.Command("zpool", "list", "-H", "-o", "size,alloc,free", poolName)
	output, err := cmd.Output()
	if err != nil {
		return models.Capacity{}, err
	}
	
	line := strings.TrimSpace(string(output))
	parts := strings.Fields(line)
	if len(parts) < 3 {
		return models.Capacity{}, fmt.Errorf("unexpected zpool list output")
	}
	
	total := m.parseSize(parts[0])
	used := m.parseSize(parts[1])
	available := m.parseSize(parts[2])
	
	var percent float64
	if total > 0 {
		percent = float64(used) / float64(total) * 100
	}
	
	return models.Capacity{
		Total:     total,
		Used:      used,
		Available: available,
		Percent:   percent,
	}, nil
}

func (m *Monitor) parseFilesystems(output string) ([]models.Filesystem, error) {
	var filesystems []models.Filesystem
	scanner := bufio.NewScanner(strings.NewReader(output))
	
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		
		parts := strings.Split(line, "\t")
		if len(parts) < 5 {
			continue
		}
		
		filesystem := models.Filesystem{
			Name:        parts[0],
			Used:        m.parseSize(parts[1]),
			Available:   m.parseSize(parts[2]),
			Refer:       m.parseSize(parts[3]),
			Mountpoint:  parts[4],
			LastUpdated: time.Now(),
		}
		
		filesystems = append(filesystems, filesystem)
	}
	
	return filesystems, scanner.Err()
}

func (m *Monitor) parseIOStats(output string) ([]models.IOStats, error) {
	var stats []models.IOStats
	scanner := bufio.NewScanner(strings.NewReader(output))
	
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "-") {
			continue
		}
		
		parts := strings.Fields(line)
		if len(parts) < 7 {
			continue
		}
		
		stat := models.IOStats{
			Pool:      parts[0],
			Alloc:     m.parseSize(parts[1]),
			Free:      m.parseSize(parts[2]),
			Timestamp: time.Now(),
		}
		
		if readOps, err := strconv.ParseUint(parts[3], 10, 64); err == nil {
			stat.ReadOps = readOps
		}
		if writeOps, err := strconv.ParseUint(parts[4], 10, 64); err == nil {
			stat.WriteOps = writeOps
		}
		if readBW, err := strconv.ParseUint(parts[5], 10, 64); err == nil {
			stat.ReadBW = readBW
		}
		if writeBW, err := strconv.ParseUint(parts[6], 10, 64); err == nil {
			stat.WriteBW = writeBW
		}
		
		stats = append(stats, stat)
	}
	
	return stats, scanner.Err()
}

func (m *Monitor) parseSize(sizeStr string) uint64 {
	sizeStr = strings.ToUpper(strings.TrimSpace(sizeStr))
	if sizeStr == "-" {
		return 0
	}
	
	multipliers := map[string]uint64{
		"B":  1,
		"K":  1024,
		"KB": 1024,
		"M":  1024 * 1024,
		"MB": 1024 * 1024,
		"G":  1024 * 1024 * 1024,
		"GB": 1024 * 1024 * 1024,
		"T":  1024 * 1024 * 1024 * 1024,
		"TB": 1024 * 1024 * 1024 * 1024,
		"P":  1024 * 1024 * 1024 * 1024 * 1024,
		"PB": 1024 * 1024 * 1024 * 1024 * 1024,
	}
	
	for suffix, multiplier := range multipliers {
		if strings.HasSuffix(sizeStr, suffix) {
			numStr := strings.TrimSuffix(sizeStr, suffix)
			if num, err := strconv.ParseFloat(numStr, 64); err == nil {
				return uint64(num * float64(multiplier))
			}
		}
	}
	
	if num, err := strconv.ParseUint(sizeStr, 10, 64); err == nil {
		return num
	}
	
	return 0
}