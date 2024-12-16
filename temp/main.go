package main

import (
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"gitlab.utc.fr/jtchuend/projetsimulationia04/back"
)

// "log"

// "github.com/hajimehoshi/ebiten/v2"
// "github.com/hajimehoshi/ebiten/v2/ebitenutil"

type Game struct{}

func (g *Game) Update() error {
	return nil
}

// func (g *Game) Draw(screen *ebiten.Image) {
// 	ebitenutil.DebugPrint(screen, "Hello, World!")
// }

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 320, 240
}

func main() {
	// ebiten.SetWindowSize(640, 480)
	// ebiten.SetWindowTitle("Hello, World!")
	// if err := ebiten.RunGame(&Game{}); err != nil {
	// 	log.Fatal(err)
	// }
	println("Hello world")

	s := back.NewSimulation(10, 5, 5, 10*time.Second)
	s.Run()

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
