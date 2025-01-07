package back

import (
	"fmt"
	agents2 "gitlab.utc.fr/jtchuend/projetsimulationia04/back/agents"
	"log"
	"math/rand"
	"time"
)

type Simu struct {
	env         Environment
	agents      []agents2.Agent
	maxDuration time.Duration
	startTime   time.Time
	done        bool
}

func NewSimulation(agentCount []int, x float64, y float64, maxDuration time.Duration) (simu *Simu) {
	simu = &Simu{}
	simu.maxDuration = maxDuration
	simu.agents = make([]agents2.Agent, 0, agentCount[0]+agentCount[1]+agentCount[2])
	simu.env = *NewEnvironment([]agents2.Agent{}, x, y)

	sardineFirstGeneration(agentCount, x, y, simu)

	for i := 0; i < agentCount[1]; i++ {
		id := fmt.Sprintf("Barracuda #%d", i)
		ag := agents2.NewBarracuda(id, &simu.env, x, y)
		simu.env.AddAgent(ag)
		simu.agents = append(simu.agents, ag)
	}

	for i := 0; i < agentCount[2]; i++ {
		id := fmt.Sprintf("Pecheur #%d", i)
		capacity := 9
		pat := 9
		ag := agents2.NewPecheur(id, &simu.env, x, y, capacity, pat)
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
	simu.startTime = time.Now()

	time.Sleep(simu.maxDuration)

	log.Printf("Fin de la simulation.")
}

func (simu *Simu) Step() bool {
	if simu.done {
		return false
	}

	//A voir l'intérer réel de log
	if time.Since(simu.startTime) > simu.maxDuration {
		simu.done = true
		log.Printf("Ending simulation")
		return false
	}
	return true
}

func (simu *Simu) Log() {
	// not implemented
}

func (simu *Simu) Env() *Environment {
	return &simu.env
}

func sardineFirstGeneration(agentCount []int, x float64, y float64, simu *Simu) {

	meanEnergy, stddevEnergy := 40, 10

	meanVision, stddevVision := 40.0, 2.0

	meanBaseSpeed, stddevBaseSpeed := 65.0, 2.0

	for i := 0; i < agentCount[0]; i++ {
		energy := int(randomGaussian(float64(meanEnergy), float64(stddevEnergy)))
		vision := randomGaussian(meanVision, stddevVision)
		baseSpeed := randomGaussian(meanBaseSpeed, stddevBaseSpeed)

		id := fmt.Sprintf("Sardine #%d", i)
		ag := agents2.NewSardine(id, &simu.env, float64(rand.Intn(int(x))), float64(rand.Intn(int(y))), energy, vision, baseSpeed)
		simu.env.AddAgent(ag)
		simu.agents = append(simu.agents, ag)
	}
}

func randomGaussian(mean, stddev float64) float64 {
	return rand.NormFloat64()*stddev + mean
}
