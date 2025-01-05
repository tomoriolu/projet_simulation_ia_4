package back

import (
	"image/color"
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

func (env *Environment) AddAgent(agt Agent) {
	env.Lock()
	defer env.Unlock()
	env.ags = append(env.ags, agt)
	env.agentCount++
}

func (env *Environment) kill(predator Barracuda, prey Sardine) error {
	//fmt.Printf("%f", prey)
	//predator agent a utiliser après pour gérer sa faim TODO Augustin
	/*	env.Lock()
		defer env.Unlock()*/

	const killRadius = 6.0
	dist := EuclideanDistance(
		predator.Coord().X, predator.Coord().Y,
		prey.coord.X, prey.coord.Y,
	)
	DebugPointsList = nil

	DebugPointsList = append(DebugPointsList, DebugPoints{
		Coord: Coord{X: predator.coord.X, Y: predator.coord.Y},
		Color: color.RGBA{R: 252, G: 3, B: 65, A: 125},
	})
	DebugPointsList = append(DebugPointsList, DebugPoints{
		Coord: Coord{X: prey.coord.X, Y: prey.coord.Y},
		Color: color.RGBA{R: 2, G: 244, B: 65, A: 125},
	})

	if predator.target == nil {
		predator.prey = false
	}
	if dist < killRadius {
		if &prey != nil {
			env.RemoveAgent(predator.target)
			predator.target = nil
			predator.prey = false
			predator.predationCount = 0
		}
		predator.target = nil
		predator.prey = false
		predator.predationCount = 0
	}
	return nil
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
