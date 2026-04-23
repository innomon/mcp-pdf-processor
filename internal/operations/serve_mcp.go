package operations

import (
	"fmt"
)

type ServeMcpOperation struct {
	Ops []Operation
	// We use a func to avoid circular dependency
	ServeFunc func([]Operation) error
}

func (o *ServeMcpOperation) Run(args []string) error {
	fmt.Println("Starting MCP server...")
	return o.ServeFunc(o.Ops)
}

func (o *ServeMcpOperation) Description() string {
	return "Start the MCP server to expose PDF operations as tools."
}

func (o *ServeMcpOperation) Name() string {
	return "serve-mcp"
}
