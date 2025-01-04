package main

import (
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"gitlab.utc.fr/jtchuend/projetsimulationia04/back"
	"gitlab.utc.fr/jtchuend/projetsimulationia04/front"
)

func main() {
	rows, cols := 200., 300.
	maxDuration := 1600 * time.Second
	simu := back.NewSimulation([]int{15, 1, 0}, rows, cols, maxDuration)
	simu.Start()
	//simu.Print()
	g := front.NewGame(simu, rows, cols)
	ebiten.SetWindowSize(1200, 800)
	ebiten.SetWindowTitle("Gocéan")
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
