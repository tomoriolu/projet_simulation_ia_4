package main

import (
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"gitlab.utc.fr/jtchuend/projetsimulationia04/back"
	"gitlab.utc.fr/jtchuend/projetsimulationia04/front"
)

func main() {

	// parametres
	agentCount := 10
	rows := 50
	cols := 50
	maxDuration := 10 * time.Second

	simu := back.NewSimulation(agentCount, rows, cols, maxDuration)
	simu.Start()

	// classe game pour Ebiten
	g := &front.Game{
		Simu: simu,
		Rows: rows,
		Cols: cols,
	}

	// Chargement de l'image de fond
	var err error
	g.BackgroundImage, _, err = ebitenutil.NewImageFromFile("front/images/background/background_test.PNG")
	if err != nil {
		log.Fatal(err)
	}

	// Configuration de la fenêtre
	ebiten.SetWindowSize(1200, 800)
	ebiten.SetWindowTitle("Gocéan (interface Ebitengine)")

	// Lancement du jeu (et donc de la simulation via Update())
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
