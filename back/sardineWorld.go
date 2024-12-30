package back

import (
	"fmt"
	"log"
	"math"
	"math/rand"
)

const (
	MAX_SPEED = 4 //à revoir
	SECURITYD = 200
)

// fonctions utilitaires

// get distance between two agents
// rayon de perception des sardines
func (ag *Sardine) WrapEdges() {
	//wrap the entity's position around the screen edges
	if ag.Coord().X <= 0 || ag.Coord().Y <= 0 || ag.Coord().X >= screenWidth || ag.coord.Y >= screenHeight {
		ag.coord.X = uint64(rand.Intn(screenHeight))
		ag.coord.Y = uint64(rand.Intn(screenWidth))
		ag.orientation = rand.Float64()
	}

}

func (ag *Sardine) Distance(otherag Sardine) uint64 {
	dx := ag.Coord().X - otherag.Coord().X
	dy := ag.Coord().Y - otherag.Coord().Y
	//res := math.Sqrt(dx*dx + dy*dy) // j'enlève le carré parce qu'il ne prend pas les entiers
	res := dx*dx + dy*dy
	return res
}

func (ag *Sardine) limitSpeed(maxspeed float64) {
	mag := math.Sqrt(ag.vitesse.X*ag.vitesse.X + ag.vitesse.Y*ag.vitesse.Y)
	if mag > maxspeed {
		ag.vitesse.X = (ag.vitesse.X / mag) * maxspeed
		ag.vitesse.Y = (ag.vitesse.Y / mag) * maxspeed
	}
}

func (ag *Sardine) update(env *Environment) {
	if ag.decision == Move {
		average_velocity := Vector{0, 0}
		average_position := Vector{0, 0}
		average_separation := Vector{0, 0}

		numN := 0

		// Logique de reproduction
		for _, other := range SetSardines {
			if &other == ag {
				continue
			}

			// Si une sardine adulte de sexe opposé est à proximité et les conditions sont remplies
			if ag.Distance(other) < uint64(ag.vision) && ag.generation == 1 && other.generation == 1 {
				if (ag.sexe == "male" && other.sexe == "female") || (ag.sexe == "female" && other.sexe == "male") {
					newSardine := ag.Reproduce()
					if newSardine != nil {
						log.Printf("Reproduction: %s + %s -> %s", ag.id, other.id, newSardine.id)
						env.AddAgent(newSardine)
					}
				}
			}

		}

		// Mécanique de mouvement de sardine (aligner la vitesse, la séparation, etc.)
		for _, other := range SetSardines {
			if &other == ag {
				continue
			}

			if ag.Distance(other) < uint64(ag.vision) {
				average_velocity.X += other.vitesse.X
				average_velocity.Y += other.vitesse.Y

				average_position.X += float64(other.coord.X)
				average_position.Y += float64(other.coord.Y)

				if ag.Distance(other) < SECURITYD {
					diffX := ag.coord.X - other.coord.X
					diffY := ag.coord.Y - other.coord.Y

					average_separation.X += float64(diffX)
					average_separation.Y += float64(diffY)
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

			ag.vitesse.X += average_velocity.X*0.04 + (average_position.X-float64(ag.coord.X))*0.03 - average_separation.X*0.02
			ag.vitesse.Y += average_velocity.Y*0.04 + (average_position.Y-float64(ag.coord.Y))*0.03 - average_separation.Y*0.02

			ag.limitSpeed(float64(8))
			ax := uint64(ag.vitesse.X) % MAX_SPEED
			ay := uint64(ag.vitesse.Y) % MAX_SPEED

			ag.target.X = ag.coord.X + ax
			ag.target.Y = ag.coord.Y + ay

			if ag.target.X == ag.coord.X && ag.target.Y == ag.coord.Y {
				ag.target.X = ag.coord.X + uint64(rand.Intn(4))
				ag.target.Y = ag.coord.Y + uint64(rand.Intn(4))
				ag.orientation = 0.0
			}

			dy := float64(int64(ag.target.X) - int64(ag.coord.X))
			dx := float64(int64(ag.target.Y) - int64(ag.coord.Y))

			ag.orientation = math.Atan2(dy, dx)

			env.Do(Move, ag.coord, ag.target, ag.species)
			ag.coord = ag.target
			ag.WrapEdges()
		} else {
			// Logique de mouvement sans collision
			index := rand.Intn(len(ag.percept))
			selected := ag.percept[index]
			ag.target = selected

			dy := float64(int64(ag.target.X) - int64(ag.coord.X))
			dx := float64(int64(ag.target.Y) - int64(ag.coord.Y))

			ag.orientation = math.Atan2(dy, dx)

			env.Do(Move, ag.coord, ag.target, ag.species)
			ag.coord = ag.target
		}
	} else if ag.decision == Flee {
		// Fuir les prédateurs (même logique)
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

			// Direction pour fuir
			dx := float64(int64(ag.target.Y) - int64(ag.coord.Y))
			dy := float64(int64(ag.target.X) - int64(ag.coord.X))
			ag.orientation = math.Atan2(dy, dx)

			ag.lastCoord = ag.coord
			ag.coord = ag.target
			env.Do(Flee, ag.coord, ag.target, ag.species)
			ag.WrapEdges()
		}
	}

}

func (ag *Sardine) Direction() {

}

func (ag *Sardine) Cohesion() {
	// identifier la sardine la plus proche, et aller vers elle

}

// SetSexe assigne un sexe aléatoire
func (ag *Sardine) SetSexe() {
	if rand.Float64() < 0.5 {
		ag.sexe = "male"
	} else {
		ag.sexe = "female"
	}
}

// Reproduce gère la reproduction des sardines
// mettre à jour génération=0 quand il y'a reproduction afin d'afficher le petit (sardine)
func (ag *Sardine) Reproduce() *Sardine {
	if ag.generation == 1 { // S'assurer que l'agent est adulte
		// Recherche d'un mâle à proximité
		var male *Sardine
		for _, agent := range ag.env.ags {
			if sardine, ok := agent.(*Sardine); ok && sardine.sexe == "male" {
				// Vérifier si le mâle est assez proche pour la reproduction
				if EuclidianDistance(ag.coord.X, ag.coord.Y, sardine.coord.X, sardine.coord.Y) < 10 { // 10 est la distance minimale
					male = sardine
					break
				}
			}
		}

		// Si un mâle est trouvé, créer un bébé
		if male != nil {
			newSardine := &Sardine{
				id:          AgentID(fmt.Sprintf("Sardine #%d", rand.Intn(10000))),
				coord:       ag.coord,     // Position proche de la mère ou du père
				vitesse:     Vector{0, 0}, // Vitesse initiale faible
				orientation: rand.Float64(),
				generation:  0, // Le petit commence comme juvénile
			}

			return newSardine
		}
	}

	return nil
}
