package back

import (
	"log"
	"math/rand"
)

type Agent interface {
	Start()
	Percept(*Environment)
	Deliberate()
	Act(*Environment)
	ID() AgentID
}

var typeofTalk = []string{"Hey", "Yo", "Salut"}

type Action int64

const (
	Noop = 0
	Talk = 1
	Move = 2
)

type Coord struct {
	X uint64
	Y uint64
}

type AgentID string

type Sardine struct {
	id       AgentID
	decision Action
	coord    Coord
	target   Coord
	percept  []Coord
}

func NewSardine(id string, r int, c int) *Sardine {
	return &Sardine{AgentID(id), Noop, Coord{X: uint64(rand.Intn(r)), Y: uint64(rand.Intn(c))}, Coord{}, []Coord{}}
}

func (ag *Sardine) ID() AgentID {
	return ag.id
}

func (ag *Sardine) Start() {
	log.Printf("%s starting...\n", ag.id)
}

func (ag *Sardine) Percept(env *Environment) {
	rows, cols := env.rows, env.cols
	x, y := int(ag.coord.X), int(ag.coord.Y) // Convertissez en `int` pour gérer les indices négatifs

	ag.percept = []Coord{}
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			if dx == 0 && dy == 0 {
				continue
			}

			newX, newY := x+dx, y+dy

			// Vérifiez si les nouvelles coordonnées sont dans les limites
			if newX >= 0 && newX < rows && newY >= 0 && newY < cols {
				ag.percept = append(ag.percept, Coord{X: uint64(newX), Y: uint64(newY)})
			}
		}
	}
}

// func (ag *Sardine) Percept(env *Environment) {
// 	rows, cols := env.rows, env.cols
// 	x, y := ag.coord.X, ag.coord.Y
// 	ag.percept = []Coord{}
// 	for dx := -1; dx <= 1; dx++ {
// 		for dy := -1; dy <= 1; dy++ {
// 			if dx == 0 && dy == 0 {
// 				continue
// 			}
// 			newX := x + uint64(dx)
// 			newY := y + uint64(dy)
// 			if newX >= 0 && newX < uint64(rows) && newY >= 0 && newY < uint64(cols) {
// 				ag.percept = append(ag.percept, Coord{newX, newY})
// 			}
// 		}
// 	}
// }

func (ag *Sardine) Deliberate() {
	if rand.Float64() < 0.1 {
		ag.decision = Noop
	} else {
		ag.decision = Move
	}
}

func (ag *Sardine) Act(env *Environment) {
	if ag.decision == Noop {
		env.Do(Noop, Coord{}, Coord{})
	} else if ag.decision == Move {
		if len(ag.percept) > 0 {
			index := rand.Intn(len(ag.percept))
			selected := ag.percept[index]
			ag.target = selected
			env.Do(Move, ag.coord, ag.target)
			ag.coord = ag.target
		} else {
			log.Println("Aucune perception disponible.")
		}

	}
}
