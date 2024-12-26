package back

import (
	"log"
	"math"
	"math/rand"
	"time"
)

type Agent interface {
	Start()
	Percept(*Environment)
	Deliberate()
	Act(*Environment)
	Coord() Coord
	Species() int
	Orientation() float64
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

type Vector struct {
	X float64
	Y float64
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
	env         *Environment
	vitesse     Vector
	species     int
	orientation float64
	lastCoord   Coord
}

//set de sardines

var SetSardines []Sardine

func NewSardine(id string, env *Environment /*syncChan chan int,*/, r int, c int) *Sardine {
	NewS := Sardine{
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
		Vector{X: float64(rand.Intn(r)), Y: float64(rand.Intn(c))},
		1,
		0.00, // a revoir, coordonnée et orientation arbitraire au moment du lancement
		Coord{0, 0},
	}
	SetSardines = append(SetSardines, NewS)
	return &NewS
}

func (ag *Sardine) ID() AgentID {
	return ag.id
}

func (ag *Sardine) Species() int {
	return ag.species
}

func (ag *Sardine) Coord() Coord {
	return ag.coord
}

func (ag *Sardine) Orientation() float64 {
	return ag.orientation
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

			time.Sleep(200 * time.Millisecond) //Cooldown

			//ag.syncChan <- step
		}
	}()

}

// les sardines relèvent les sardines qu'elles percoivent

func (ag *Sardine) Percept(env *Environment) {
	neighbors := []Coord{}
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
				//s'il y a une sardine, elle garde
				if env.state[newX][newY] == 1 {
					neighbors = append(neighbors, Coord{X: uint64(newX), Y: uint64(newY)})
				}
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

			//direction des sardines
			dy := float64(int64(ag.target.X) - int64(ag.coord.X))
			dx := float64(int64(ag.target.Y) - int64(ag.coord.Y))

			ag.orientation = math.Atan2(dy, dx)

			env.Do(Move, ag.coord, ag.target, ag.species)
			ag.coord = ag.target
		} else {
			log.Println("Aucune perception disponible.")
		}

	}
}

type Barraccuda struct {
	id          AgentID
	decision    Action
	coord       Coord
	target      Coord
	percept     []Coord
	speed       int
	hunger      int
	energy      int
	vision      int
	env         *Environment
	species     int
	orientation float64
	lastCoord   Coord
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
		0.00, // a revoir, coordonnée et orientation arbitraire au moment du lancement
		Coord{0, 0},
	}
}

func (ag *Barraccuda) ID() AgentID {
	return ag.id
}

func (ag *Barraccuda) Species() int {
	return ag.species
}

func (ag *Barraccuda) Coord() Coord {
	return ag.coord
}

func (ag *Barraccuda) Orientation() float64 {
	return ag.orientation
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

			// direction du barracuda
			dx := float64(int64(ag.target.Y) - int64(ag.coord.Y))
			dy := float64(int64(ag.target.X) - int64(ag.coord.X))
			ag.orientation = math.Atan2(dy, dx)

			ag.lastCoord = ag.coord
			ag.coord = ag.target

			env.Do(Move, ag.coord, ag.target, ag.species)
			ag.coord = ag.target

		} else {
			log.Println("Aucune perception disponible.")
		}
	}
}
