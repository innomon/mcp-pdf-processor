package operations

// Operation defines the interface for all PDF operations.
type Operation interface {
	// Run executes the operation with the given arguments.
	Run(args []string) error
	// Description returns a short description of the operation.
	Description() string
	// Name returns the name of the operation.
	Name() string
}
