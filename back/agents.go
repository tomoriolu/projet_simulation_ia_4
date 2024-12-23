package back

import (
	"log"
	"math/rand"
	"time"
)

type Agent interface {
	Start()
	Percept(*Environment)
	Deliberate()
	Act(*Environment)
	ID() AgentID
	Coord() Coord
}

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
	speed    int
	hunger   int
	energy   int
	vision   int
	//syncChan chan int
	env     *Environment
	species int
}

func NewSardine(id string, env *Environment /*syncChan chan int,*/, r int, c int) *Sardine {
	return &Sardine{
		AgentID(id),
		Noop,
		Coord{X: uint64(rand.Intn(r)), Y: uint64(rand.Intn(c))},
		Coord{}, []Coord{},
		1,
		1,
		10,
		2,
		//syncChan,
		env,
		1,
	}
}

func (ag *Sardine) ID() AgentID {
	return ag.id
}

func (ag *Sardine) Coord() Coord {
	return ag.coord
}

func (ag *Sardine) Start() {
	log.Printf("%s starting...\n", ag.id)
	go func() {
		env := ag.env
		//var step int
		for {
			//step = <-ag.syncChan

			ag.Percept(env)
			ag.Deliberate()
			ag.Act(env)

			time.Sleep(1 * time.Second) //Cooldown

			//ag.syncChan <- step
		}
	}()

}

func (ag *Sardine) Percept(env *Environment) {
	rows, cols := env.rows, env.cols
	x, y := int(ag.coord.X), int(ag.coord.Y)

	ag.percept = []Coord{}
	for dx := -ag.vision; dx <= ag.vision; dx++ {
		for dy := -ag.vision; dy <= ag.vision; dy++ {
			if dx == 0 && dy == 0 { //case it's the coordinate of the agent
				continue
			}

			newX, newY := x+dx, y+dy

			if newX >= 0 && newX < rows && newY >= 0 && newY < cols {
				ag.percept = append(ag.percept, Coord{X: uint64(newX), Y: uint64(newY)})
			}
		}
	}
}

func (ag *Sardine) Deliberate() {
	if rand.Float64() < 0.1 {
		ag.decision = Noop
	} else {
		ag.decision = Move
	}
}

func (ag *Sardine) Act(env *Environment) {
	if ag.decision == Noop {
		env.Do(Noop, Coord{}, Coord{}, 0)
	} else if ag.decision == Move {
		if len(ag.percept) > 0 {
			index := rand.Intn(len(ag.percept))
			selected := ag.percept[index]
			ag.target = selected
			env.Do(Move, ag.coord, ag.target, ag.species)
			ag.coord = ag.target
		} else {
			log.Println("Aucune perception disponible.")
		}

	}
}

type Barraccuda struct {
	id       AgentID
	decision Action
	coord    Coord
	target   Coord
	percept  []Coord
	speed    int
	hunger   int
	energy   int
	vision   int
	env      *Environment
	species  int
}

func NewBarraccuda(id string, env *Environment, r int, c int) *Barraccuda {
	return &Barraccuda{
		AgentID(id),
		Noop,
		Coord{X: uint64(rand.Intn(r)), Y: uint64(rand.Intn(c))},
		Coord{}, []Coord{},
		1,
		1,
		10,
		2,
		env,
		2,
	}
}

func (ag *Barraccuda) ID() AgentID {
	return ag.id
}

func (ag *Barraccuda) Coord() Coord {
	return ag.coord
}

func (ag *Barraccuda) Start() {
	log.Printf("%s starting...\n", ag.id)
	go func() { // Ajoutez cette boucle pour simuler leur comportement
		env := ag.env
		for {
			ag.Percept(env)
			ag.Deliberate()
			ag.Act(env)
			time.Sleep(1 * time.Second) // Cooldown
		}
	}()
}

func (ag *Barraccuda) Percept(env *Environment) {
	rows, cols := env.rows, env.cols
	x, y := int(ag.coord.X), int(ag.coord.Y)

	ag.percept = []Coord{}
	for dx := -ag.vision; dx <= ag.vision; dx++ {
		for dy := -ag.vision; dy <= ag.vision; dy++ {
			if dx == 0 && dy == 0 { //case it's the coordinate of the agent
				continue
			}

			newX, newY := x+dx, y+dy

			if newX >= 0 && newX < rows && newY >= 0 && newY < cols {
				ag.percept = append(ag.percept, Coord{X: uint64(newX), Y: uint64(newY)})
			}
		}
	}
}

func (ag *Barraccuda) Deliberate() {
	if rand.Float64() < 0.1 {
		ag.decision = Noop
	} else {
		ag.decision = Move
	}
}

func (ag *Barraccuda) Act(env *Environment) {
	if ag.decision == Noop {
		env.Do(Noop, Coord{}, Coord{}, 0)
	} else if ag.decision == Move {
		if len(ag.percept) > 0 {
			index := rand.Intn(len(ag.percept))
			selected := ag.percept[index]
			ag.target = selected
			env.Do(Move, ag.coord, ag.target, ag.species)
			ag.coord = ag.target
		} else {
			log.Println("Aucune perception disponible.")
		}

	}
}
