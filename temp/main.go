package main

import (
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"gitlab.utc.fr/jtchuend/projetsimulationia04/back"
	"gitlab.utc.fr/jtchuend/projetsimulationia04/front"
)

func main() {
	x, y := 300., 200.
	maxDuration := 1600 * time.Second
	simu := back.NewSimulation([]int{25, 1, 1}, x, y, maxDuration)
	simu.Start()

	g := front.NewGame(simu, x, y)
	ebiten.SetWindowSize(1200, 800)
	ebiten.SetWindowTitle("Gocéan")
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
