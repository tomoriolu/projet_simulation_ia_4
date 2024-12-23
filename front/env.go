package front

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"gitlab.utc.fr/jtchuend/projetsimulationia04/back"
)

const (
	screenWidth  = 1200
	screenHeight = 800
)

type Game struct {
	BackgroundImage *ebiten.Image
	Simu            *back.Simu
	Rows            int
	Cols            int
}

func (g *Game) Update() error {
	g.Simu.Step()
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// background
	screen.DrawImage(g.BackgroundImage, nil)

	// affiche l'ensemble des éléments de la simulation, parcours toute la grille de state
	cellSize := 10.0
	state := g.Simu.Env().State()
	for i := 0; i < g.Rows; i++ {
		for j := 0; j < g.Cols; j++ {
			if state[i][j] == 1 { //sardine
				x := float64(j)*cellSize + cellSize/2
				y := float64(i)*cellSize + cellSize/2
				vector.DrawFilledCircle(screen, float32(x), float32(y), 4, color.RGBA{R: 0xFF, A: 0xFF}, false)
			} else if state[i][j] == 2 { //barracuda
				x := float64(j)*cellSize + cellSize/2
				y := float64(i)*cellSize + cellSize/2
				vector.DrawFilledCircle(screen, float32(x), float32(y), 4, color.RGBA{R: 0x00, G: 0x00, B: 0xFF, A: 0xFF}, false)
			}
		}
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}
