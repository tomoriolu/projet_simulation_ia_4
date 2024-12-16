package back

import "fmt"

type Environment struct {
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

func (env *Environment) Do(a Action, c Coord, newc Coord) (err error) {
	switch a {
	case Move:
		if newc.X < uint64(env.rows) && newc.Y < uint64(env.cols) {
			env.state[c.X][c.Y] = 0
			env.state[newc.X][newc.Y] = 1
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
	return env.state
}
