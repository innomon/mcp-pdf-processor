package adk

import (
	"fmt"

	"github.com/innomon/mcp-pdf-processor/internal/operations"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/functiontool"
)

type Toolkit struct {
	tools []tool.Tool
}

type GenericArgs struct {
	Args string `json:"args" jsonschema:"description=Space separated arguments for the PDF command"`
}

func NewToolkit(ops []operations.Operation) (*Toolkit, error) {
	tk := &Toolkit{}

	for _, op := range ops {
		// Capture op for the closure
		currentOp := op
		
		t, err := functiontool.New(
			functiontool.Config{
				Name:        currentOp.Name(),
				Description: currentOp.Description(),
			},
			func(ctx tool.Context, args GenericArgs) (string, error) {
				var opArgs []string
				if args.Args != "" {
					opArgs = append(opArgs, args.Args)
				}
				
				if err := currentOp.Run(opArgs); err != nil {
					return "", err
				}
				return fmt.Sprintf("%s executed successfully", currentOp.Name()), nil
			},
		)
		if err != nil {
			return nil, err
		}
		tk.tools = append(tk.tools, t)
	}

	return tk, nil
}

func (tk *Toolkit) Tools() []tool.Tool {
	return tk.tools
}
