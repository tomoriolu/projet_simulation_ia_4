package front

import (
	"image"
	"image/color"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"gitlab.utc.fr/jtchuend/projetsimulationia04/back"
)

const (
	screenWidth  = 1620
	screenHeight = 1080
)

var T = []string{"g", "h", "i", "g", "r"}

type Game struct {
	BackgroundImage *ebiten.Image
	SardineImage    *ebiten.Image
	BarracudaImage  *ebiten.Image
	PecheurImage    *ebiten.Image
	Simu            *back.Simu
	x, y            float64
	options         []string // Options du menu
}

var (
	normalFont text.Face
)

func NewGame(simu *back.Simu, x, y float64) *Game {
	g := &Game{
		Simu:    simu,
		x:       y, // pour corriger l'utilisation étrange d'ebiten des coordonnées, à ne pas modifier
		y:       x,
		options: T,
	}

	var err error
	g.BackgroundImage, _, err = ebitenutil.NewImageFromFile("background_test.PNG")
	if err != nil {
		log.Fatal(err)
	}

	g.SardineImage, _, err = ebitenutil.NewImageFromFile("sardine_species1.png")
	if err != nil {
		log.Fatal(err)
	}
	g.BarracudaImage, _, err = ebitenutil.NewImageFromFile("barracuda_species2.png")
	if err != nil {
		log.Fatal(err)
	}
	g.PecheurImage, _, err = ebitenutil.NewImageFromFile("canneApeche.png")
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

	cellSizeX := float64(screenWidth) / float64(g.y)
	cellSizeY := float64(screenHeight) / float64(g.x)

	scaleFactor := 0.2

	//on itère sur les agents
	for _, agent := range g.Simu.Env().Agents() {

		//positions de l'agent
		coord := agent.Coord()
		x := float64(coord.X) * cellSizeX //  position horizontal
		y := float64(coord.Y) * cellSizeY //  position vertical

		//sprite associé à chaque agent
		var img *ebiten.Image
		switch agent.Species() {
		case 1:
			img = g.SardineImage
			coord = agent.Coord()

			//pour voir les zones de Boid des sardines
			if sardine, ok := agent.(*back.Sardine); ok {
				boidCircleSize := sardine.BoidVision()
				radius := boidCircleSize
				ebitenutil.DrawCircle(screen, x, y, radius, image.Opaque)
			}
			/*back.DebugPointsList = append(back.DebugPointsList, back.DebugPoints{
				Coord: back.Coord{X: coord.X, Y: coord.Y},
				Color: color.RGBA{R: 252, G: 3, B: 65, A: 125},
			})*/
		case 2:
			img = g.BarracudaImage
			/*			back.DebugPointsList = append(back.DebugPointsList, back.DebugPoints{
						Coord: back.Coord{X: coord.X, Y: coord.Y},
						Color: color.RGBA{R: 252, G: 3, B: 65, A: 125},
					})*/
			//TODO Augustin, tu peux utiliser ce block pour ajouter des points dans la liste de ce qui va être affichée

		case 3:
			img = g.PecheurImage
			color := color.RGBA{R: 255, G: 0, B: 0, A: 255}
			DrawCircleOutline(screen, x, y, back.FishRad, color)
			ebitenutil.DrawCircle(screen, x, y, back.FishRad, image.Opaque)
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

		DrawDebugPoints(screen, back.DebugPointsList, cellSizeX, cellSizeY)
	}

	//menu

	for i, option := range g.options {
		x := screenWidth / 2
		y := 100 + i*40

		// Couleur de l'option
		col := color.White
		/*if i == g.selected {
			col = color.RGBA{255, 255, 0, 255} // Jaune pour l'option sélectionnée
		}*/
		op := &text.DrawOptions{}
		op.GeoM.Translate(float64(x)+1, float64(y)+1)
		op.ColorScale.ScaleWithColor(col)

		text.Draw(screen, option, normalFont, op)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func DrawDebugPoints(screen *ebiten.Image, points []back.DebugPoints, cellSizeX float64, cellSizeY float64) {
	for _, point := range points {
		ebitenutil.DrawCircle(
			screen,
			point.Coord.X*cellSizeX, point.Coord.Y*cellSizeY,
			4,
			point.Color,
		)
	}
}

func DrawCircleOutline(screen *ebiten.Image, cx, cy, radius float64, col color.Color) {
	const segments = 100 // Nombre de segments pour approximer le cercle
	angleStep := 2 * math.Pi / segments

	for i := 0; i < segments; i++ {
		theta1 := float64(i) * angleStep
		theta2 := float64(i+1) * angleStep

		x1 := cx + radius*math.Cos(theta1)
		y1 := cy + radius*math.Sin(theta1)
		x2 := cx + radius*math.Cos(theta2)
		y2 := cy + radius*math.Sin(theta2)

		ebitenutil.DrawLine(screen, x1, y1, x2, y2, col)
	}
}

const (
	arcadeFontBaseSize = 8
)

var (
	arcadeFaceSource *text.GoTextFaceSource
)
var (
	shadowColor = color.RGBA{0, 0, 0, 0x80}
)

func drawTextWithShadow(rt *ebiten.Image, str string, x, y, scale int, clr color.Color, primaryAlign, secondaryAlign text.Align) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(x)+1, float64(y)+1)
	op.ColorScale.ScaleWithColor(shadowColor)
	op.LineSpacing = arcadeFontBaseSize * float64(scale)
	op.PrimaryAlign = primaryAlign
	op.SecondaryAlign = secondaryAlign
	text.Draw(rt, str, &text.GoTextFace{
		Source: arcadeFaceSource,
		Size:   arcadeFontBaseSize * float64(scale),
	}, op)

	op.GeoM.Reset()
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.Reset()
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(rt, str, &text.GoTextFace{
		Source: arcadeFaceSource,
		Size:   arcadeFontBaseSize * float64(scale),
	}, op)
}
