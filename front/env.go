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
	BackgroundImage      *ebiten.Image
	SardineMaleImage     *ebiten.Image
	SardineFemaleImage   *ebiten.Image
	SardineJuvenileImage *ebiten.Image
	BarracudaImage       *ebiten.Image
	Simu                 *back.Simu
	Rows, Cols           int
}

func NewGame(simu *back.Simu, rows, cols int) *Game {
	g := &Game{
		Simu: simu,
		Rows: rows,
		Cols: cols,
	}

	var err error
	g.BackgroundImage, _, err = ebitenutil.NewImageFromFile("background_test.PNG")
	if err != nil {
		log.Fatal(err)
	}

	g.SardineMaleImage, _, err = ebitenutil.NewImageFromFile("sardine_male.png")
	if err != nil {
		log.Fatal(err)
	}

	g.SardineFemaleImage, _, err = ebitenutil.NewImageFromFile("sardine_female.png")
	if err != nil {
		log.Fatal(err)
	}

	g.SardineJuvenileImage, _, err = ebitenutil.NewImageFromFile("sardine_species1.png")
	if err != nil {
		log.Fatal(err)
	}
	g.BarracudaImage, _, err = ebitenutil.NewImageFromFile("barracuda_species2.png")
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

	//on itère seulement sur les agents maintenant et donc
	for _, agent := range g.Simu.Env().Agents() {

		//positions de l'agent
		coord := agent.Coord()
		x := float64(coord.Y) * cellSizeX //  position horizontal
		y := float64(coord.X) * cellSizeY //  position vertical

		//sprite associé à chaque agent
		var img *ebiten.Image
		switch agent.Species() {
		case 1: // Sardine
			if agent.Generation() == 0 { // Juvénile
				img = g.SardineJuvenileImage
				scaleFactor = 0.5
			} else if agent.Sexe() == "male" {
				img = g.SardineMaleImage
				scaleFactor = 0.06
			} else {
				img = g.SardineFemaleImage
				scaleFactor = 0.05
			}
		case 2: // Barracuda
			img = g.BarracudaImage
			scaleFactor = 0.4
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
