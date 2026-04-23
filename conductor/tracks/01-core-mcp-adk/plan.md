# Implementation Plan: mcp-pdf-processor (Core, MCP, ADK)

## Objective
Implement `mcp-pdf-processor` including the custom CLI, MCP server, ADK toolkit, and all 40+ `pdfcpu` commands along with custom JSON features.

## Architecture & Design
1. **Operation Abstraction Layer (`internal/operations`):**
   - An interface defining `Run(args []string)` for all PDF operations (e.g., `merge`, `split`, `json-to-pdf`).
   - Standardizes inputs, flags, outputs, and logging across the application.
2. **CLI Interface (`internal/cli`):**
   - A zero-dependency handcrafted command registry using the standard `flag` package.
   - Parses CLI arguments and routes them to the correct `Operation`.
3. **MCP Server (`internal/mcp`):**
   - Uses `github.com/modelcontextprotocol/go-sdk`.
   - Maps the `operations` namespace into standard MCP Tools.
4. **ADK Toolkit (`internal/adk`):**
   - Uses `google.golang.org/adk`.
   - Exposes `Operation` instances for native LLM Tool / function calling.
5. **JSON Converter Engine (`internal/jsonpdf`):**
   - **`schema`:** Exposes the synthesized JSON Schema.
   - **`pdf-to-json`:** Parses PDF content and layout into a JSON representation.
   - **`json-to-pdf`:** Reads JSON input that matches the schema and invokes `pdfcpu/create` logic.

## Implementation Steps & Checklist

### Phase 1: Foundation & Custom CLI Framework
- [x] Initialize the Go module (`go mod init`).
- [x] Add the `github.com/pdfcpu/pdfcpu` dependency.
- [x] Implement the `Operation` interface in `internal/operations/operation.go`.
- [x] Implement the handcrafted CLI registry in `internal/cli/registry.go`.
- [x] Set up the root `main.go` entrypoint and route CLI execution.

### Phase 2: PDF Operations Core Implementation (Batch 1)
- [x] Implement information commands (`info`, `properties`, `validate`).
- [x] Implement layout & extraction (`extract`, `split`, `merge`, `trim`, `collect`, `crop`, `resize`, `rotate`, `pages`).
- [x] Integrate Phase 2 commands into the CLI registry and test via `go run main.go [command]`.

### Phase 3: Advanced PDF Operations (Batch 2)
- [ ] Implement security operations (`encrypt`, `decrypt`, `change user password`, `change owner password`, `permissions`).
- [x] Implement stamping & watermarking (`stamp`, `watermark`).
- [ ] Implement metadata & annotations (`annotations`, `attachments`, `portfolio`, `bookmarks`, `keywords`).
- [ ] Implement creation layout commands (`grid`, `booklet`, `nup`, `ndown`, `cut`, `poster`).
- [ ] Implement asset management (`images`, `fonts`, `import`).
- [ ] Implement interactive objects (`form`, `signatures`, `certificates`, `viewerpref`, `pagelayout`, `pagemode`, `boxes`).

### Phase 4: JSON & Schema Operations
- [x] Implement `schema` command/operation: Returns the synthesized `pdfcpu` JSON schema provided in the spec.
- [x] Implement `pdf-to-json` operation: Wraps pdfcpu's extraction APIs and converts the output to JSON.
- [x] Implement `json-to-pdf` operation: Parses a JSON file compliant with the schema and calls `pdfcpu` struct generation to create the PDF.

### Phase 5: MCP & ADK Servers Integration
- [x] Add MCP dependency (`github.com/modelcontextprotocol/go-sdk`).
- [x] Implement the MCP transport layer (`internal/mcp/server.go`) mapping all `operations` as MCP Tools.
- [x] Add ADK dependency (`google.golang.org/adk`).
- [x] Implement the ADK transport layer (`internal/adk/toolkit.go`) wrapping `operations` as ADK Tools.
- [x] Add custom `serve-mcp` and `serve-adk` CLI commands to the registry.

### Phase 6: Testing & Validation
- [x] Write unit tests for the zero-dependency CLI registry logic.
- [x] Write integration tests for fundamental PDF operations (`merge`, `json-to-pdf`).
- [x] Validate MCP server capabilities using an MCP client (e.g., Gemini CLI / Claude Desktop).
- [x] Run `CGO_ENABLED=0 go build` to ensure the CGO-free strict constraint is met.
