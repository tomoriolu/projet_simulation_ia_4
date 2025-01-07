package back

import (
	"gitlab.utc.fr/jtchuend/projetsimulationia04/back/agents"
	"sync"
)

type Environment struct {
	sync.RWMutex
	ags        []agents.Agent
	agentCount int
	x          float64
	y          float64
}

func NewEnvironment(ags []agents.Agent, x, y float64) *Environment {
	return &Environment{
		ags:        ags,
		agentCount: len(ags),
		x:          x,
		y:          y,
	}
}

// Agents getter des agents de l'environment
func (env *Environment) Agents() []agents.Agent {
	env.RLock()
	defer env.RUnlock()
	copyOfAgents := make([]agents.Agent, len(env.ags))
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

func (env *Environment) AddAgent(agt agents.Agent) {
	env.Lock()
	defer env.Unlock()
	env.ags = append(env.ags, agt)
	env.agentCount++
}

// TODO A UTILISER DANS LE PERCEPT DES AGENTS
func (env *Environment) getNearPercepts(agt agents.Agent, radius float64) []agents.Agent {
	env.RLock()
	defer env.RUnlock()

	var nearAgents []agents.Agent
	for _, agent := range env.Agents() {
		if agents.EuclideanDistance(agent.Coord().X, agent.Coord().Y, agt.Coord().X, agt.Coord().Y) < radius {
			nearAgents = append(nearAgents, agent)
		}
	}

	return nearAgents
}

func (env *Environment) BarracudaKill(predator agents.Barracuda, prey agents.Sardine) error {
	dist := agents.EuclideanDistance(
		predator.Coord().X, predator.Coord().Y,
		prey.Coord().X, prey.Coord().Y,
	)

	if predator.Target == nil {
		predator.Prey = false
		return nil
	}

	const killRadius = 6.0 //a peut prêt de la taille du sprite du barracuda
	if dist < killRadius {
		if &prey != nil {
			env.RemoveAgent(predator.Target)
		}
		predator.Target = nil
		predator.Prey = false
		predator.PredationCount = 0
	}
	return nil
}

func (env *Environment) RemoveAgent(agt agents.Agent) {
	env.Lock()
	defer env.Unlock()

	agt.Stop()

	var newAgents []agents.Agent
	for _, agent := range env.ags {
		if agent.AgentID() != agt.AgentID() {
			newAgents = append(newAgents, agent)
		}
	}

	if agt.Species() == 1 {
		var newSetSardines []agents.Sardine
		for _, agent := range agents.SetSardines {
			if agent.AgentID() != agt.AgentID() {
				newSetSardines = append(newSetSardines, agent)
			}
		}
		agents.SetSardines = newSetSardines
	}

	env.ags = newAgents
	env.agentCount = len(newAgents)
}
