package back

import (
	"log"
	"math"
	"math/rand"
	"strconv"
	"time"
)

const (
	SECURITYD        = 200
	centerAttraction = 0.0009
)

// écarts de normalizations & min/max, peut-être à revoir pour converger plus vite?
const (
	energyMutationFactor    = 0.07 // ±7% mutation
	visionMutationFactor    = 0.07 // ±7% mutation
	baseSpeedMutationFactor = 0.07 // ±7% mutation

	minVision, maxVision       = 30.0, 50.0
	minEnergy, maxEnergy       = 40, 60
	minBaseSpeed, maxBaseSpeed = 55.0, 80.0
)

// WrapEdges get distance between two agents
func (ag *Sardine) WrapEdges() {
	//wrap the entity's position around the screen edges ??? TODO redo ce truc de bords??
	if ag.Coord().X <= 0 || ag.Coord().Y <= 0 || ag.Coord().X >= screenWidth || ag.coord.Y >= screenHeight {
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

func (ag *Sardine) update(env *Environment) {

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
