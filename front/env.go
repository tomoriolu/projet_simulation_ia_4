package front

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"gitlab.utc.fr/jtchuend/projetsimulationia04/back"
)

const (
	screenWidth  = 1200
	screenHeight = 800
)

type Game struct {
	BackgroundImage *ebiten.Image
	SardineImage    *ebiten.Image
	BarracudaImage  *ebiten.Image
	PecheurImage    *ebiten.Image
	Simu            *back.Simu
	Rows, Cols      float64
}

func NewGame(simu *back.Simu, rows, cols float64) *Game {
	g := &Game{
		Simu: simu,
		Rows: rows,
		Cols: cols,
	}

	var err error
	g.BackgroundImage, _, err = ebitenutil.NewImageFromFile("front/images/background/background_test.PNG")
	if err != nil {
		log.Fatal(err)
	}

	g.SardineImage, _, err = ebitenutil.NewImageFromFile("front/images/agents/sardine_species1.png")
	if err != nil {
		log.Fatal(err)
	}
	g.BarracudaImage, _, err = ebitenutil.NewImageFromFile("front/images/agents/barracuda_species2.png")
	if err != nil {
		log.Fatal(err)
	}
	g.PecheurImage, _, err = ebitenutil.NewImageFromFile("front/images/canneApeche.png")
	if err != nil {
		log.Fatal(err)
	}

	return g
}

func (g *Game) Update() error {
	g.Simu.Step()
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.DrawImage(g.BackgroundImage, nil)

	cellSizeX := float64(screenWidth) / float64(g.Cols)
	cellSizeY := float64(screenHeight) / float64(g.Rows)

	scaleFactor := 0.2

	//on itère sur les agents
	for _, agent := range g.Simu.Env().Agents() {

		//positions de l'agent
		coord := agent.Coord()
		x := float64(coord.Y) * cellSizeX //  position horizontal
		y := float64(coord.X) * cellSizeY //  position vertical

		//sprite associé à chaque agent
		var img *ebiten.Image
		switch agent.Species() {
		case 1:
			img = g.SardineImage
			coord = agent.Coord()

			//pour voir les zones de Boid des sardines
			/*			if sardine, ok := agent.(*back.Sardine); ok {
						boidCircleSize := sardine.BoidVision()
						radius := boidCircleSize // Just an example
						ebitenutil.DrawCircle(screen, x, y, radius, image.Opaque)
					}*/
		case 2:
			img = g.BarracudaImage

		case 3:
			img = g.PecheurImage
		}

		w, h := img.Size()

		op := &ebiten.DrawImageOptions{}

		op.GeoM.Scale(scaleFactor, scaleFactor)

		centerX := float64(w) / 2
		centerY := float64(h) / 2
		op.GeoM.Translate(-centerX*scaleFactor, -centerY*scaleFactor)

		op.GeoM.Rotate(agent.Orientation())

		op.GeoM.Translate(x, y)

		screen.DrawImage(img, op)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}
