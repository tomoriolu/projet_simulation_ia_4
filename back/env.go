package back

import "sync"

type Environment struct {
	sync.RWMutex
	ags        []Agent
	agentCount int

	noopCount uint64
}
