package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"gitlab.utc.fr/jtchuend/projetsimulationia04/back"
	"gitlab.utc.fr/jtchuend/projetsimulationia04/front"
	"log"
	"time"
)

/*
Doublet Lucas
Lamah Pepe Emmanuel
Tchuendem Docgne Joyce
Renaud Augustin

Simulation Gocéan d'environnement marin centré sur les sardines et leur prédateur, les barracudas & pécheurs
Vous pouvez afficher l'évolution génétique (moyenne des statistiques des sardines) en pressant 'g' dans l'application
*/
func main() {
	x, y := 300., 200. // taille de la grille de simulation
	maxDuration := 1600 * time.Second

	//[]int{50, 4, 1} signifiant 50 sardines, 4 barracudas et un pécheur à l'initialisation
	simu := back.NewSimulation([]int{50, 4, 1}, x, y, maxDuration)
	simu.Start()

	g := front.NewGame(simu, x, y)
	ebiten.SetWindowSize(1200, 800)
	ebiten.SetWindowTitle("Gocéan")
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
