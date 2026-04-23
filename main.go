package main

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"github.com/innomon/mcp-pdf-processor/internal/cli"
	"github.com/innomon/mcp-pdf-processor/internal/mcp"
	"github.com/innomon/mcp-pdf-processor/internal/operations"

	"github.com/innomon/agentic/pkg/config"
	"github.com/innomon/agentic/pkg/console"
	agenticRegistry "github.com/innomon/agentic/pkg/registry"

	adklauncher "google.golang.org/adk/cmd/launcher"
	"google.golang.org/adk/cmd/launcher/universal"
	"google.golang.org/adk/cmd/launcher/web"
	"google.golang.org/adk/cmd/launcher/web/a2a"
	"google.golang.org/adk/cmd/launcher/web/api"
	"google.golang.org/adk/cmd/launcher/web/webui"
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
		ServeFunc: func(args []string, o []operations.Operation) error {
			ctx := context.Background()

			fs := flag.NewFlagSet("serve-adk", flag.ContinueOnError)
			webUI := fs.Bool("webui", false, "enable webui")
			a2aFlag := fs.Bool("a2a", false, "enable a2a")
			consoleFlag := fs.Bool("console", false, "enable console")
			apiFlag := fs.Bool("api", true, "enable api")
			if err := fs.Parse(args); err != nil {
				return err
			}

			parsedArgs := fs.Args()
			var cfg *config.Config
			var err error
			var largs = 0

			if len(parsedArgs) > 1 && (strings.HasSuffix(parsedArgs[1], ".yml") || strings.HasSuffix(parsedArgs[1], ".yaml")) {
				cfg, err = config.Load(parsedArgs[1])
				if err != nil {
					return err
				}
				parsedArgs = append(parsedArgs[:1], parsedArgs[2:]...)
			} else if len(parsedArgs) > 0 && (strings.HasSuffix(parsedArgs[0], ".yml") || strings.HasSuffix(parsedArgs[0], ".yaml")) {
				cfg, err = config.Load(parsedArgs[0])
				if err != nil {
					return err
				}
				largs = 1
			} else {
				cfg, err = config.LoadDefault()
				if err != nil {
					return err
				}
			}

			if *webUI {
				cfg.WebUI = true
			}
			if *a2aFlag {
				cfg.A2A = true
			}
			if *consoleFlag {
				cfg.Console = true
			}

			// Register core operations as tools
			for _, op := range o {
				currentOp := op
				agenticRegistry.RegisterToolHandler(currentOp.Name(), func(ctx context.Context, toolArgs map[string]any) (any, error) {
					var opArgs []string
					if val, ok := toolArgs["args"].(string); ok && val != "" {
						opArgs = append(opArgs, val)
					}
					if err := currentOp.Run(opArgs); err != nil {
						return nil, err
					}
					return fmt.Sprintf("%s executed successfully", currentOp.Name()), nil
				})
			}

			reg := agenticRegistry.New(cfg)
			defer reg.Close()

			launcherConfig, err := reg.BuildLauncherConfig(ctx)
			if err != nil {
				return err
			}

			var webSublaunchers []web.Sublauncher
			if *apiFlag {
				webSublaunchers = append(webSublaunchers, api.NewLauncher())
			}
			if cfg.WebUI {
				webSublaunchers = append(webSublaunchers, webui.NewLauncher())
			}
			if cfg.A2A {
				webSublaunchers = append(webSublaunchers, a2a.NewLauncher())
			}

			var launchers []adklauncher.SubLauncher
			if cfg.Console {
				launchers = append(launchers, console.New())
			}
			launchers = append(launchers, web.NewLauncher(webSublaunchers...))

			l := universal.NewLauncher(launchers...)

			remainingArgs := parsedArgs[largs:]
			if len(remainingArgs) == 0 {
				remainingArgs = []string{"web"}
				if *apiFlag {
					remainingArgs = append(remainingArgs, "api")
				}
				if cfg.WebUI {
					remainingArgs = append(remainingArgs, "webui")
				}
				if cfg.A2A {
					remainingArgs = append(remainingArgs, "a2a")
				}
			}

			return l.Execute(ctx, launcherConfig, remainingArgs)
		},
	})

	// Execute the command
	registry.Run()
}
