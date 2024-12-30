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
	AgentID() AgentID
	Stop()
	Generation() int
	Sexe() string
}

type Action int64

const (
	Noop    = 0
	Talk    = 1
	Move    = 2
	Predate = 3
	Flee    = 4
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
	env             *Environment
	species         int
	orientation     float64
	lastCoord       Coord
	done            chan struct{}
	predator        bool
	predatorsCoords []Coord
	vitesse         Vector
	sexe            string // "male" ou "female"
	generation      int    // 0 = juvénile, 1 = adulte
}

// Méthode pour récupérer la génération de la sardine
func (ag *Sardine) Generation() int {
	return ag.generation
}

// Méthode pour récupérer le sexe de la sardine
func (ag *Sardine) Sexe() string {
	return ag.sexe
}

//set de sardines

var SetSardines []Sardine

func NewSardine(id string, env *Environment /*syncChan chan int,*/, r int, c int) *Sardine {
	NewS := Sardine{
		AgentID(id),
		Noop,
		Coord{X: uint64(rand.Intn(r)), Y: uint64(rand.Intn(c))},
		Coord{},
		[]Coord{},
		1,
		1,
		1,
		2000,
		//syncChan,
		env,

		1,
		rand.Float64() * 2 * math.Pi,
		Coord{0, 0},
		make(chan struct{}),
		false,
		[]Coord{},
		Vector{X: rand.Float64()*2 - 1, Y: rand.Float64()*2 - 1},
		"",
		1,
	}
	SetSardines = append(SetSardines, NewS)
	return &NewS
}

func (ag *Sardine) AgentID() AgentID {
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
		for {
			select {
			case <-ag.done: // Si un signal est reçu, arrêter la boucle
				log.Printf("%s stopping...\n", ag.id)
				return
			default:
				ag.Percept(env)
				ag.Deliberate()
				//log.Printf("decision %s", ag.decision)
				//ag.Act(env)
				ag.update(env)

				time.Sleep(100 * time.Millisecond) // Cooldown
			}
		}
	}()
}

func (ag *Sardine) Stop() {
	close(ag.done) // Close the channel, this sardine has been eaten
}

// les sardines relèvent les sardines qu'elles percoivent

func (ag *Sardine) Percept(env *Environment) {

	rows, cols := env.rows, env.cols
	x, y := int(ag.coord.X), int(ag.coord.Y)

	ag.percept = []Coord{}
	ag.predator = false
	ag.predatorsCoords = []Coord{}
	//using vision to detect predators
	for dx := -ag.vision; dx <= ag.vision; dx++ {
		for dy := -ag.vision; dy <= ag.vision; dy++ {
			if dx == 0 && dy == 0 { //case it's the coordinate of the agent
				continue
			}

			newX, newY := x+dx, y+dy
			if newX >= 0 && newX < rows && newY >= 0 && newY < cols {
				if env.state[newX][newY] == 2 { //there is a predator to run from !!
					ag.predator = true
					ag.predatorsCoords = append(ag.predatorsCoords, Coord{X: uint64(newX), Y: uint64(newY)})

				}
			}
		}
	}
	// if len(ag.predatorsCoords) == 0 {
	// 	ag.predator = false
	// }
	//list of movement
	for dx := -ag.energy; dx <= ag.energy; dx++ {
		for dy := -ag.energy; dy <= ag.energy; dy++ {
			if dx == 0 && dy == 0 { //case it's the coordinate of the agent
				continue
			}

			newX, newY := x+dx, y+dy

			if newX >= 0 && newX < rows && newY >= 0 && newY < cols {
				ag.percept = append(ag.percept, Coord{X: uint64(newX), Y: uint64(newY)})

			}
		}
	}

	//log.Println("percept %s", ag.percept)
}

func (ag *Sardine) Deliberate() {
	if ag.predator {
		ag.decision = Flee
	} else {
		ag.decision = Move
	} //else if rand.Float64() < 0.1 {
	//ag.decision = Noop
	//} else {
	//ag.decision = Move
	//}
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
		}
	} else if ag.decision == Flee {
		if len(ag.percept) > 0 {
			ag.target = Coord{X: ^uint64(0), Y: ^uint64(0)}
			var score float64 = 0
			for _, moves := range ag.percept {
				var sum float64 = 0
				for _, pred := range ag.predatorsCoords {
					sum += EuclidianDistance(moves.X, moves.Y, pred.X, pred.Y)
				}
				if sum > score {
					score = sum
					ag.target = moves
				}
			}
			//ag.target = selected

			// direction du barracuda
			dx := float64(int64(ag.target.Y) - int64(ag.coord.Y))
			dy := float64(int64(ag.target.X) - int64(ag.coord.X))
			ag.orientation = math.Atan2(dy, dx)

			ag.lastCoord = ag.coord
			ag.coord = ag.target
			// if ag.target.X == ag.coord.X && ag.target.Y == ag.coord.Y {
			// 	log.Printf("La sardine semble bloquée à la même position : %v", ag.coord)
			// }

			env.Do(Flee, ag.coord, ag.target, ag.species)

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
	prey        bool
	preyTarget  Coord
}

// Generation implements Agent.
func (ag *Barraccuda) Generation() int {
	panic("unimplemented")
}

// Sexe implements Agent.
func (ag *Barraccuda) Sexe() string {
	panic("unimplemented")
}

// Stop implements Agent.
func (ag *Barraccuda) Stop() {
	panic("unimplemented")
}

// AgentID implements Agent.
func (ag *Barraccuda) AgentID() AgentID {
	return ag.id
}

func NewBarraccuda(id string, env *Environment, r int, c int) *Barraccuda {
	return &Barraccuda{
		AgentID(id),
		Noop,
		Coord{X: uint64(rand.Intn(r)), Y: uint64(rand.Intn(c))},
		Coord{}, []Coord{},
		1,
		1,
		2,
		10,
		env,
		2,
		0.00, // a revoir, coordonnée et orientation arbitraire au moment du lancement
		Coord{0, 0},
		false, //True for prey in his vision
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
			time.Sleep(100 * time.Millisecond) // Cooldown
		}
	}()
}

func (ag *Barraccuda) Percept(env *Environment) {
	ag.decision = Noop
	ag.target = Coord{0, 0}
	rows, cols := env.rows, env.cols
	x, y := int(ag.coord.X), int(ag.coord.Y)
	ag.percept = []Coord{}
	//ag.preyTarget = Coord{X: uint64(100000), Y: uint64(100000)}
	ag.preyTarget = Coord{X: ^uint64(0), Y: ^uint64(0)}
	ag.prey = false
	//using vision
	for dx := -ag.vision; dx <= ag.vision; dx++ {
		for dy := -ag.vision; dy <= ag.vision; dy++ {
			if dx == 0 && dy == 0 { //case it's the coordinate of the agent
				continue
			}

			newX, newY := x+dx, y+dy
			if newX >= 0 && newX < rows && newY >= 0 && newY < cols {
				if env.state[newX][newY] == 1 { //at least one prey in its vision
					ag.prey = true
					if EuclidianDistance(uint64(newX), uint64(newY), ag.coord.X, ag.coord.Y) < EuclidianDistance(ag.preyTarget.X, ag.preyTarget.Y, ag.coord.X, ag.coord.Y) {
						ag.preyTarget = Coord{X: uint64(newX), Y: uint64(newY)}
					}
				}
			}
		}
	}
	//for moving
	for dx := -ag.vision; dx <= ag.vision; dx++ {
		for dy := -ag.energy; dy <= ag.energy; dy++ {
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
	if ag.prey {
		ag.decision = Predate
	} else if rand.Float64() < 0.1 {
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

			// direction du barracuda
			dx := float64(int64(selected.Y) - int64(ag.coord.Y))
			dy := float64(int64(selected.X) - int64(ag.coord.X))
			ag.orientation = math.Atan2(dy, dx)

			ag.lastCoord = ag.coord
			ag.coord = selected

			env.Do(Move, ag.coord, selected, ag.species)
			ag.coord = selected
		}
	} else if ag.decision == Predate {
		if len(ag.percept) > 0 {
			selected := Coord{X: ^uint64(0), Y: ^uint64(0)}

			// Chercher la position la plus proche dans la perception
			for _, move := range ag.percept {
				if EuclidianDistance(move.X, move.Y, ag.coord.X, ag.coord.Y) < EuclidianDistance(selected.X, selected.Y, ag.coord.X, ag.coord.Y) {
					selected = move
				}
			}

			ag.target = selected

			// Direction du barracuda vers la cible
			dx := float64(int64(ag.target.Y) - int64(ag.coord.Y))
			dy := float64(int64(ag.target.X) - int64(ag.coord.X))
			ag.orientation = math.Atan2(dy, dx)

			ag.lastCoord = ag.coord
			ag.coord = ag.target

			env.Do(Predate, ag.coord, ag.target, ag.species)
		} else {
			log.Println("Aucune perception disponible.")
		}
	}
}

func EuclidianDistance(x1, y1, x2, y2 uint64) float64 {
	dx := int64(x2) - int64(x1)
	dy := int64(y2) - int64(y1)

	return math.Sqrt(float64(dx*dx + dy*dy))
}
