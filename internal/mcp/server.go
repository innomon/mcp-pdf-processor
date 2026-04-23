package mcp

import (
	"context"
	"fmt"

	"github.com/innomon/mcp-pdf-processor/internal/operations"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Server struct {
	mcpServer *mcp.Server
	ops       map[string]operations.Operation
}

type toolArgs struct {
	Args string `json:"args" jsonschema:"description=Space separated arguments for the PDF command"`
}

func NewServer(name, version string, ops []operations.Operation) *Server {
	mcpS := mcp.NewServer(&mcp.Implementation{
		Name:    name,
		Version: version,
	}, nil)

	s := &Server{
		mcpServer: mcpS,
		ops:       make(map[string]operations.Operation),
	}

	for _, op := range ops {
		s.ops[op.Name()] = op
		currentOp := op
		mcp.AddTool(mcpS, &mcp.Tool{
			Name:        currentOp.Name(),
			Description: currentOp.Description(),
		}, func(ctx context.Context, req *mcp.CallToolRequest, args toolArgs) (*mcp.CallToolResult, any, error) {
			var opArgs []string
			if args.Args != "" {
				opArgs = append(opArgs, args.Args)
			}
			
			if err := currentOp.Run(opArgs); err != nil {
				return &mcp.CallToolResult{
					Content: []mcp.Content{
						&mcp.TextContent{Text: fmt.Sprintf("Error: %v", err)},
					},
					IsError: true,
				}, nil, nil
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: fmt.Sprintf("%s executed successfully", currentOp.Name())},
				},
			}, nil, nil
		})
	}

	return s
}

func (s *Server) Serve() error {
	return s.mcpServer.Run(context.Background(), &mcp.StdioTransport{})
}
