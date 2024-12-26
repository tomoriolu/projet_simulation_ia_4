package back

import (
	"fmt"
	"sync"
)

const (
	screenWidth  = 1200
	screenHeight = 800
)

type Environment struct {
	sync.RWMutex
	ags        []Agent
	agentCount int
	rows       int
	cols       int
	state      [][]uint64
}

func NewEnvironment(ags []Agent, r int, c int) *Environment {
	matrix := make([][]uint64, r)
	for i := range matrix {
		matrix[i] = make([]uint64, c)
	}
	return &Environment{
		ags:        ags,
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

func (env *Environment) Do(a Action, c Coord, newc Coord, species int) (err error) {
	env.Lock()
	defer env.Unlock()

	switch a {
	case Move:
		if newc.X < uint64(env.rows) && newc.Y < uint64(env.cols) {
			env.state[c.X][c.Y] = 0
			env.state[newc.X][newc.Y] = uint64(species)
		} else {
			return fmt.Errorf("mouvement hors limites : %v", newc)
		}
		return nil

	case Noop:
		return nil
	}
	return fmt.Errorf("bad action number %d", a)
}

// pour obtenir les états de l'environnement
func (env *Environment) State() [][]uint64 {
	env.RLock()
	defer env.RUnlock()

	return env.state
}

// getter des agents de l'environnement
func (env *Environment) Agents() []Agent {
	env.RLock()
	defer env.RUnlock()
	return env.ags
}

func (env *Environment) Bounds() Coord {
	return Coord{uint64(env.rows), uint64(env.cols)}
}
