package agents

import (
	"fmt"
	"gitlab.utc.fr/jtchuend/projetsimulationia04/back"
	"log"
	"math"
	"math/rand"
	"time"
)

type Barracuda struct {
	id               AgentID
	decision         Action
	coord            Coord
	Target           *Sardine
	speed            int
	vision           float64
	env              *back.Environment
	species          int
	orientation      float64
	lastCoord        Coord
	Prey             bool
	PredationCount   int
	moveCount        int
	currentDirection Coord
}

func NewBarracuda(id string, env *back.Environment, x, y float64) *Barracuda {
	IdCount++
	return &Barracuda{
		id:             AgentID(id),
		decision:       Noop,
		coord:          Coord{X: float64(rand.Intn(int(x))), Y: float64(rand.Intn(int(y)))},
		Target:         nil,
		speed:          2,
		vision:         50,
		env:            env,
		species:        2,
		orientation:    0.0,
		lastCoord:      Coord{0, 0},
		Prey:           false,
		PredationCount: 0,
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

func (ag *Barracuda) Percept(env *back.Environment) {

	if ag.moveCount <= 0 {
		for _, other := range env.Agents() {
			if other.AgentID() == ag.id {
				continue
			}
			if other.Species() == 1 { // sardine
				dist := EuclideanDistance(ag.coord.X, ag.coord.Y, other.Coord().X, other.Coord().Y)
				if dist <= ag.vision {
					ag.Prey = true
					if ag.PredationCount <= 0 {
						ag.PredationCount = 200
					}
					if ag.Target == nil {
						ag.Target = other.(*Sardine)
					} else if ag.Target.Coord() == (Coord{0, 0}) ||
						dist < EuclideanDistance(ag.coord.X, ag.coord.Y, ag.Target.coord.X, ag.Target.coord.Y) {
						sardine, _ := other.(*Sardine)
						ag.Target = sardine
					}
				}
			}
		}
	}

}

func (ag *Barracuda) Deliberate() {
	fmt.Printf("%v", ag.PredationCount)

	log.Printf("Prédator count: %v", ag.PredationCount)
	log.Printf("Move count: %v", ag.moveCount)

	if ag.Prey && verifPrey(ag) {
		ag.decision = Predate
		ag.PredationCount = ag.PredationCount - 1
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
}

func verifPrey(ag *Barracuda) bool {
	boolean := false
	agentList := ag.env.Agents()
	for _, agent := range agentList {
		if ag.Target.AgentID() == agent.AgentID() {
			boolean = true
		}
	}
	return boolean
}

const maxTurnRate = 0.2

func (ag *Barracuda) Act(env *back.Environment) {
	switch ag.decision {
	case Noop:
		return

	case Move:
		ag.updateOrientation()
		ag.coord.X += ag.currentDirection.X
		ag.coord.Y += ag.currentDirection.Y
		ag.stayInBorders()

	case Predate:
		dx := ag.Target.coord.X - ag.coord.X
		dy := ag.Target.coord.Y - ag.coord.Y
		angleToTarget := math.Atan2(dy, dx)

		ag.orientation = clampAngleChange(ag.orientation, angleToTarget, maxTurnRate)

		ag.lastCoord = ag.coord
		speedX := math.Cos(ag.orientation) * float64(ag.speed)
		speedY := math.Sin(ag.orientation) * float64(ag.speed)
		ag.coord.X += speedX
		ag.coord.Y += speedY

		ag.stayInBorders()

		env.BarracudaKill(*ag, *ag.Target)

		ag.decision = Move
	}
}
func clampAngleChange(current, target float64, maxDelta float64) float64 {
	diff := target - current
	for diff > math.Pi {
		diff -= 2 * math.Pi
	}
	for diff < -math.Pi {
		diff += 2 * math.Pi
	}
	// on limite les changement d'angle pour résoudre les barracudas épiléptiques...
	if diff > maxDelta {
		diff = maxDelta
	} else if diff < -maxDelta {
		diff = -maxDelta
	}
	return current + diff
}
func (ag *Barracuda) updateOrientation() {
	dy := ag.coord.Y - ag.lastCoord.Y
	dx := ag.coord.X - ag.lastCoord.X
	ag.orientation = math.Atan2(dy, dx)
}

func (ag *Barracuda) calculateSteeringForce(target Coord) Coord {

	desired := Coord{
		X: target.X - ag.coord.X,
		Y: target.Y - ag.coord.Y,
	}

	distance := EuclideanDistance(ag.coord.X, ag.coord.Y, target.X, target.Y)

	magnitude := math.Min(float64(ag.speed), distance) // Limiter max speed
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
	if ag.coord.X > ag.env.X() {
		ag.coord.X = ag.env.X()
		ag.moveCount = 0
	}
	if ag.coord.Y > ag.env.Y() {
		ag.coord.Y = ag.env.Y()
		ag.moveCount = 0
	}
}

// EuclideanDistance distances between two sets of coordinates
func EuclideanDistance(x1, y1, x2, y2 float64) float64 {
	dx := x2 - x1
	dy := y2 - y1
	return math.Sqrt(dx*dx + dy*dy)
}
