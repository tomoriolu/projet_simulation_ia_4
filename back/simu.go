package back

import (
	"fmt"
	"log"
	"time"
)

type Simu struct {
	env         Environment
	agents      []Agent
	maxDuration time.Duration
}

func NewSimulation(agentCount int, r int, c int, maxDuration time.Duration) *Simu {
	ags := make([]Agent, 0, agentCount)

	for i := 0; i < agentCount; i++ {
		id := fmt.Sprintf("Agent #%d", i)
		ag := NewSardine(id, r, c)
		ags = append(ags, ag)
	}

	env := *NewEnvironment(ags, r, c)

	return &Simu{env, ags, maxDuration}
}

func (simu *Simu) Run() {
	log.Printf("Démarrage de la simulation avec %d agents", len(simu.agents))

	// Démarrage des agents
	for _, agt := range simu.agents {
		agt.Start()
	}

	// On sauvegarde la date du début de la simulation
	start := time.Now()

	// Boucle de simulation
Loop:
	for {
		for _, agt := range simu.agents {
			agt.Percept(&simu.env)
			agt.Deliberate()
			agt.Act(&simu.env)

			if time.Since(start) > simu.maxDuration {
				fmt.Println()
				break Loop
			}
		}

		simu.Log() // On sauvegarde l'état courant de la simulation
		time.Sleep(time.Second / 60)
		simu.Print()                 // On "affiche le résultat actuel"
		time.Sleep(time.Second / 60) // 60 fps !
	}

	log.Printf("Fin de la simulation")
}

func (simu *Simu) Print() {
	for i := 0; i < simu.env.rows; i++ {
		for j := 0; j < simu.env.cols; j++ {
			// Afficher un agent ou un espace vide
			if simu.env.state[i][j] > 0 {
				fmt.Print("A ") // "A" pour Agent
			} else {
				fmt.Print(". ") // "." pour espace vide
			}
		}
		fmt.Println() // Nouvelle ligne après chaque rangée
	}
	fmt.Println() // Ligne vide entre deux affichages successifs
}

func (simu *Simu) Log() {
	// not implemented
}
