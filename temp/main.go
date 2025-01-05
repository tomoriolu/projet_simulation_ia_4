package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"gitlab.utc.fr/jtchuend/projetsimulationia04/back"
	"gitlab.utc.fr/jtchuend/projetsimulationia04/front"
	"log"
)

func main() {
	x, y := 300., 200.
	//maxDuration := 1600 * time.Second
	simu := back.NewSimulation([]int{30, 4, 2}, x, y, 110)
	simu.Start()

	g := front.NewGame(simu, x, y)
	ebiten.SetWindowSize(1200, 800)
	ebiten.SetWindowTitle("Gocéan")
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
