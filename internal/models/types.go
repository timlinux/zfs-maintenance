// Copyright (c) 2025 ZFS Status Panel Contributors

package models

import "time"

type PoolStatus string

const (
	PoolOnline   PoolStatus = "ONLINE"
	PoolDegraded PoolStatus = "DEGRADED"
	PoolFaulted  PoolStatus = "FAULTED"
	PoolOffline  PoolStatus = "OFFLINE"
	PoolUnknown  PoolStatus = "UNKNOWN"
)

type ScrubStatus string

const (
	ScrubNone       ScrubStatus = "none"
	ScrubInProgress ScrubStatus = "in_progress"
	ScrubCompleted  ScrubStatus = "completed"
	ScrubCanceled   ScrubStatus = "canceled"
)

type Pool struct {
	Name        string     `json:"name"`
	Status      PoolStatus `json:"status"`
	Capacity    Capacity   `json:"capacity"`
	Health      Health     `json:"health"`
	Scrub       ScrubInfo  `json:"scrub"`
	Devices     []Device   `json:"devices"`
	LastUpdated time.Time  `json:"last_updated"`
}

type Capacity struct {
	Total     uint64  `json:"total"`
	Used      uint64  `json:"used"`
	Available uint64  `json:"available"`
	Percent   float64 `json:"percent"`
}

type Health struct {
	ReadErrors  uint64 `json:"read_errors"`
	WriteErrors uint64 `json:"write_errors"`
	CksumErrors uint64 `json:"cksum_errors"`
}

type ScrubInfo struct {
	Status    ScrubStatus `json:"status"`
	Progress  float64     `json:"progress"`
	Repaired  uint64      `json:"repaired"`
	StartTime *time.Time  `json:"start_time"`
	EndTime   *time.Time  `json:"end_time"`
	Duration  string      `json:"duration"`
	NextScrub *time.Time  `json:"next_scrub"`
}

type Device struct {
	Name        string     `json:"name"`
	Status      PoolStatus `json:"status"`
	ReadErrors  uint64     `json:"read_errors"`
	WriteErrors uint64     `json:"write_errors"`
	CksumErrors uint64     `json:"cksum_errors"`
	Type        string     `json:"type"`
}

type Filesystem struct {
	Name        string    `json:"name"`
	Used        uint64    `json:"used"`
	Available   uint64    `json:"available"`
	Refer       uint64    `json:"refer"`
	Mountpoint  string    `json:"mountpoint"`
	LastUpdated time.Time `json:"last_updated"`
}

type IOStats struct {
	Pool      string    `json:"pool"`
	Alloc     uint64    `json:"alloc"`
	Free      uint64    `json:"free"`
	ReadOps   uint64    `json:"read_ops"`
	WriteOps  uint64    `json:"write_ops"`
	ReadBW    uint64    `json:"read_bw"`
	WriteBW   uint64    `json:"write_bw"`
	Timestamp time.Time `json:"timestamp"`
}

type SystemInfo struct {
	Pools       []Pool       `json:"pools"`
	Filesystems []Filesystem `json:"filesystems"`
	IOStats     []IOStats    `json:"io_stats"`
	LastRefresh time.Time    `json:"last_refresh"`
}
