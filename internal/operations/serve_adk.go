package operations

import (
	"fmt"
)

type ServeAdkOperation struct {
	Ops []Operation
	ServeFunc func([]string, []Operation) error
}

func (o *ServeAdkOperation) Run(args []string) error {
	fmt.Println("Starting ADK server...")
	return o.ServeFunc(args, o.Ops)
}

func (o *ServeAdkOperation) Description() string {
	return "Start the ADK toolkit to expose PDF operations as tools."
}

func (o *ServeAdkOperation) Name() string {
	return "serve-adk"
}
