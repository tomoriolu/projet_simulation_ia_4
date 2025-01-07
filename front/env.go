package front

import (
	"fmt"
	"gitlab.utc.fr/jtchuend/projetsimulationia04/back/agents"
	"image"
	"image/color"
	"log"
	"time"

	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"gitlab.utc.fr/jtchuend/projetsimulationia04/back"
	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
	"gonum.org/v1/plot/vg/draw"
	"gonum.org/v1/plot/vg/vgimg"
)

var lastUpdateTime time.Time

const (
	screenWidth  = 1620
	screenHeight = 1000
)

type Game struct {
	BackgroundImage *ebiten.Image
	SardineImage    *ebiten.Image
	BarracudaImage  *ebiten.Image
	PecheurImage    *ebiten.Image
	Simu            *back.Simu
	x, y            float64

	// pour les graphs de génétique
	graphImg    *ebiten.Image
	graphEnergy plotter.XYs
	graphVision plotter.XYs
	graphSpeed  plotter.XYs
	xAxisValue  float64
	showGraphs  bool
}

func NewGame(simu *back.Simu, x, y float64) *Game {
	g := &Game{
		Simu:        simu,
		x:           y, // Ebiten-specific coordinate usage
		y:           x,
		graphEnergy: plotter.XYs{},
		graphVision: plotter.XYs{},
		graphSpeed:  plotter.XYs{},
	}
	g.updateGraph()

	var err error
	g.BackgroundImage, _, err = ebitenutil.NewImageFromFile("front/images/background/background.PNG")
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
	// affichage/désaffichage des graphs
	if inpututil.IsKeyJustPressed(ebiten.KeyG) {
		g.showGraphs = !g.showGraphs
	}
	// à chaque pas de la simu on recalcule toutes les valeurs et on incrémente l'axe des abscisses
	g.xAxisValue++

	avgEnergy := AverageSardineAttribute(func(s *agents.Sardine) float64 {
		return float64(s.EnergyMax())
	})
	avgVision := AverageSardineAttribute(func(s *agents.Sardine) float64 {
		return s.Vision()
	})
	avgBaseSpeed := AverageSardineAttribute(func(s *agents.Sardine) float64 {
		return s.BaseSpeed()
	})

	g.graphEnergy = append(g.graphEnergy, plotter.XY{X: g.xAxisValue, Y: avgEnergy})
	g.graphVision = append(g.graphVision, plotter.XY{X: g.xAxisValue, Y: avgVision})
	g.graphSpeed = append(g.graphSpeed, plotter.XY{X: g.xAxisValue, Y: avgBaseSpeed})

	// on actualise les graphs si on les affiche
	if g.showGraphs {
		g.updateGraph()
	}

	now := time.Now()
	if !lastUpdateTime.IsZero() {
		fmt.Printf("Time since last update: %v\n", now.Sub(lastUpdateTime))
	}
	lastUpdateTime = now

	g.Simu.Step()
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.DrawImage(g.BackgroundImage, nil)

	cellSizeX := float64(screenWidth) / float64(g.y)
	cellSizeY := float64(screenHeight) / float64(g.x)

	scaleFactor := 0.22

	//on itère sur les agents
	for _, agent := range g.Simu.Env().Agents() {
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

			/*			if sardine, ok := agent.(*back.Sardine); ok {
						if sardine.Predator == true {
							boidCircleSize := sardine.BoidVision()
							radius := boidCircleSize
							ebitenutil.DrawCircle(screen, x, y, radius, image.Opaque)
						}
					}*/
		case 2:
			img = g.BarracudaImage

		case 3:
			img = g.PecheurImage
			redColor := color.RGBA{R: 255, G: 0, B: 0, A: 255}
			DrawCircleOutline(screen, x, y, agents.FishRad*4.5, redColor)
			ebitenutil.DrawCircle(screen, x, y, agents.FishRad*4.5, image.Opaque)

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

		DrawDebugPoints(screen, agents.DebugPointsList, cellSizeX, cellSizeY)
	}

	ebitenutil.DebugPrint(screen, "Press 'G' to toggle genetic graphs")

	// si le boolean d'affichage est actif on affiche le graph
	if g.showGraphs {
		log.Println("Menu toggled")
		menuBg := ebiten.NewImage(screen.Bounds().Dx(), screen.Bounds().Dy())
		menuBg.Fill(color.RGBA{0, 0, 0, 128})
		screen.DrawImage(menuBg, nil)

		opts := &ebiten.DrawImageOptions{}
		opts.GeoM.Translate(100, 100)
		screen.DrawImage(g.graphImg, opts)
	}
}

// fct nécessaire à Ebiten pour déterminer la taille de la fenêtre
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

// fonction de debuggin, affiche l'ensemble des points de la liste DebugPoints présente dans le back
func DrawDebugPoints(screen *ebiten.Image, points []agents.DebugPoints, cellSizeX float64, cellSizeY float64) {
	for _, point := range points {
		ebitenutil.DrawCircle(
			screen,
			point.Coord.X*cellSizeX, point.Coord.Y*cellSizeY,
			4,
			point.Color,
		)
	}
}

// updateGraph créer un graph gonum avec puis le converti en image ebiten
// converts it to an Ebiten image, and updates g.graphImg.
func (g *Game) updateGraph() {
	p := plot.New()
	// légendes
	p.Title.Text = "Genetics modifications over Time"
	p.X.Label.Text = "Simulation iteration"
	p.Y.Label.Text = "Value"

	// courbe de l'énergie
	energyLine, err := plotter.NewLine(g.graphEnergy)
	if err != nil {
		log.Println("Error creating energy line:", err)
		return
	}
	energyLine.Color = color.RGBA{R: 255, A: 255} // Red line

	// courbe de la vision
	visionLine, err := plotter.NewLine(g.graphVision)
	if err != nil {
		log.Println("Error creating vision line:", err)
		return
	}
	visionLine.Color = color.RGBA{G: 255, A: 255} // Green line

	// courbe de la vitesse
	speedLine, err := plotter.NewLine(g.graphSpeed)
	if err != nil {
		log.Println("Error creating speed line:", err)
		return
	}
	speedLine.Color = color.RGBA{B: 255, A: 255} // Blue line

	// pour inclure les lignes et légendes
	p.Add(energyLine, visionLine, speedLine)
	p.Legend.Add("Energy", energyLine)
	p.Legend.Add("Vision", visionLine)
	p.Legend.Add("Speed", speedLine)

	// taille finale du graph, peut-être rendre modulable dans la durée de la simu?
	p.X.Min = 0
	p.X.Max = 10000
	p.Y.Min = 37
	p.Y.Max = 70

	// dimensions de l'affichage
	width := 1050
	height := 600
	img := vgimg.New(vg.Length(width), vg.Length(height))
	dc := draw.New(img)

	p.Draw(dc)

	// on converti le graph Gonum en image Ebiten
	g.graphImg = ebiten.NewImageFromImage(img.Image())
}

// fonction de calcul de la moyenne des attributs de la pop de sardine pour une fonction getter choisie
func AverageSardineAttribute(getAttribute func(s *agents.Sardine) float64) float64 {
	if len(agents.SetSardines) == 0 {
		return 0
	}
	var sum float64
	for i := range agents.SetSardines {
		sum += getAttribute(&agents.SetSardines[i])
	}
	return sum / float64(len(agents.SetSardines))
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
