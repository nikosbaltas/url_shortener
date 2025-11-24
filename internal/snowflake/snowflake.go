package snowflake

import (
	"errors"
	"sync"
	"time"
)

const (
	epoch        = 1704067200000 //Jan 1, 2024 UTC in ms
	nodeBits     = 10
	sequenceBits = 12

	maxNodeID   = (1 << nodeBits) - 1     //1023
	maxSequence = (1 << sequenceBits) - 1 //4095

	nodeShift      = sequenceBits            //12
	timestampShift = nodeBits + sequenceBits //22

)

// Node ID must be in the range [0,1023]
// The ID is composed as [timestamp][node_id][sequence]

func currentTimeMillis() int64 {
	return time.Now().UnixMilli()
}

func waitNextMillis(lastTimestamp int64) int64 {
	now := currentTimeMillis()

	for now <= lastTimestamp {
		now = currentTimeMillis()
	}

	return now
}

type Generator struct {
	nodeID        int64
	lastTimestamp int64
	sequence      int64
	mu            sync.Mutex
}

func NewGenerator(nodeID int64) (*Generator, error) {
	if nodeID < 0 || nodeID > maxNodeID {
		return nil, errors.New("node ID must be between 0 and 1023")
	}

	return &Generator{
		nodeID:        nodeID,
		lastTimestamp: 0,
		sequence:      0,
	}, nil
}

func (g *Generator) Generate() (int64, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := currentTimeMillis()

	// Handle the clock moving backwards
	if now < g.lastTimestamp {
		return 0, errors.New("clock moved backwards, refusing to generate ID")
	}

	if now == g.lastTimestamp {
		// Same millisecond: increment the sequence
		g.sequence++

		// Sequence overflow: wait for next millisecond
		if g.sequence > maxSequence {
			now = waitNextMillis(g.lastTimestamp)
			g.sequence = 0
		}
	} else {
		// New millisecond: reset sequence
		g.sequence = 0
	}

	g.lastTimestamp = now

	id := (now-epoch)<<timestampShift | g.nodeID<<nodeShift | g.sequence
	return id, nil
}
