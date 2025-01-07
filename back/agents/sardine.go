package agents

import (
	"gitlab.utc.fr/jtchuend/projetsimulationia04/back"
	"image/color"
	"log"
	"math"
	"math/rand"
	"strconv"
	"time"
)

type Agent interface {
	Start()
	Percept(*back.Environment)
	Deliberate()
	Act(*back.Environment)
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
	Move    = 2
	Predate = 3
	Flee    = 4
	Catch   = 5
)

const (
	SECURITYD        = 200
	centerAttraction = 0.0009
)

// constantes de génétique.écarts de normalizations & min/max, peut-être à revoir pour converger plus vite?
const (
	energyMutationFactor    = 0.07 // ±7% mutation
	visionMutationFactor    = 0.07 // ±7% mutation
	baseSpeedMutationFactor = 0.07 // ±7% mutation

	minVision, maxVision       = 30.0, 50.0
	minEnergy, maxEnergy       = 40, 60
	minBaseSpeed, maxBaseSpeed = 55.0, 80.0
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
var IdCount int

type Sardine struct {
	id                   AgentID
	decision             Action
	coord                Coord
	target               Coord
	percept              []Coord
	energyMax            int
	energy               int
	boidvision           float64
	vision               float64
	env                  *back.Environment
	species              int
	orientation          float64
	lastCoord            Coord
	done                 chan struct{}
	Predator             bool // a regrouper en vérifiant nil sur predatorsCoords
	predatorsCoords      []Coord
	speed                Vector
	sprint               bool
	lastReproductionTime time.Time
	baseSpeed            float64
}

// SetSardines set de sardines
var SetSardines []Sardine

func NewSardine(id string, env *back.Environment, x float64, y float64, energy int, vision float64, baseSpeed float64) *Sardine {
	NewS := Sardine{
		id:                   AgentID(id),
		decision:             Move,
		coord:                Coord{X: x, Y: y},
		target:               Coord{},
		percept:              []Coord{},
		energyMax:            energy,
		energy:               energy,
		boidvision:           75,
		vision:               vision,
		env:                  env,
		species:              1,
		orientation:          0,
		lastCoord:            Coord{0, 0},
		done:                 make(chan struct{}),
		Predator:             false,
		predatorsCoords:      []Coord{},
		speed:                Vector{X: rand.Float64()*2 - 1, Y: rand.Float64()*2 - 1},
		sprint:               false,
		lastReproductionTime: time.Time{},
		baseSpeed:            baseSpeed,
	}
	IdCount++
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

func (ag *Sardine) Energy() int {
	return ag.energy
}

func (ag *Sardine) EnergyMax() int {
	return ag.energyMax
}

func (ag *Sardine) Vision() float64 {
	return ag.vision
}

func (ag *Sardine) Orientation() float64 {
	return ag.orientation
}

func (ag *Sardine) BaseSpeed() float64 {
	return ag.baseSpeed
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
				speed := ag.baseSpeed
				if ag.sprint {
					speed /= 1.3
				}
				time.Sleep(time.Duration(speed) * time.Millisecond)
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

func (ag *Sardine) Percept(env *back.Environment) {
	ag.percept = nil
	ag.Predator = false
	ag.predatorsCoords = nil

	for _, other := range env.Agents() {
		if other.Species() == 2 {
			dist := EuclideanDistance(ag.coord.X, ag.coord.Y, other.Coord().X, other.Coord().Y)
			if dist <= ag.vision {
				ag.Predator = true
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

			if newX >= 0 && newX < env.X() && newY >= 0 && newY < env.Y() {
				ag.percept = append(ag.percept, Coord{X: newX, Y: newY})
			}
		}
	}
}

func (ag *Sardine) Deliberate() {
	if ag.Predator {
		ag.decision = Flee
	} else {
		ag.decision = Move
	}
}

func (ag *Sardine) Act(env *back.Environment) {
	switch ag.decision {
	case Move:
		if ag.Energy() < ag.EnergyMax() {
			ag.energy++
		}
		ag.sprint = false

		ag.lastCoord = ag.coord
		ag.update(env)
		// aléatoire pour éviter les cyles dans l'algo de Boid
		ag.speed.X += (float64(rand.Intn(3)) - 1) * 0.1
		ag.speed.Y += (float64(rand.Intn(3)) - 1) * 0.1

		ag.coord = ag.target

		dy := ag.coord.Y - ag.lastCoord.Y
		dx := ag.coord.X - ag.lastCoord.X
		ag.orientation = math.Atan2(dy, dx)
		ag.orientation += (float64(rand.Intn(2)) - 2) * 0.01 // TENTATIVE
		ag.WrapEdges()

	case Flee:
		if ag.energy > 0 {
			ag.energy -= 5
			ag.sprint = true
		} else {
			ag.sprint = false
		}

		if len(ag.predatorsCoords) > 0 {
			fleeVector := Vector{0, 0} // Initialize a vector to sum up the fleeing directions

			for _, pred := range ag.predatorsCoords {
				dx := ag.coord.X - pred.X
				dy := ag.coord.Y - pred.Y
				distance := math.Sqrt(dx*dx + dy*dy)

				if distance > 0 {
					// Add normalized direction away from the predator to fleeVector
					fleeVector.X += dx / distance
					fleeVector.Y += dy / distance
				}
			}

			fleeMagnitude := math.Sqrt(fleeVector.X*fleeVector.X + fleeVector.Y*fleeVector.Y)
			if fleeMagnitude > 0 {
				fleeVector.X /= fleeMagnitude
				fleeVector.Y /= fleeMagnitude
			}

			// Update speed based on flee direction and limit it
			ag.speed.X += fleeVector.X
			ag.speed.Y += fleeVector.Y
			ag.limitSpeed(float64(3)) // Limit the sardine's speed to the maximum value

			// Update position
			ag.coord.X += ag.speed.X
			ag.coord.Y += ag.speed.Y

			// Update orientation based on flee direction
			ag.orientation = math.Atan2(ag.speed.Y, ag.speed.X)

			ag.WrapEdges()
		} else {
			log.Println("Aucune perception disponible.")
		}
	}
}

//APRES

// WrapEdges get distance between two agents
func (ag *Sardine) WrapEdges() {
	//wrap the entity's position around the screen edges ??? TODO redo ce truc de bords??
	if ag.Coord().X <= 0 || ag.Coord().Y <= 0 || ag.Coord().X >= 200 || ag.coord.Y >= 100 {
		if ag.coord.X < 0 {
			ag.coord.X = 0
		}
		if ag.coord.Y < 0 {
			ag.coord.Y = 0
		}
		X := ag.env.X()
		if ag.coord.X > X {
			ag.coord.X = X
		}
		Y := ag.env.Y()
		if ag.coord.Y > Y {
			ag.coord.Y = Y
		}
		ag.orientation += (rand.Float64() - 0.5) * math.Pi / 4
	}
}

func (ag *Sardine) Distance(otherag Sardine) float64 {
	dx := ag.Coord().X - otherag.Coord().X
	dy := ag.Coord().Y - otherag.Coord().Y
	res := dx*dx + dy*dy
	return res
}

func (ag *Sardine) limitSpeed(maxspeed float64) {
	mag := math.Sqrt(ag.speed.X*ag.speed.X + ag.speed.Y*ag.speed.Y)
	if mag > maxspeed {
		ag.speed.X = (ag.speed.X / mag) * maxspeed
		ag.speed.Y = (ag.speed.Y / mag) * maxspeed
	}
}

func (ag *Sardine) update(env *back.Environment) {

	averageVelocity := Vector{0, 0}
	averagePosition := Vector{0, 0}
	averageSeparation := Vector{0, 0}

	numN := 0

	for _, other := range SetSardines {
		if &other == ag {
			continue
		}

		newSardine := ag.Reproduce()
		if newSardine != nil {
			log.Printf("Reproduction: %s + %s -> %s", ag.id, other.id, newSardine.id)

			//adding the new sardines to the current env Data
			env.AddAgent(newSardine)
			SetSardines = append(SetSardines, *newSardine)
		}

		if (ag.Distance(other) < ag.BoidVision()) && other.vision != Flee {

			averageVelocity.X += other.speed.X
			averageVelocity.Y += other.speed.Y

			averagePosition.X += other.coord.X
			averagePosition.Y += other.coord.Y

			if ag.Distance(other) < SECURITYD {

				diffX := ag.coord.X - other.coord.X
				diffY := ag.coord.Y - other.coord.Y

				averageSeparation.X += diffX
				averageSeparation.Y += diffY
			}
			numN++
		}

	}
	if numN > 0 {
		averageVelocity.X /= float64(numN)
		averagePosition.X /= float64(numN)
		averageSeparation.X /= float64(numN)

		averageVelocity.Y /= float64(numN)
		averagePosition.Y /= float64(numN)
		averageSeparation.Y /= float64(numN)

		ag.speed.X += averageVelocity.X*0.035 + (averagePosition.X-ag.coord.X)*0.12 - averageSeparation.X*0.03
		ag.speed.Y += averageVelocity.Y*0.035 + (averagePosition.Y-ag.coord.Y)*0.12 - averageSeparation.Y*0.03

		//attraction toward center
		centerDiffX := (150) - ag.coord.X
		centerDiffY := (100) - ag.coord.Y

		ag.centralPullingBoid(centerDiffX, centerDiffY)

		ag.limitSpeed(float64(6))

		ax := ag.speed.X
		ay := ag.speed.Y

		//Considerant un mouvement rectiligne uniforme
		ag.target.X = ag.coord.X + ax
		ag.target.Y = ag.coord.Y + ay

		if ag.target.X == ag.coord.X && ag.target.Y == ag.coord.Y {
			ag.target.X = ag.coord.X + float64(rand.Intn(4))
			ag.target.Y = ag.coord.Y + float64(rand.Intn(4))
			ag.orientation = 0.0
		}

	} else {
		index := rand.Intn(len(ag.percept))
		selected := ag.percept[index]
		ag.target = selected
	}
}

func (ag *Sardine) centralPullingBoid(centerDiffX float64, centerDiffY float64) {
	distToCenter := math.Sqrt(centerDiffX*centerDiffX + centerDiffY*centerDiffY)
	if distToCenter > 0 {
		power := 1.2 // exponentielle de l'attirance, à doser autour de 1.2 1.3
		pull := math.Pow(distToCenter, power) * centerAttraction

		dirX := centerDiffX / distToCenter
		dirY := centerDiffY / distToCenter

		ag.speed.X += dirX * pull
		ag.speed.Y += dirY * pull
	}
}

// Reproduce gère la reproduction des sardines
// mettre à jour génération=0 quand il y'a reproduction afin d'afficher le petit (sardine)
func (ag *Sardine) Reproduce() *Sardine {

	now := time.Now()
	reproductionCooldown := 10 * time.Second // Cooldown de reproduction

	if len(SetSardines) >= 600 {
		return nil
	}

	if now.Sub(ag.lastReproductionTime) < reproductionCooldown {
		return nil
	}

	for _, agent := range ag.env.Agents() {
		if otherSardine, ok := agent.(*Sardine); ok && otherSardine != ag {
			// si les deux sardines sont assez proches et pas en cooldown de reproduction
			if EuclideanDistance(ag.coord.X, ag.coord.Y, otherSardine.coord.X, otherSardine.coord.Y) < 9 &&
				now.Sub(ag.lastReproductionTime) > reproductionCooldown &&
				now.Sub(otherSardine.lastReproductionTime) > reproductionCooldown {

				// Créer une nouvelle sardine
				IdCount++
				newSardineID := strconv.Itoa(IdCount)

				newSardineX := (ag.coord.X + otherSardine.coord.X) / 2
				newSardineY := (ag.coord.Y + otherSardine.coord.Y) / 2

				// héritages de capacités
				energy := (ag.energy + otherSardine.energy) / 2
				vision := (ag.vision + otherSardine.vision) / 2
				baseSpeed := (ag.baseSpeed + otherSardine.baseSpeed) / 2

				// calcul des mutations
				mutatedEnergy := int(applyMutation(float64(energy), energyMutationFactor, float64(minEnergy), float64(maxEnergy)))
				mutatedVision := applyMutation(vision, visionMutationFactor, minVision, maxVision)
				mutatedBaseSpeed := applyMutation(baseSpeed, baseSpeedMutationFactor, minBaseSpeed, maxBaseSpeed)

				newSardine := NewSardine(newSardineID, ag.env, newSardineX, newSardineY, mutatedEnergy, mutatedVision, mutatedBaseSpeed)

				newSardine.speed = Vector{
					X: (ag.speed.X + otherSardine.speed.X) / 2,
					Y: (ag.speed.Y + otherSardine.speed.Y) / 2,
				}
				newSardine.orientation = (ag.orientation + otherSardine.orientation) / 2

				newSardine.Start()

				ag.lastReproductionTime = now
				otherSardine.lastReproductionTime = now

				return newSardine
			}
		}
	}
	return nil
}

// fonctions utilitaires
func applyMutation(value float64, mutationFactor, minValue, maxValue float64) float64 {
	mutation := value * ((rand.Float64() * 2 * mutationFactor) - mutationFactor) // ±mutationFactor
	value += mutation

	// pour limiter les valeurs à certains extrêmes
	if value < minValue {
		value = minValue
	} else if value > maxValue {
		value = maxValue
	}

	return value
}
