package back

import (
	"math"
	"math/rand"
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
		ag.coord.X = float64(rand.Intn(screenHeight))
		ag.coord.Y = float64(rand.Intn(screenWidth))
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
	mag := math.Sqrt(ag.vitesse.X*ag.vitesse.X + ag.vitesse.Y*ag.vitesse.Y)
	if mag > maxspeed {
		ag.vitesse.X = (ag.vitesse.X / mag) * maxspeed
		ag.vitesse.Y = (ag.vitesse.Y / mag) * maxspeed
	}
}

func (ag *Sardine) update() {

	average_velocity := Vector{0, 0}
	average_position := Vector{0, 0}
	average_separation := Vector{0, 0}

	numN := 0

	for _, other := range SetSardines {
		if &other == ag {
			continue
		}

		if ag.Distance(other) < float64(ag.vision) {

			average_velocity.X += other.vitesse.X
			average_velocity.Y += other.vitesse.Y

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

		ag.vitesse.X += average_velocity.X*0.01 + (average_position.X-ag.coord.X)*0.05 - average_separation.X*0.01
		ag.vitesse.Y += average_velocity.Y*0.01 + (average_position.Y-ag.coord.Y)*0.05 - average_separation.Y*0.01

		ag.limitSpeed(float64(8))
		ax := ag.vitesse.X
		ay := ag.vitesse.Y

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
