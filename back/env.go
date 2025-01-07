package back

import (
	"sync"
)

const (
	screenWidth  = 200
	screenHeight = 200
)

type Environment struct {
	sync.RWMutex
	ags        []Agent
	agentCount int
	x          float64
	y          float64
}

func NewEnvironment(ags []Agent, x, y float64) *Environment {
	return &Environment{
		ags:        ags,
		agentCount: len(ags),
		x:          x,
		y:          y,
	}
}

// Agents getter des agents de l'environment
func (env *Environment) Agents() []Agent {
	env.RLock()
	defer env.RUnlock()
	copyOfAgents := make([]Agent, len(env.ags))
	copy(copyOfAgents, env.ags)
	return copyOfAgents
}

// X getter en X
func (env *Environment) X() float64 {
	env.RLock()
	defer env.RUnlock()
	return env.x
}

// Y getter en Y
func (env *Environment) Y() float64 {
	env.RLock()
	defer env.RUnlock()
	return env.y
}

func (env *Environment) Bounds() Coord {
	return Coord{
		X: env.x,
		Y: env.y,
	}
}

func (env *Environment) AddAgent(agt Agent) {
	env.Lock()
	defer env.Unlock()
	env.ags = append(env.ags, agt)
	env.agentCount++
}

func (env *Environment) getNearPercepts(agt Agent, radius float64) []Agent {
	env.RLock()
	defer env.RUnlock()

	var nearAgents []Agent
	for _, agent := range env.Agents() {
		if EuclideanDistance(agent.Coord().X, agent.Coord().Y, agt.Coord().X, agt.Coord().Y) < radius {
			nearAgents = append(nearAgents, agent)
		}
	}

	return nearAgents
}

func (env *Environment) barracudaKill(predator Barracuda, prey Sardine) error {
	dist := EuclideanDistance(
		predator.Coord().X, predator.Coord().Y,
		prey.coord.X, prey.coord.Y,
	)

	if predator.target == nil {
		predator.prey = false
		return nil
	}

	const killRadius = 6.0 //a peut prêt de la taille du sprite du barracuda
	if dist < killRadius {
		if &prey != nil {
			env.RemoveAgent(predator.target)
		}
		predator.target = nil
		predator.prey = false
		predator.predationCount = 0
	}
	return nil
}

func (env *Environment) RemoveAgent(agt Agent) {
	env.Lock()
	defer env.Unlock()

	agt.Stop()

	var newAgents []Agent
	for _, agent := range env.ags {
		if agent.AgentID() != agt.AgentID() {
			newAgents = append(newAgents, agent)
		}
	}

	if agt.Species() == 1 {
		var newSetSardines []Sardine
		for _, agent := range SetSardines {
			if agent.AgentID() != agt.AgentID() {
				newSetSardines = append(newSetSardines, agent)
			}
		}
		SetSardines = newSetSardines
	}

	env.ags = newAgents
	env.agentCount = len(newAgents)
}
