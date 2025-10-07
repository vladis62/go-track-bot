package model

type (
	Flow   map[CommandKey]Chain
	Chain  map[Step]Action
	Step   int
	Action struct {
		Handler HandlerFunc
		Message string
	}
	HandlerFunc func(*UpdateLocal) error
)
