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
	Vision() float64
	AgentID() AgentID
	Stop()
}

type Action int64

const (
	Noop    = 0
	Talk    = 1
	Move    = 2
	Predate = 3
	Flee    = 4
	Catch   = 5
)

type Coord struct {
	X float64
	Y float64
}

type Vector struct {
	X float64
	Y float64
}

type AgentID string

type Sardine struct {
	id                   AgentID
	decision             Action
	coord                Coord
	target               Coord
	percept              []Coord
	hunger               int
	energy               int
	boidvision           float64
	vision               float64
	env                  *Environment
	species              int
	orientation          float64
	lastCoord            Coord
	done                 chan struct{}
	predator             bool
	predatorsCoords      []Coord
	speed                Vector
	sprint               bool
	lastReproductionTime time.Time
	//sexe            string // "male" ou "female"
	//generation      int    // 0 = juvénile, 1 = adulte

}

// Méthode pour récupérer la génération de la sardine
/*func (ag *Sardine) Generation() int {
	return ag.generation
}

// Méthode pour récupérer le sexe de la sardine
func (ag *Sardine) Sexe() string {
	return ag.sexe
}*/

// set de sardines
var SetSardines []Sardine

func NewSardine(id string, env *Environment, r float64, c float64) *Sardine {
	NewS := Sardine{
		id:                   AgentID(id),
		decision:             Move,
		coord:                Coord{X: float64(rand.Intn(int(r))), Y: float64(rand.Intn(int(c)))},
		target:               Coord{},
		percept:              []Coord{},
		hunger:               1,
		energy:               50,
		boidvision:           70,
		vision:               50,
		env:                  env,
		species:              1,
		orientation:          0.00,
		lastCoord:            Coord{0, 0},
		done:                 make(chan struct{}),
		predator:             false,
		predatorsCoords:      []Coord{},
		speed:                Vector{X: rand.Float64()*2 - 1, Y: rand.Float64()*2 - 1},
		sprint:               false,
		lastReproductionTime: time.Time{},
		//sexe:            "",
		//generation:      1,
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

func (ag *Sardine) Vision() float64 {
	return ag.vision
}

func (ag *Sardine) Orientation() float64 {
	return ag.orientation
}

func (ag *Sardine) BoidVision() float64 {
	return ag.boidvision
}

func (ag *Sardine) Start() {
	log.Printf("%s starting...\n", ag.id)
	go func() {
		env := ag.env
		for {
			select {
			case <-ag.done:
				log.Printf("%s stopping...\n", ag.id)
				return
			default:
				ag.Percept(env)
				ag.Deliberate()
				ag.Act(env)

				baseCooldown := 50.0
				if ag.sprint {
					baseCooldown /= 1.1
				}
				time.Sleep(time.Duration(baseCooldown) * time.Millisecond)
			}
		}
	}()
}

func (ag *Sardine) Stop() {
	close(ag.done) // close the channel, this sardine has been eaten
}

func (ag *Sardine) Percept(env *Environment) {
	ag.percept = nil
	ag.predator = false
	ag.predatorsCoords = nil

	for _, other := range env.Agents() {
		if other.AgentID() == ag.id {
			continue
		}
		dist := EuclideanDistance(ag.coord.X, ag.coord.Y, other.Coord().X, other.Coord().Y)
		if dist <= float64(ag.vision) {
			if other.Species() == 2 {
				ag.predator = true
				ag.predatorsCoords = append(ag.predatorsCoords, other.Coord())
			}
		}
	}

	MoveRange := 1
	for dx := -MoveRange; dx <= MoveRange; dx++ {
		for dy := -MoveRange; dy <= MoveRange; dy++ {
			if dx == 0 && dy == 0 {
				continue
			}
			newX := ag.coord.X + float64(dx)
			newY := ag.coord.Y + float64(dy)

			if newX >= 0 && newX < env.width && newY >= 0 && newY < env.height {
				ag.percept = append(ag.percept, Coord{X: newX, Y: newY})
			}
		}
	}
}

func (ag *Sardine) Deliberate() {
	if ag.predator {
		ag.decision = Flee
	} else {
		ag.decision = Move
	}
}

func (ag *Sardine) Act(env *Environment) {
	switch ag.decision {
	case Move:

		if ag.energy < 100 {
			ag.energy++
		}
		ag.sprint = true

		// aléatoire pour éviter les cyles dans l'algo de Boid
		ag.speed.X += (float64(rand.Intn(3)) - 1) * 0.1
		ag.speed.Y += (float64(rand.Intn(3)) - 1) * 0.1

		ag.update(env)

		dy := ag.target.X - ag.coord.X
		dx := ag.target.Y - ag.coord.Y
		ag.orientation = math.Atan2(dy, dx)

		ag.coord = ag.target
		ag.WrapEdges()

	case Flee:
		if ag.energy > 0 {
			ag.energy--
			ag.sprint = true // les sardines qui fuient et qui ont de ont 1.5x plus d'actions
		} else {
			ag.sprint = false
		}

		if len(ag.percept) > 0 {
			bestMove := ag.coord
			var bestScore float64 = 0
			for _, possible := range ag.percept {
				var sumDist float64
				for _, pred := range ag.predatorsCoords {
					sumDist += EuclideanDistance(possible.X, possible.Y, pred.X, pred.Y)
				}
				if sumDist > bestScore {
					bestScore = sumDist
					bestMove = possible
				}
			}
			dx := bestMove.Y - ag.coord.Y
			dy := bestMove.X - ag.coord.X
			ag.orientation = math.Atan2(dy, dx)

			ag.lastCoord = ag.coord
			ag.coord = bestMove
			ag.WrapEdges()
		} else {
			log.Println("Aucune perception disponible.")
		}
	}
}

type Barracuda struct {
	id          AgentID
	decision    Action
	coord       Coord
	target      Coord
	percept     []Coord
	speed       int
	hunger      int
	energy      int
	vision      float64
	env         *Environment
	species     int
	orientation float64
	lastCoord   Coord
	prey        bool
	preyTarget  Coord
}

func NewBarracuda(id string, env *Environment, width, height float64) *Barracuda {
	return &Barracuda{
		id:          AgentID(id),
		decision:    Noop,
		coord:       Coord{X: float64(rand.Intn(int(width))), Y: float64(rand.Intn(int(height)))},
		target:      Coord{},
		percept:     []Coord{},
		speed:       2,
		hunger:      1,
		energy:      2,
		vision:      500,
		env:         env,
		species:     2,
		orientation: 0.0,
		lastCoord:   Coord{0, 0},
		prey:        false,
		preyTarget:  Coord{0, 0},
	}
}

func (ag *Barracuda) AgentID() AgentID     { return ag.id }
func (ag *Barracuda) Species() int         { return ag.species }
func (ag *Barracuda) Coord() Coord         { return ag.coord }
func (ag *Barracuda) Orientation() float64 { return ag.orientation }
func (ag *Barracuda) Stop()                { log.Print("Barracuda peché") /* Adjust if nedded*/ }
func (ag *Barracuda) Vision() float64      { return ag.vision }

func (ag *Barracuda) Start() {
	log.Printf("%s starting...\n", ag.id)
	go func() {
		for {
			ag.Percept(ag.env)
			ag.Deliberate()
			ag.Act(ag.env)
			time.Sleep(40 * time.Millisecond)
		}
	}()
}

func (ag *Barracuda) Percept(env *Environment) {
	ag.decision = Noop
	ag.prey = false
	ag.preyTarget = Coord{0, 0}
	ag.percept = nil

	for _, other := range env.Agents() {
		if other.AgentID() == ag.id {
			continue
		}
		if other.Species() == 1 { // sardine
			dist := EuclideanDistance(ag.coord.X, ag.coord.Y, other.Coord().X, other.Coord().Y)
			const chasingDistance = 40 // a revoir avec un constante mais il ne faut pas que voir => manger
			if dist <= chasingDistance {

				ag.prey = true
				if ag.preyTarget == (Coord{0, 0}) ||
					dist < EuclideanDistance(ag.coord.X, ag.coord.Y, ag.preyTarget.X, ag.preyTarget.Y) {
					ag.preyTarget = other.Coord()
				}
			}
		}
	}
	MoveRange := 1
	for dx := -MoveRange; dx <= MoveRange; dx++ {
		for dy := -MoveRange; dy <= MoveRange; dy++ {
			if dx == 0 && dy == 0 {
				continue
			}
			newX := ag.coord.X + float64(dx)
			newY := ag.coord.Y + float64(dy)

			if newX >= 0 && newX < env.width && newY >= 0 && newY < env.height {
				ag.percept = append(ag.percept, Coord{X: newX, Y: newY})
			}
		}
	}
}

func (ag *Barracuda) Deliberate() {
	log.Printf("predator ? : %v", ag.prey)
	if ag.prey {
		ag.decision = Predate
	} else if rand.Float64() < 0.1 {
		ag.decision = Noop
	} else {
		ag.decision = Move
	}
	log.Printf("decision : %v", ag.decision)
}

func (ag *Barracuda) Act(env *Environment) {
	switch ag.decision {
	case Noop:
		return

	case Move:
		if len(ag.percept) > 0 {
			// index := rand.Intn(len(ag.percept))
			// ag.target = ag.percept[index]
			// ag.updateOrientation(ag.target)
			// ag.lastCoord = ag.coord
			// ag.coord = ag.target
			index := rand.Intn(len(ag.percept))
			ag.target = ag.percept[index]
			steering := ag.calculateSteeringForce(ag.target)
			ag.updatePosition(steering)
		}

	case Predate:
		// ag.target = ag.preyTarget
		// ag.updateOrientation(ag.target)
		// ag.lastCoord = ag.coord
		// ag.coord = ag.target

		// ag.target = ag.preyTarget
		// ag.updateOrientation(ag.target)

		// ag.coord = ag.target

		steering := ag.calculateSteeringForce(ag.preyTarget)
		ag.updatePosition(steering)
		//l'erreur de panic devrait sûrement être gérée ici
		env.Do(Predate, ag, ag.target) // e.g., remove sardine if in kill radius
		ag.prey = false                // Arrête l'état de prédation
		ag.decision = Move
	}
}

func (ag *Barracuda) updateOrientation(t Coord) {
	dy := t.X - ag.coord.X
	dx := t.Y - ag.coord.Y
	ag.orientation = math.Atan2(dy, dx)
}

// distances between two sets of coordinates
func EuclideanDistance(x1, y1, x2, y2 float64) float64 {
	dx := x2 - x1
	dy := y2 - y1
	return math.Sqrt(dx*dx + dy*dy)
}

func (ag *Barracuda) calculateSteeringForce(target Coord) Coord {

	desired := Coord{
		X: target.X - ag.coord.X,
		Y: target.Y - ag.coord.Y,
	}

	distance := EuclideanDistance(ag.coord.X, ag.coord.Y, target.X, target.Y)
	magnitude := math.Min(float64(ag.speed), distance) // Limiter à la speed max
	if distance > 0 {
		desired.X = (desired.X / distance) * magnitude
		desired.Y = (desired.Y / distance) * magnitude
	} else {
		desired.X = 0
		desired.Y = 0
	}
	// Calcul of steering force
	currentVelocity := Coord{
		X: math.Cos(ag.orientation) * float64(ag.speed),
		Y: math.Sin(ag.orientation) * float64(ag.speed),
	}
	steering := Coord{
		X: desired.X - currentVelocity.X,
		Y: desired.Y - currentVelocity.Y,
	}

	maxSteeringForce := 4.0 // Constant to determine
	if mag := EuclideanDistance(0, 0, steering.X, steering.Y); mag > maxSteeringForce {
		steering.X = (steering.X / mag) * maxSteeringForce
		steering.Y = (steering.Y / mag) * maxSteeringForce
	}

	return steering
}

func (ag *Barracuda) updatePosition(steering Coord) {
	ag.coord.X += steering.X
	ag.coord.Y += steering.Y
	//force to stay within the environnment
	if ag.coord.X < 0 {
		ag.coord.X = 0
	}
	if ag.coord.Y < 0 {
		ag.coord.Y = 0
	}
	if ag.coord.X > ag.env.width {
		ag.coord.X = ag.env.width
	}
	if ag.coord.Y > ag.env.height {
		ag.coord.Y = ag.env.height
	}
	ag.updateOrientation(Coord{
		X: ag.coord.X + steering.X,
		Y: ag.coord.Y + steering.Y,
	})
}
