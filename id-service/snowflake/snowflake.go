package snowflake

import (
	"sync"
	"time"
)

const (
	epoch        = int64(1700000000000) // custom start date (ms) — Nov 2023
	machineBits  = 10
	sequenceBits = 12
	maxSequence  = -1 ^ (-1 << sequenceBits) // 4095
)

type Generator struct {
	mu        sync.Mutex
	machineID int64
	sequence  int64
	lastMS    int64
}

func New(machineID int64) *Generator {
	return &Generator{machineID: machineID}
}

func (g *Generator) Generate() int64 {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := time.Now().UnixMilli() - epoch

	if now == g.lastMS {
		g.sequence = (g.sequence + 1) & maxSequence
		if g.sequence == 0 {
			// sequence exhausted — wait for next millisecond
			for now <= g.lastMS {
				now = time.Now().UnixMilli() - epoch
			}
		}
	} else {
		g.sequence = 0
	}

	g.lastMS = now

	return (now << (machineBits + sequenceBits)) |
		(g.machineID << sequenceBits) |
		g.sequence
}
