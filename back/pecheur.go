package back

import (
	"fmt"
	"log"
	"math"
	"math/rand"
	"time"
)

const MoveRadius = 100

type Pecheur struct {
	id          AgentID
	decision    Action
	coord       Coord
	target      Coord
	percept     []Coord
	capacite    int
	patience    int
	env         *Environment
	species     int
	orientation float64
}

var SetPecheurs []Pecheur

func NewPecheur(id string, env *Environment, r float64, c float64, cap int, pat int) *Pecheur {
	if cap > 10 || cap < 0 || pat > 10 || pat < 0 {
		fmt.Errorf("capacité pecheur non valide")
		return &Pecheur{}
	} else {
		newP := Pecheur{
			AgentID(id),
			Noop,
			Coord{X: float64(rand.Intn(int(r))), Y: float64(rand.Intn(int(c)))},
			Coord{},
			[]Coord{},
			cap,
			pat,
			env,
			3,
			rand.Float64(),
		}
		SetPecheurs = append(SetPecheurs, newP)
		return &newP
	}
}

func (ag *Pecheur) AgentID() AgentID {
	return ag.id
}

func (ag *Pecheur) Species() int {
	return ag.species
}

func (ag *Pecheur) Coord() Coord {
	return ag.coord
}

func (ag *Pecheur) Orientation() float64 {
	return ag.orientation
}
func (ag *Pecheur) Stop() {
	//unimplemented
}
func (ag *Pecheur) Percept(env *Environment) {
	for _, other := range env.Agents() {
		if other.AgentID() == ag.id {
			continue
		}
		dist := EuclideanDistance(ag.coord.X, ag.coord.Y, other.Coord().X, other.Coord().Y)
		if dist <= float64(MoveRadius) {
			ag.percept = append(ag.percept, other.Coord())
		}
	}

}
func (ag *Pecheur) Deliberate() {
	// il a une probabilité croissante avec sa capacité, d'attraper un poisson
	// il bouge ou pas en fonction de sa patience
	r := rand.Float64()
	p := float64(ag.capacite) / float64((1 + ag.capacite))
	if r > p {
		ag.decision = Move
	} else {
		r := rand.Float64()
		p := float64(ag.capacite) / float64((1 + ag.capacite))
		if r <= p {
			ag.decision = Catch
		} else {
			ag.decision = Noop
		}
	}

}
func (ag *Pecheur) Start() {
	log.Printf("%s starting...\n", ag.id)
	go func() {
		env := ag.env
		for {
			ag.Percept(env)
			ag.Deliberate()
			ag.Act(env)
			time.Sleep(1000 * time.Millisecond)
		}
	}()
}
func (ag *Pecheur) Act(env *Environment) {
	if ag.decision == Noop {
		//plus d'env à modifier donc do nothing
	} else if ag.decision == Move {
		if len(ag.percept) > 0 {
			index := rand.Intn(len(ag.percept))
			ag.target = ag.percept[index]
			dy := float64(int64(ag.target.X) - int64(ag.coord.X))
			dx := float64(int64(ag.target.Y) - int64(ag.coord.Y))

			ag.orientation = math.Atan2(dy, dx)

			ag.coord = ag.target
		}
	} else if ag.decision == Catch {
		//sensibilité de l'entourage
		for i := ag.coord.X - 2; i < ag.coord.X+2; i++ {
			for j := ag.coord.X - 2; j < ag.coord.X+2; j++ {
				newc := Coord{i, j}
				if i < screenHeight && j < screenWidth {
					env.ReplaceAgentByother(ag.coord, newc, ag.species, 2)
				}
			}
		}

	}

}

func (env *Environment) ReplaceAgentByother(c Coord, newc Coord, self int, target int) (err error) {

	for _, agt := range env.ags {
		if agt.Coord() == newc && agt.Species() == target {
			env.RemoveAgent(agt)
			break
		}
	}
	return nil
}
