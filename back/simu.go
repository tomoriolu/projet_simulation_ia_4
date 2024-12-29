package back

import (
	"fmt"
	"log"
	"time"
)

type Simu struct {
	env         Environment
	agents      []Agent
	objets      []Objet
	maxDuration time.Duration
	startTime   time.Time
	done        bool
}

func NewSimulation(agentCount []int, r int, c int, maxDuration time.Duration) (simu *Simu) {
	simu = &Simu{}
	simu.agents = make([]Agent, 0, agentCount[0]+agentCount[1])
	simu.env = *NewEnvironment([]Agent{}, []Objet{}, r, c)

	for i := 0; i < agentCount[0]; i++ {
		id := fmt.Sprintf("Sardine #%d", i)
		ag := NewSardine(id, &simu.env, r, c)
		simu.env.AddAgent(ag)
		simu.agents = append(simu.agents, ag)
	}

	for i := 0; i < agentCount[1]; i++ {
		id := fmt.Sprintf("Barraccuda #%d", i)
		ag := NewBarraccuda(id, &simu.env, r, c)
		simu.env.AddAgent(ag)
		simu.agents = append(simu.agents, ag)
	}

	for i := 0; i < agentCount[2]; i++ {
		id := fmt.Sprintf("Pecheur #%d", i)
		cap := 9
		pat := 9
		ag := NewPecheur(id, &simu.env, r, c, cap, pat)
		simu.env.AddAgent(ag)
		simu.agents = append(simu.agents, ag)
	}

	return
}

func (simu *Simu) Start() {
	log.Printf("Démarrage de la simulation avec %d agents", len(simu.agents))

	// Démarrage des agents
	for i := range simu.agents {
		simu.agents[i].Start()
	}
	for i := range simu.objets {
		simu.objets[i].Start()
	}

	simu.startTime = time.Now()

	time.Sleep(simu.maxDuration)

	log.Printf("Fin de la simulation.")
}

func (simu *Simu) Step() bool {
	if simu.done {
		return false
	}

	// for _, agt := range simu.agents {
	// 	agt.Percept(&simu.env)
	// 	agt.Deliberate()
	// 	agt.Act(&simu.env)
	// }

	//A voir l'intérer réel de log
	if time.Since(simu.startTime) > simu.maxDuration {
		simu.done = true
		log.Printf("Ending simulation")
		return false
	}

	return true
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

func (simu *Simu) Env() *Environment {
	return &simu.env
}
