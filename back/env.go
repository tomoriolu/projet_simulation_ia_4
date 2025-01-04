package back

import (
	"fmt"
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

func (env *Environment) Do(action Action, predator Agent, targetCoord Coord) error {
	//fmt.Printf("%f", targetCoord)
	//predator agent a utiliser après pour gérer sa faim TODO Augustin
	env.Lock()
	defer env.Unlock()

	if action == Predate {
		const killRadius = 20.0
		for _, agt := range env.ags {
			if agt.Species() == 1 { // sardine
				dist := EuclideanDistance(
					agt.Coord().X, agt.Coord().Y,
					targetCoord.X, targetCoord.Y,
				)
				fmt.Printf("%f \n", dist) //TODO Augustin, à comparer avec l'autre distance on voit une incohérence
				if dist < killRadius {
					env.RemoveAgent(agt)
					break // une sardine mangée par pas, il faudrait même peut-être mettre un temps d'attente
				}
			}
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
