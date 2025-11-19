# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go CLI application that uses Google's Gemini API to create a searchable knowledge base from Markdown files. It uploads Markdown files to a Gemini File Search Store and provides an interactive query interface to ask questions about the documents using AI.

## Development Commands

### Build and Run
```bash
# Build the binary
go build -o gemini-markdown-search main.go

# Run with all parameters
go run main.go -api-key="YOUR_API_KEY" -folder="./path/to/markdown" -store-name="my-store"

# Run using environment variable for API key
export GEMINI_API_KEY="your_api_key_here"
go run main.go -folder="./path/to/markdown"

# Run in query-only mode (skip upload)
go run main.go -skip-upload -query="What are the main topics?"

# Run with existing store in interactive mode
go run main.go -skip-upload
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
```

## Architecture

### Core Components

**MarkdownFileSearcher** (lines 17-304): The main struct that encapsulates all functionality. It maintains:
- `client`: Gemini API client instance
- `ctx`: Context for API operations
- `storeName`: Identifier for the File Search Store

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
