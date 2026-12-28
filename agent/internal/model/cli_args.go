package model

type (
	ArgInfo[T any] struct {
		Name         string
		Short        string
		DefaultValue T
		Description  string
		Required     bool
	}
	Arg[T any] struct {
		Name  string
		Value T
	}
)
