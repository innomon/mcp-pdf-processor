# Technical Stack & Constraints

## Core Technologies
- **Language:** Go (Latest Stable version).
- **PDF Engine:** `github.com/pdfcpu/pdfcpu` (Core library for all operations).
- **MCP Framework:** `github.com/modelcontextprotocol/go-sdk`.
- **ADK Framework:** `google.golang.org/adk`.

## Strict Constraints
- **CGO-FREE:** The project must be strictly CGO-free (`CGO_ENABLED=0`) to ensure seamless cross-compilation and memory safety. All dependencies must be pure Go.
- **Licensing:** 100% Open Source (MIT, Apache 2.0, or BSD). No commercial dependencies (strictly no UniDoc).
- **CLI Framework:** **Zero-dependency.** Must NOT use Cobra, spf13, or urfave/cli. Must implement a handcrafted command registry for CLI and slash commands utilizing only the standard library `flag` package.

## Architecture Guidelines
- **Operation Interface:** A shared `Command` or `Operation` abstraction layer (`internal/operations`) that handles the business logic (calling `pdfcpu`). This layer must be completely agnostic to the interface calling it (CLI, MCP, ADK).
- **Transport Wrappers:**
  - **CLI:** A custom router that maps arguments to operations.
  - **MCP:** A server that maps MCP Tool invocations (JSON/RPC) to the underlying operations using the Go SDK.
  - **ADK:** Exposes functions via metadata for LLM invocation.