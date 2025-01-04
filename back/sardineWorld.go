package back

import (
	"fmt"
	"log"
	"math"
	"math/rand"
	"time"
)

const (
	SECURITYD = 200
)

// fonctions utilitaires

// get distance between two agents
// rayon de perception des sardines
func (ag *Sardine) WrapEdges() {
	//wrap the entity's position around the screen edges
	if ag.Coord().X <= 0 || ag.Coord().Y <= 0 || ag.Coord().X >= screenWidth || ag.coord.Y >= screenHeight {
		if ag.coord.X < 0 {
			ag.coord.X = 0
		}
		if ag.coord.Y < 0 {
			ag.coord.Y = 0
		}
		if ag.coord.X > ag.env.x {
			ag.coord.X = ag.env.x
		}
		if ag.coord.Y > ag.env.y {
			ag.coord.Y = ag.env.y
		}
		ag.orientation = rand.Float64()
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

	average_velocity := Vector{0, 0}
	average_position := Vector{0, 0}
	average_separation := Vector{0, 0}

	numN := 0

	for _, other := range SetSardines {
		if &other == ag {
			continue
		}
		// Tentative de reproduction
		rows, cols := 200., 200.
		newSardine := ag.Reproduce(rows, cols)
		if newSardine != nil {
			log.Printf("Reproduction: %s + %s -> %s", ag.id, other.id, newSardine.id)
			env.AddAgent(newSardine)
			SetSardines = append(SetSardines, *newSardine) // Ajouter la nouvelle sardine à l'ensemble
		}

		if (ag.Distance(other) < ag.BoidVision()) && other.vision != Flee {

			average_velocity.X += other.speed.X
			average_velocity.Y += other.speed.Y

			average_position.X += other.coord.X
			average_position.Y += other.coord.Y

			if ag.Distance(other) < SECURITYD {

				diffX := ag.coord.X - other.coord.X
				diffY := ag.coord.Y - other.coord.Y

				average_separation.X += diffX
				average_separation.Y += diffY
			}
			numN++
		}

	}
	if numN > 0 {
		average_velocity.X /= float64(numN)
		average_position.X /= float64(numN)
		average_separation.X /= float64(numN)

		average_velocity.Y /= float64(numN)
		average_position.Y /= float64(numN)
		average_separation.Y /= float64(numN)

		ag.speed.X += average_velocity.X*0.02 + (average_position.X-ag.coord.X)*0.06 - average_separation.X*0.01
		ag.speed.Y += average_velocity.Y*0.02 + (average_position.Y-ag.coord.Y)*0.06 - average_separation.Y*0.01

		ag.limitSpeed(float64(8))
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

func (ag *Sardine) Direction() {
	// TODO Joyce faut-il refactor la cohesion dedans ou supprimer?
}

func (ag *Sardine) Cohesion() {
	// TODO Joyce faut-il refactor la cohesion dedans ou supprimer?
	// identifier la sardine la plus proche, et aller vers elle
}

// Reproduce gère la reproduction des sardines
// mettre à jour génération=0 quand il y'a reproduction afin d'afficher le petit (sardine)
func (ag *Sardine) Reproduce(r, c float64) *Sardine {
	now := time.Now()
	reproductionCooldown := 15 * time.Second // Cooldown de reproduction

	for _, agent := range ag.env.ags {
		if otherSardine, ok := agent.(*Sardine); ok && otherSardine != ag {
			if EuclideanDistance(ag.coord.X, ag.coord.Y, otherSardine.coord.X, otherSardine.coord.Y) < 10 &&
				now.Sub(ag.lastReproductionTime) > reproductionCooldown &&
				now.Sub(otherSardine.lastReproductionTime) > reproductionCooldown {

				// Créer une nouvelle sardine
				newSardineID := fmt.Sprintf("Sardine #%d", rand.Intn(1000))
				newSardine := NewSardine(newSardineID, ag.env, r, c)

				// Positionner le bébé au centre des parents
				newSardine.coord.X = (ag.coord.X + otherSardine.coord.X) / 2
				newSardine.coord.Y = (ag.coord.Y + otherSardine.coord.Y) / 2

				// Héritage des capacités du parent
				newSardine.vision = ag.vision     // Hériter de la vision du parent
				newSardine.energy = ag.energy / 2 // Energie initiale pour le bébé (ou un autre ratio)
				newSardine.speed = Vector{
					X: ag.speed.X * 0.8, // Vitesse réduite pour le bébé
					Y: ag.speed.Y * 0.8,
				}
				newSardine.orientation = rand.Float64() * 2 * math.Pi // Orientation aléatoire

				// Ajouter la nouvelle sardine à l'environnement
				ag.env.AddAgent(newSardine)

				// Démarrer la boucle de vie du bébé
				newSardine.Start()

				// Mettre à jour les temps de reproduction
				ag.lastReproductionTime = now
				otherSardine.lastReproductionTime = now

				// Retourner la nouvelle sardine
				return newSardine
			}
		}
	}
	return nil
}
