package operations

import (
	"fmt"
)

type VersionOperation struct{}

func (o *VersionOperation) Run(args []string) error {
	fmt.Println("mcp-pdf-processor v0.1.0")
	return nil
}

func (o *VersionOperation) Name() string { return "version" }

func (o *VersionOperation) Description() string {
	return "Show the version information."
}
