package back

type Objet interface {
	Start()
	Coord() Coord
	Species() int
	Orientation() float64
	ObjetID() AgentID
	Stop()
}
