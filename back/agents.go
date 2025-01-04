package back

import (
	"fmt"
	"image/color"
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

type DebugPoints struct {
	Coord Coord
	Color color.RGBA
}

var DebugPointsList []DebugPoints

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
}

// SetSardines set de sardines
var SetSardines []Sardine

func NewSardine(id string, env *Environment, x float64, y float64) *Sardine {
	NewS := Sardine{
		id:                   AgentID(id),
		decision:             Move,
		coord:                Coord{X: float64(rand.Intn(int(x))), Y: float64(rand.Intn(int(y)))},
		target:               Coord{},
		percept:              []Coord{},
		hunger:               1,
		energy:               50,
		boidvision:           70,
		vision:               40,
		env:                  env,
		species:              1,
		orientation:          0,
		lastCoord:            Coord{0, 0},
		done:                 make(chan struct{}),
		predator:             false,
		predatorsCoords:      []Coord{},
		speed:                Vector{X: rand.Float64()*2 - 1, Y: rand.Float64()*2 - 1},
		sprint:               false,
		lastReproductionTime: time.Time{},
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

				baseCooldown := 65.0
				if ag.sprint {
					baseCooldown /= 1.3
				}
				time.Sleep(time.Duration(baseCooldown) * time.Millisecond)
			}
		}
	}()
}

func (ag *Sardine) Stop() {
	println("sard mangé ou péché")
	select {
	case <-ag.done: // canal already closed
	default: // close the channel, this sardine has been eaten
		close(ag.done)
	}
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
		if dist <= ag.vision {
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

			if newX >= 0 && newX < env.x && newY >= 0 && newY < env.y {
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

		ag.lastCoord = ag.coord
		ag.update(env)

		ag.coord = ag.target

		dy := ag.coord.Y - ag.lastCoord.Y
		dx := ag.coord.X - ag.lastCoord.X
		ag.orientation = math.Atan2(dy, dx)
		ag.orientation += (float64(rand.Intn(2)) - 2) * 0.01 // TENTATIVE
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
			dx := bestMove.X - ag.coord.X
			dy := bestMove.Y - ag.coord.Y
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
	id               AgentID
	decision         Action
	coord            Coord
	target           *Sardine
	percept          []Coord
	speed            int
	hunger           int
	energy           int
	vision           float64
	env              *Environment
	species          int
	orientation      float64
	lastCoord        Coord
	prey             bool
	predationCount   int
	moveCount        int
	currentDirection Coord
}

func NewBarracuda(id string, env *Environment, x, y float64) *Barracuda {
	return &Barracuda{
		id:             AgentID(id),
		decision:       Noop,
		coord:          Coord{X: float64(rand.Intn(int(x))), Y: float64(rand.Intn(int(y)))},
		target:         nil,
		percept:        []Coord{},
		speed:          2,
		hunger:         1,
		energy:         2,
		vision:         500,
		env:            env,
		species:        2,
		orientation:    0.0,
		lastCoord:      Coord{0, 0},
		prey:           false,
		predationCount: 0,
		moveCount:      0,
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

	if ag.moveCount <= 0 {
		for _, other := range env.Agents() {
			if other.AgentID() == ag.id {
				continue
			}
			if other.Species() == 1 { // sardine
				dist := EuclideanDistance(ag.coord.X, ag.coord.Y, other.Coord().X, other.Coord().Y)
				const chasingDistance = 40 // a revoir avec un constante mais il ne faut pas que voir => manger
				if dist <= chasingDistance {
					ag.prey = true
					if ag.predationCount <= 0 {
						ag.predationCount = 200
					}
					if ag.target == nil {
						ag.target = other.(*Sardine)
					} else if ag.target.Coord() == (Coord{0, 0}) ||
						dist < EuclideanDistance(ag.coord.X, ag.coord.Y, ag.target.coord.X, ag.target.coord.Y) {
						sardine, _ := other.(*Sardine)
						ag.target = sardine
					}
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

			if newX >= 0 && newX < env.x && newY >= 0 && newY < env.y {
				ag.percept = append(ag.percept, Coord{X: newX, Y: newY})
			}
		}
	}
}

func (ag *Barracuda) Deliberate() {
	ag.env.RLock()
	defer ag.env.RUnlock()
	log.Printf("predator ? : %v", ag.prey)
	if ag.prey {
		ag.decision = Predate
		ag.predationCount = ag.predationCount - 1
	} else if rand.Float64() < 0.1 {
		ag.decision = Noop
	} else {
		if ag.moveCount <= 0 {
			// Générer une nouvelle direction fixe
			ag.currentDirection = Coord{
				X: rand.Float64()*2 - 1, // Valeur entre -1 et 1
				Y: rand.Float64()*2 - 1,
			}

			// Normaliser la direction pour éviter les déplacements irréguliers
			distance := EuclideanDistance(0, 0, ag.currentDirection.X, ag.currentDirection.Y)
			if distance > 0 {
				ag.currentDirection.X /= distance
				ag.currentDirection.Y /= distance
			}

			ag.moveCount = 100
		}

		// Décrémenter le compteur à chaque itération
		ag.decision = Move
		ag.moveCount -= 1
	}
	log.Printf("decision : %v", ag.decision)
}

func (ag *Barracuda) Act(env *Environment) {
	ag.env.RLock()
	defer ag.env.RUnlock()
	switch ag.decision {
	case Noop:
		return

	case Move:

		ag.lastCoord = Coord{X: ag.coord.X, Y: ag.coord.Y}
		ag.coord.X += ag.currentDirection.X
		ag.coord.Y += ag.currentDirection.Y

		// Forcer à rester dans l'environnement
		ag.stayInBorders()

		// Mettre à jour l'orientation selon la direction courante
		ag.updateOrientation()

	case Predate:
		ag.lastCoord = Coord{X: ag.coord.X, Y: ag.coord.Y}

		steering := ag.calculateSteeringForce(ag.target.coord)
		ag.updatePosition(steering)
		ag.updateOrientation()

		//l'erreur de panic devrait sûrement être gérée ici
		env.kill(*ag, *ag.target) // e.g., remove sardine if in kill radius
		ag.prey = false           // Arrête l'état de prédation
		ag.decision = Move
	}
}

func (ag *Barracuda) updateOrientation() {
	dy := ag.coord.Y - ag.lastCoord.Y
	dx := ag.coord.X - ag.lastCoord.X
	ag.orientation = math.Atan2(dy, dx)
}

// EuclideanDistance distances between two sets of coordinates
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
	fmt.Printf("distance restante: %f \n ", distance) // TODO augustin pour comprendre le bug des barracudas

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
	ag.stayInBorders()
}

func (ag *Barracuda) stayInBorders() {
	if ag.coord.X < 0 {
		ag.coord.X = 0
		ag.moveCount = 0
	}
	if ag.coord.Y < 0 {
		ag.coord.Y = 0
		ag.moveCount = 0
	}
	if ag.coord.X > ag.env.x {
		ag.coord.X = ag.env.x
		ag.moveCount = 0
	}
	if ag.coord.Y > ag.env.y {
		ag.coord.Y = ag.env.y
		ag.moveCount = 0
	}
}
