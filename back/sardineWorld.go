package back

import (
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

			//Considerant un mouvement rectiligne uniforme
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
			//print("ori:")
			//println(ag.orientation)

			env.Do(Move, ag.coord, ag.target, ag.species)
			ag.coord = ag.target
			ag.WrapEdges()
		} else {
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
			ag.WrapEdges()

		}

	}
}

func (ag *Sardine) Direction() {

}

func (ag *Sardine) Cohesion() {
	// identifier la sardine la plus proche, et aller vers elle

}
