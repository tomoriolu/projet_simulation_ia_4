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
	width      float64
	height     float64
}

func NewEnvironment(ags []Agent, width, height float64) *Environment {
	return &Environment{
		ags:        ags,
		agentCount: len(ags),
		width:      width,
		height:     height,
	}
}

func (env *Environment) AddAgent(agt Agent) {
	env.ags = append(env.ags, agt)
	env.agentCount++
}

func (env *Environment) Do(action Action, predator Barracuda) error {
	//fmt.Printf("%f", targetCoord)
	//predator agent a utiliser après pour gérer sa faim TODO Augustin
	env.Lock()
	defer env.Unlock()

	if action == Predate {
		const killRadius = 2.0

		// sardine
		dist := EuclideanDistance(
			predator.Coord().X, predator.Coord().Y,
			predator.coordTarget.X, predator.coordTarget.X,
		)
		if dist < killRadius {
			target := getAgent(env, predator.preyTarget)
			env.RemoveAgent(target)
			predator.prey = false
			predator.preyTarget = ""
			predator.coordTarget = Coord{0, 0}
			// une sardine mangée par pas, il faudrait même peut-être mettre un temps d'attente
		}
	}

	return nil
}

// getter des agents de l'environnement
func (env *Environment) Agents() []Agent {
	env.RLock()
	defer func() {
		env.RUnlock()
	}()
	return env.ags
}

func (env *Environment) Bounds() Coord {
	return Coord{
		X: env.width,
		Y: env.height,
	}
}

func (env *Environment) RemoveAgent(agt Agent) {

	agt.Stop()

	newAgents := []Agent{}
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

func getAgent(env *Environment, id AgentID) Agent {
	// env.RLock()
	// defer env.RUnlock()
	//log.Printf("Searching for agent with ID: %v", id)
	//log.Printf("List of agents: %v", len(env.Agents()))
	for _, agent := range env.ags {
		//log.Printf("Checking agent ID: %v", agent.AgentID())
		if agent.AgentID() == id {
			//log.Printf("Found agent with ID: %v", id)
			return agent
		}
	}
	//log.Printf("Agent with ID: %v not found", id)
	return nil
}
