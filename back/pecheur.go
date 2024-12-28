package back

import "math/rand"

type Pecheur struct {
	id          AgentID
	decision    Action
	coord       Coord
	target      Coord
	percept     []Coord
	capacite    int
	env         *Environment
	species     int
	orientation float64
}

var SetPecheurs []Pecheur

func NewPecheur(id string, env *Environment, r int, c int) *Pecheur {
	newP := Pecheur{
		AgentID(id),
		Noop,
		Coord{X: uint64(rand.Intn(r)), Y: uint64(rand.Intn(c))},
		Coord{},
		[]Coord{},
		2,
		env,
		3,
		rand.Float64(),
	}
	SetPecheurs = append(SetPecheurs, newP)
	return &newP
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

}
func (ag *Pecheur) Deliberate() {

}
func (ag *Pecheur) Start() {

}
func (ag *Pecheur) Act(env *Environment) {

}
