package main

import (
	"log"

	"github.com/innomon/mcp-pdf-processor/internal/adk"
	"github.com/innomon/mcp-pdf-processor/internal/cli"
	"github.com/innomon/mcp-pdf-processor/internal/mcp"
	"github.com/innomon/mcp-pdf-processor/internal/operations"
)

func main() {
	registry := cli.NewRegistry()

	// Define all core operations
	ops := []operations.Operation{
		&operations.VersionOperation{},
		&operations.InfoOperation{},
		&operations.ValidateOperation{},
		&operations.MergeOperation{},
		&operations.SplitOperation{},
		&operations.ExtractOperation{},
		&operations.TrimOperation{},
		&operations.RotateOperation{},
		&operations.SchemaOperation{},
		&operations.JsonToPdfOperation{},
		&operations.PdfToJsonOperation{},
		&operations.CollectOperation{},
		&operations.PropertiesOperation{},
		&operations.OptimizeOperation{},
		&operations.WatermarkOperation{},
		&operations.StampOperation{},
		
		// Security
		&operations.EncryptOperation{},
		&operations.DecryptOperation{},
		&operations.ChangeUpwOperation{},
		&operations.ChangeOpwOperation{},
		&operations.PermissionsOperation{},
		
		// Metadata
		&operations.AnnotationsOperation{},
		&operations.AttachmentsOperation{},
		&operations.PortfolioOperation{},
		&operations.BookmarksOperation{},
		&operations.KeywordsOperation{},
		
		// Layout
		&operations.GridOperation{},
		&operations.BookletOperation{},
		&operations.NupOperation{},
		&operations.NdownOperation{},
		&operations.CutOperation{},
		&operations.PosterOperation{},
		
		// Assets & Interactive
		&operations.ImagesOperation{},
		&operations.FontsOperation{},
		&operations.ImportOperation{},
		&operations.FormOperation{},
		&operations.SignaturesOperation{},
		&operations.CertificatesOperation{},
		&operations.ViewerprefOperation{},
		&operations.PagelayoutOperation{},
		&operations.PagemodeOperation{},
		&operations.BoxesOperation{},
	}

	// Register core operations
	for _, op := range ops {
		registry.Register(op.Name(), op)
	}

	// Register serve-mcp
	registry.Register("serve-mcp", &operations.ServeMcpOperation{
		Ops: ops,
		ServeFunc: func(o []operations.Operation) error {
			s := mcp.NewServer("mcp-pdf-processor", "0.1.0", o)
			return s.Serve()
		},
	})

	// Register serve-adk
	registry.Register("serve-adk", &operations.ServeAdkOperation{
		Ops: ops,
		ServeFunc: func(o []operations.Operation) error {
			tk, err := adk.NewToolkit(o)
			if err != nil {
				return err
			}
			log.Printf("ADK Toolkit ready with %d tools", len(tk.Tools()))
			return nil
		},
	})

	// Execute the command
	registry.Run()
}
