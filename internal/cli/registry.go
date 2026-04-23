package cli

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"github.com/innomon/mcp-pdf-processor/internal/operations"
)

// Registry maintains a mapping of command names to operations.
type Registry struct {
	commands map[string]operations.Operation
}

// NewRegistry creates a new command registry.
func NewRegistry() *Registry {
	return &Registry{
		commands: make(map[string]operations.Operation),
	}
}

// Register adds a new operation to the registry.
func (r *Registry) Register(name string, op operations.Operation) {
	r.commands[name] = op
}

// Run parses the command line arguments and executes the corresponding operation.
func (r *Registry) Run() {
	usage := func() {
		fmt.Fprintf(os.Stderr, "Usage: %s <command> [args]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Available commands:\n")
		
		names := make([]string, 0, len(r.commands))
		for name := range r.commands {
			names = append(names, name)
		}
		sort.Strings(names)

		for _, name := range names {
			fmt.Fprintf(os.Stderr, "  %-15s %s\n", name, r.commands[name].Description())
		}
		fmt.Fprintf(os.Stderr, "\nUse %s <command> -h for help on a specific command.\n", os.Args[0])
	}
	flag.Usage = usage

	if len(os.Args) < 2 {
		flag.Usage()
		os.Exit(1)
	}

	cmdName := os.Args[1]
	if cmdName == "help" || cmdName == "-h" || cmdName == "--help" {
		flag.Usage()
		os.Exit(0)
	}

	op, ok := r.commands[cmdName]
	if !ok {
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", cmdName)
		flag.Usage()
		os.Exit(1)
	}

	if err := op.Run(os.Args[2:]); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
