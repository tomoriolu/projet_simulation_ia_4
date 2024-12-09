package back

type Agent interface {
	Start()
	Percept(*Environment)
	Deliberate()
	Act(*Environment)
}
