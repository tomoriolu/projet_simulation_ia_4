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
	obj        []Objet
	agentCount int
	rows       int
	cols       int
	state      [][]uint64
}

func NewEnvironment(ags []Agent, obj []Objet, r int, c int) *Environment {
	matrix := make([][]uint64, r)
	for i := range matrix {
		matrix[i] = make([]uint64, c)
	}
	return &Environment{
		ags:        ags,
		obj:        obj,
		agentCount: len(ags),
		rows:       r,
		cols:       c,
		state:      matrix,
	}
}

func (env *Environment) AddAgent(agt Agent) {
	env.ags = append(env.ags, agt)
	env.agentCount++
}

func (env *Environment) AddObjet(obj Objet) {
	env.obj = append(env.obj, obj)
}

func (env *Environment) Do(a Action, c Coord, newc Coord, species int) (err error) {
	//log.Println("Acquiring RLock")
	env.Lock()
	defer func() {
		//log.Println("Releasing RLock")
		env.Unlock()
	}()

	switch a {
	case Move:
		if newc.X < uint64(env.rows) && newc.Y < uint64(env.cols) {
			env.state[c.X][c.Y] = 0
			env.state[newc.X][newc.Y] = uint64(species)
		} else {
			return fmt.Errorf("mouvement hors limites : %v", newc)
		}
		return nil
	case Flee:
		if newc.X < uint64(env.rows) && newc.Y < uint64(env.cols) {
			env.state[c.X][c.Y] = 0
			env.state[newc.X][newc.Y] = uint64(species)
		} else {
			return fmt.Errorf("mouvement hors limites : %v", newc)
		}
		return nil
	case Predate:
		env.ReplaceAgentByother(c, newc, species, 1)
	case Catch:
		env.ReplaceAgentByother(c, newc, species, 2)
	case Noop:
		return nil
	}
	return fmt.Errorf("bad action number %d", a)
}

func (env *Environment) ReplaceAgentByother(c Coord, newc Coord, self int, target int) (err error) {
	if env.state[newc.X][newc.Y] == uint64(target) { // sardine on the target
		// Identify the sardine
		for _, agt := range env.ags {
			if agt.Coord() == newc && agt.Species() == target {
				env.RemoveAgent(agt)
				break
			}
		}
		// update the state
		env.state[c.X][c.Y] = 0
		env.state[newc.X][newc.Y] = uint64(self)
	} else { // only update the state
		if newc.X < uint64(env.rows) && newc.Y < uint64(env.cols) {
			env.state[c.X][c.Y] = 0
			env.state[newc.X][newc.Y] = uint64(self)
		} else {
			return fmt.Errorf("mouvement hors limites : %v", newc)
		}
	}
	return nil

}

// pour obtenir les états de l'environnement
func (env *Environment) State() [][]uint64 {
	//log.Println("Acquiring RLock")
	env.RLock()
	defer func() {
		//log.Println("Releasing RLock")
		env.RUnlock()
	}()

	return env.state
}

// getter des agents de l'environnement
func (env *Environment) Agents() []Agent {
	//log.Println("Acquiring RLock")
	env.RLock()
	defer func() {
		//log.Println("Releasing RLock")
		env.RUnlock()
	}()
	return env.ags
}

func (env *Environment) Bounds() Coord {
	return Coord{uint64(env.rows), uint64(env.cols)}
}

func (env *Environment) RemoveAgent(agt Agent) {

	agt.Stop()

	// Find the agent to supress
	newAgents := []Agent{}
	for _, agent := range env.ags {
		if agent.AgentID() != agt.AgentID() {
			newAgents = append(newAgents, agent)
		}
	}
	env.ags = newAgents
	env.agentCount = len(newAgents)
}
