# Implementation Plan: Agentic Refactor for `serve-adk`

## Objective
Refactor the `ServeAdkOperation` (`serve-adk` command) to use the `github.com/innomon/agentic` framework instead of directly calling `adk.NewToolkit`. This allows the application to configure an agent hierarchy and tools dynamically via a `config.yaml` file.

## Key Files & Context
- `go.mod`: Needs to add `github.com/innomon/agentic`.
- `main.go`: Where the `serve-adk` operation is initialized and registered in the CLI registry.
- `internal/operations/serve_adk.go`: The implementation of the `serve-adk` command.
- `example-config.yaml` (new): A sample configuration demonstrating how to expose the tools using the agentic pattern.

## Implementation Steps

1. **Dependency Update:**
   - [x] Add `github.com/innomon/agentic` to `go.mod` using `go get`.

2. **Refactor `ServeAdkOperation`:**
   - [x] Update `internal/operations/serve_adk.go` to accept an optional `config.yaml` path as an argument.
   - [x] Remove the direct initialization of `adk.NewToolkit`.
   - [x] Update the `ServeFunc` signature to pass the CLI `args []string` so it can extract the config path.

3. **Agentic Initialization Logic (`main.go` / `serve_adk.go`):**
   - [x] Import `github.com/innomon/agentic/pkg/config` and `github.com/innomon/agentic/pkg/registry`.
   - [x] Load the configuration from the provided file path or load the default.
   - [x] For each available `pdfcpu` operation:
     - [x] Use `registry.RegisterToolHandler(op.Name(), handlerFunc)` to register the tool.
     - [x] The `handlerFunc` will receive `(ctx context.Context, toolArgs map[string]any)` and convert the arguments back into `[]string` for `op.Run(args)`. We will define the schema to expect `args` as a space-separated string, identical to how `adk.GenericArgs` worked previously.
   - [x] Initialize the `agentic` registry using `reg := registry.New(cfg)`.
   - [x] Start the agentic launcher which exposes the ADK server capabilities.

4. **Example Configuration:**
   - [x] Create an `example-agentic-config.yaml` showing an agent (e.g., `pdf_assistant`) and referencing a few of the newly registered tools (like `merge`, `split`, `info`) with their schemas.

## Verification & Testing
- [x] Run `go run main.go serve-adk example-agentic-config.yaml`.
- [x] Verify the server starts successfully using the Agentic framework.
- [x] Verify tools are correctly registered by checking the console output or using an MCP/ADK client.
