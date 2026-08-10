package id

import (
	"sync"
	"time"
)

// 简易雪花（与内核 TSID 语义独立，仅用于菜单 SQL 占位 ID）。
var (
	mu     sync.Mutex
	lastMs int64
	seq    int64
)

const (
	epoch       int64 = 1704067200000 // 2024-01-01
	workerBits  uint  = 5
	sequenceBits uint = 12
)

func Next() int64 {
	mu.Lock()
	defer mu.Unlock()
	now := time.Now().UnixMilli()
	if now == lastMs {
		seq = (seq + 1) & ((1 << sequenceBits) - 1)
		if seq == 0 {
			for now <= lastMs {
				now = time.Now().UnixMilli()
			}
		}
	} else {
		seq = 0
	}
	lastMs = now
	return ((now - epoch) << (workerBits + sequenceBits)) | (1 << sequenceBits) | seq
}
