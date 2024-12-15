package back

import (
	"fmt"
	"log"
	"time"
)

type Simu struct {
	env         Environment
	agents      []Agent
	maxDuration time.Duration
	startTime   time.Time
	done        bool
}

func NewSimulation(agentCount int, r int, c int, maxDuration time.Duration) *Simu {
	ags := make([]Agent, 0, agentCount)
	for i := 0; i < agentCount; i++ {
		id := fmt.Sprintf("Agent #%d", i)
		ag := NewSardine(id, r, c)
		ags = append(ags, ag)
	}

	env := *NewEnvironment(ags, r, c)
	return &Simu{env: env, agents: ags, maxDuration: maxDuration}
}

func (simu *Simu) Start() {
	log.Printf("Démarrage de la simulation avec %d agents", len(simu.agents))

	// Démarrage des agents
	for _, agt := range simu.agents {
		agt.Start()
	}
	simu.startTime = time.Now()
}

func (simu *Simu) Step() bool {
	if simu.done {
		return false
	}

	for _, agt := range simu.agents {
		agt.Percept(&simu.env)
		agt.Deliberate()
		agt.Act(&simu.env)
	}

	//A voir l'intérer réel de log
	if time.Since(simu.startTime) > simu.maxDuration {
		simu.done = true
		log.Printf("Ending simulation")
		return false
	}

	return true
}

func (simu *Simu) Print() {}

func (simu *Simu) Log() {
	// not implemented
}

func (simu *Simu) Env() *Environment {
	return &simu.env
}
