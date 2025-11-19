# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go CLI application that uses Google's Gemini API to create a searchable knowledge base from Markdown files. It uploads Markdown files to a Gemini File Search Store and provides an interactive query interface to ask questions about the documents using AI.

**Recent Improvements (2025):**
- ✅ Reorganized into clean architecture with pkg/ and internal/ packages
- ✅ Added structured logging with slog
- ✅ Implemented context-based cancellation and graceful shutdown
- ✅ Added comprehensive unit tests
- ✅ Improved error handling and validation

## Development Commands

### Build and Run
```bash
# Build the binary
go build -o gemini-markdown-search ./cmd/gemini-search/

# Run with all parameters
go run ./cmd/gemini-search/ -api-key="YOUR_API_KEY" -folder="./path/to/markdown" -store-name="my-store"

# Run using environment variable for API key
export GEMINI_API_KEY="your_api_key_here"
go run ./cmd/gemini-search/ -folder="./path/to/markdown"

# Run in query-only mode (skip upload)
go run ./cmd/gemini-search/ -skip-upload -query="What are the main topics?"

# Run with existing store in interactive mode
go run ./cmd/gemini-search/ -skip-upload
```

### Dependencies
```bash
# Install/update dependencies
go mod download

# Tidy dependencies
go mod tidy

# View dependency graph
go mod graph
```

### Testing
```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./pkg/config/
go test ./pkg/searcher/
go test ./internal/ui/

# Run benchmarks
go test -bench=. ./...
```

## Architecture

The project follows a clean architecture pattern:

```
gemini-markdown-search/
├── cmd/
│   └── gemini-search/    # Application entry point
│       └── main.go
├── pkg/                  # Public reusable packages
│   ├── config/          # Configuration management
│   └── searcher/        # Core search functionality
└── internal/            # Internal packages
    └── ui/             # User interface (interactive mode)
```

### Core Components

**pkg/config**: Configuration management
- Loads configuration from flags and environment variables
- Validates configuration
- Provides log level conversion

**pkg/searcher**: Core search functionality
- `MarkdownFileSearcher`: Main struct that manages:
  - `client`: Gemini API client instance
  - `storeName`: Identifier for the File Search Store
  - `logger`: Structured logger instance
- Context-aware operations for cancellation support

**internal/ui**: Interactive user interface
- `Interactive`: Manages REPL-style interface
- Implements `Searcher` interface for testability
- Handles special commands and queries

### Key Workflows

1. **Store Management** (`CreateOrGetStore`, lines 50-83):
   - Lists existing stores to check for reusable instances
   - Creates new store only if one with the same display name doesn't exist
   - Stores the store name for subsequent operations

2. **File Upload Pipeline** (`LoadFolder` → `findMarkdownFiles` → `UploadMarkdownFile`):
   - Recursively walks directory tree to find all `.md` files
   - Uploads each file individually with metadata (file type, relative path)
   - Monitors upload operations until completion
   - Provides detailed progress reporting and error handling

3. **Query System** (`Query`, lines 199-244):
   - Configures Gemini model (gemini-2.5-flash) with File Search tool
   - Links to the specific File Search Store
   - Processes natural language queries against uploaded documents
   - Extracts text responses from candidates

4. **Interactive Mode** (`InteractiveMode`, lines 293+):
   - Provides a REPL-style interface for querying documents
   - Supports special commands:
     - `salir/exit/quit`: Exit the program
     - `ayuda/help`: Show help
     - `listar/list`: View all uploaded documents with details
     - `limpiar/clear`: Delete all documents (with confirmation)
     - `eliminar <name>/delete <name>`: Delete a specific document
   - Continuously accepts queries until user exits

5. **Document Management**:
   - `ListDocuments()`: Lists all documents with metadata, size, creation dates
   - `DeleteDocument(docName)`: Deletes a specific document by ID
   - `DeleteDocumentByDisplayName(displayName)`: Deletes by display name
   - `ClearAllDocuments()`: Removes all documents from the store
   - `getExistingDocuments()`: Returns a map of existing documents for duplicate detection

### Command-Line Flags

- `-api-key`: Gemini API key (defaults to `GEMINI_API_KEY` env var)
- `-folder`: Directory containing Markdown files to upload
- `-store-name`: Display name for the File Search Store (default: "markdown-knowledge-base")
- `-query`: Single query to execute non-interactively
- `-skip-upload`: Bypass file upload and only perform queries
- `-replace-duplicates`: Automatically replace existing documents with the same name during upload

### API Integration

Uses `google.golang.org/genai` SDK with:
- `FileSearchStores`: For creating/listing stores and uploading documents
- `Models.GenerateContent`: For querying with File Search tool integration
- `Operations`: For monitoring async upload operations

### System Prompt and AI Behavior

The `Query` method (lines 247-310) includes a strict system instruction that constrains the AI to:

**Core Constraints:**
- Only answer based on documents in the File Search Store
- Never use external knowledge or make assumptions
- Explicitly state when information is not found in documents
- Never offer alternatives or suggestions outside the documents
- Always cite the source document when possible

**Course Link Generation:**
- When recommending courses found in documents, automatically generates clickeable links
- Format: `https://ed.team/cursos/{{slug}}` where slug comes from the documents
- Uses Markdown format: `[Course Name](https://ed.team/cursos/slug)`
- Slug must be exactly as it appears in documents (no modifications)

**Response Formatting:**
- Uses Markdown for formatted responses
- Creates bulleted lists for multiple items
- Uses bold text for important information
- Maintains organized, easy-to-read responses

This ensures the system acts as a precise document search tool with enhanced course recommendation capabilities.

### Error Handling Patterns

- All major operations return descriptive errors with context using `fmt.Errorf`
- Upload failures are collected and reported in summary
- Operations are monitored with polling and progress indicators
- Document deletion operations include confirmation prompts for bulk actions
- MIME type is explicitly set to `text/markdown` to avoid detection errors

# The gopls MCP server

These instructions describe how to efficiently work in the Go programming language using the gopls MCP server. You can load this file directly into a session where the gopls MCP server is connected.

## Detecting a Go workspace

At the start of every session, you MUST use the `go_workspace` tool to learn about the Go workspace. The rest of these instructions apply whenever that tool indicates that the user is in a Go workspace.

## Go programming workflows

These guidelines MUST be followed whenever working in a Go workspace. There are two workflows described below: the 'Read Workflow' must be followed when the user asks a question about a Go workspace. The 'Edit Workflow' must be followed when the user edits a Go workspace.

You may re-do parts of each workflow as necessary to recover from errors. However, you must not skip any steps.

### Read workflow

The goal of the read workflow is to understand the codebase.

1. **Understand the workspace layout**: Start by using `go_workspace` to understand the overall structure of the workspace, such as whether it's a module, a workspace, or a GOPATH project.

2. **Find relevant symbols**: If you're looking for a specific type, function, or variable, use `go_search`. This is a fuzzy search that will help you locate symbols even if you don't know the exact name or location.
   EXAMPLE: search for the 'Server' type: `go_search({"query":"server"})`

3. **Understand a file and its intra-package dependencies**: When you have a file path and want to understand its contents and how it connects to other files *in the same package*, use `go_file_context`. This tool will show you a summary of the declarations from other files in the same package that are used by the current file. `go_file_context` MUST be used immediately after reading any Go file for the first time, and MAY be re-used if dependencies have changed.
   EXAMPLE: to understand `server.go`'s dependencies on other files in its package: `go_file_context({"file":"/path/to/server.go"})`

4. **Understand a package's public API**: When you need to understand what a package provides to external code (i.e., its public API), use `go_package_api`. This is especially useful for understanding third-party dependencies or other packages in the same monorepo.
   EXAMPLE: to see the API of the `storage` package: `go_package_api({"packagePaths":["example.com/internal/storage"]})`

### Editing workflow

The editing workflow is iterative. You should cycle through these steps until the task is complete.

1. **Read first**: Before making any edits, follow the Read Workflow to understand the user's request and the relevant code.

2. **Find references**: Before modifying the definition of any symbol, use the `go_symbol_references` tool to find all references to that identifier. This is critical for understanding the impact of your change. Read the files containing references to evaluate if any further edits are required.
   EXAMPLE: `go_symbol_references({"file":"/path/to/server.go","symbol":"Server.Run"})`

3. **Make edits**: Make the required edits, including edits to references you identified in the previous step. Don't proceed to the next step until all planned edits are complete.

4. **Check for errors**: After every code modification, you MUST call the `go_diagnostics` tool. Pass the paths of the files you have edited. This tool will report any build or analysis errors.
   EXAMPLE: `go_diagnostics({"files":["/path/to/server.go"]})`

5. **Fix errors**: If `go_diagnostics` reports any errors, fix them. The tool may provide suggested quick fixes in the form of diffs. You should review these diffs and apply them if they are correct. Once you've applied a fix, re-run `go_diagnostics` to confirm that the issue is resolved. It is OK to ignore 'hint' or 'info' diagnostics if they are not relevant to the current task. Note that Go diagnostic messages may contain a summary of the source code, which may not match its exact text.

6. **Run tests**: Once `go_diagnostics` reports no errors (and ONLY once there are no errors), run the tests for the packages you have changed. You can do this with `go test [packagePath...]`. Don't run `go test ./...` unless the user explicitly requests it, as doing so may slow down the iteration loop.


