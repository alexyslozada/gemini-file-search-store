package ui

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"google.golang.org/genai"
)

// Searcher interface define las operaciones que necesita la UI
type Searcher interface {
	Query(ctx context.Context, query string) (string, error)
	ListDocuments(ctx context.Context) ([]genai.Document, error)
	ClearAllDocuments(ctx context.Context) error
	DeleteDocumentByDisplayName(ctx context.Context, displayName string) error
	GetStoreName() string
}

// Interactive maneja la interfaz interactiva
type Interactive struct {
	searcher Searcher
	logger   *slog.Logger
	scanner  *bufio.Scanner
}

// NewInteractive crea una nueva instancia de la UI interactiva
func NewInteractive(searcher Searcher, logger *slog.Logger) *Interactive {
	if logger == nil {
		logger = slog.Default()
	}

	return &Interactive{
		searcher: searcher,
		logger:   logger,
		scanner:  bufio.NewScanner(os.Stdin),
	}
}

// Run inicia el modo interactivo de consultas
func (i *Interactive) Run(ctx context.Context) error {
	i.printWelcome()

	for {
		// Check context cancellation
		select {
		case <-ctx.Done():
			fmt.Println("\n👋 Operación cancelada")
			return ctx.Err()
		default:
		}

		fmt.Print("\n❓ Tu pregunta: ")
		if !i.scanner.Scan() {
			break
		}

		query := strings.TrimSpace(i.scanner.Text())
		lowerQuery := strings.ToLower(query)

		// Procesar comandos especiales
		if handled, shouldExit := i.handleCommand(ctx, query, lowerQuery); handled {
			if shouldExit {
				return nil
			}
			continue
		}

		if query == "" {
			continue
		}

		// Procesar consulta normal
		i.handleQuery(ctx, query)
	}

	if err := i.scanner.Err(); err != nil {
		return fmt.Errorf("error leyendo entrada: %w", err)
	}

	return nil
}

// handleCommand procesa comandos especiales y devuelve (handled, shouldExit)
func (i *Interactive) handleCommand(ctx context.Context, query, lowerQuery string) (bool, bool) {
	switch {
	case lowerQuery == "salir" || lowerQuery == "exit" || lowerQuery == "quit":
		fmt.Println("\n👋 ¡Hasta luego!")
		return true, true

	case lowerQuery == "ayuda" || lowerQuery == "help":
		i.printHelp()
		return true, false

	case lowerQuery == "listar" || lowerQuery == "list":
		if err := i.handleList(ctx); err != nil {
			i.logger.Error("Error listando documentos", "error", err)
			fmt.Printf("❌ Error: %v\n", err)
		}
		return true, false

	case lowerQuery == "limpiar" || lowerQuery == "clear":
		i.handleClear(ctx)
		return true, false

	case strings.HasPrefix(lowerQuery, "eliminar ") || strings.HasPrefix(lowerQuery, "delete "):
		i.handleDelete(ctx, query, lowerQuery)
		return true, false
	}

	return false, false
}

// handleQuery procesa una consulta normal
func (i *Interactive) handleQuery(ctx context.Context, query string) {
	fmt.Println("\n🔍 Buscando en los documentos...")

	response, err := i.searcher.Query(ctx, query)
	if err != nil {
		i.logger.Error("Error en consulta", "error", err)
		fmt.Printf("❌ Error: %v\n", err)
		return
	}

	// Mostrar respuesta con formato
	fmt.Println("\n" + strings.Repeat("-", 50))
	fmt.Println("📝 RESPUESTA:")
	fmt.Println(strings.Repeat("-", 50))
	fmt.Println(response)
	fmt.Println(strings.Repeat("-", 50))
}

// handleList lista todos los documentos
func (i *Interactive) handleList(ctx context.Context) error {
	docs, err := i.searcher.ListDocuments(ctx)
	if err != nil {
		return err
	}

	fmt.Printf("\n📚 Documentos en el Store: %s\n", i.searcher.GetStoreName())
	fmt.Println(strings.Repeat("-", 80))

	totalSize := int64(0)
	for idx, doc := range docs {
		totalSize += doc.SizeBytes

		fmt.Printf("\n[%d] %s\n", idx+1, doc.DisplayName)
		fmt.Printf("    📄 ID: %s\n", doc.Name)
		fmt.Printf("    📊 Tamaño: %.2f KB\n", float64(doc.SizeBytes)/1024)
		fmt.Printf("    🗂️  MIME: %s\n", doc.MIMEType)
		fmt.Printf("    📅 Creado: %s\n", doc.CreateTime.Format("2006-01-02 15:04:05"))
		fmt.Printf("    🔄 Actualizado: %s\n", doc.UpdateTime.Format("2006-01-02 15:04:05"))
		fmt.Printf("    ⚙️  Estado: %s\n", doc.State)

		// Mostrar metadata custom
		if len(doc.CustomMetadata) > 0 {
			fmt.Printf("    🏷️  Metadata:\n")
			for _, meta := range doc.CustomMetadata {
				if meta.StringValue != "" {
					fmt.Printf("       - %s: %s\n", meta.Key, meta.StringValue)
				}
			}
		}
	}

	fmt.Println(strings.Repeat("-", 80))
	fmt.Printf("\n📊 Total: %d documentos | Tamaño total: %.2f MB\n",
		len(docs), float64(totalSize)/(1024*1024))

	return nil
}

// handleClear elimina todos los documentos
func (i *Interactive) handleClear(ctx context.Context) {
	fmt.Print("\n⚠️  ¿Estás seguro de que quieres eliminar TODOS los documentos? (s/N): ")
	i.scanner.Scan()
	confirm := strings.ToLower(strings.TrimSpace(i.scanner.Text()))

	if confirm == "s" || confirm == "si" || confirm == "yes" || confirm == "y" {
		if err := i.searcher.ClearAllDocuments(ctx); err != nil {
			i.logger.Error("Error limpiando documentos", "error", err)
			fmt.Printf("❌ Error: %v\n", err)
		} else {
			fmt.Println("✅ Todos los documentos han sido eliminados")
		}
	} else {
		fmt.Println("❌ Operación cancelada")
	}
}

// handleDelete elimina un documento específico
func (i *Interactive) handleDelete(ctx context.Context, query, lowerQuery string) {
	// Extraer el nombre del archivo
	var fileName string
	if strings.HasPrefix(lowerQuery, "eliminar ") {
		fileName = strings.TrimSpace(query[9:])
	} else {
		fileName = strings.TrimSpace(query[7:])
	}

	if fileName == "" {
		fmt.Println("❌ Debes especificar el nombre del archivo")
		fmt.Println("   Ejemplo: eliminar archivo.md")
		return
	}

	if err := i.searcher.DeleteDocumentByDisplayName(ctx, fileName); err != nil {
		i.logger.Error("Error eliminando documento", "file", fileName, "error", err)
		fmt.Printf("❌ Error: %v\n", err)
	} else {
		fmt.Printf("✅ Documento eliminado exitosamente\n")
	}
}

// printWelcome imprime el mensaje de bienvenida
func (i *Interactive) printWelcome() {
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("🤖 MODO DE CONSULTA INTERACTIVA")
	fmt.Println(strings.Repeat("=", 50))
	fmt.Println("Escribe tu pregunta sobre los documentos cargados.")
	fmt.Println("Comandos especiales:")
	fmt.Println("  - 'salir' o 'exit': terminar el programa")
	fmt.Println("  - 'ayuda' o 'help': mostrar ayuda")
	fmt.Println("  - 'listar' o 'list': ver documentos cargados")
	fmt.Println("  - 'limpiar' o 'clear': eliminar todos los documentos")
	fmt.Println("  - 'eliminar <nombre>' o 'delete <nombre>': eliminar un documento")
	fmt.Println(strings.Repeat("-", 50))
}

// printHelp imprime el mensaje de ayuda
func (i *Interactive) printHelp() {
	fmt.Println("\n💡 Puedes hacer preguntas como:")
	fmt.Println("  - ¿De qué tratan los documentos?")
	fmt.Println("  - Resume el contenido principal")
	fmt.Println("  - ¿Qué dice sobre [tema específico]?")
	fmt.Println("  - Encuentra información sobre...")
	fmt.Println("\n📋 Comandos:")
	fmt.Println("  - listar/list: ver todos los documentos cargados")
	fmt.Println("  - limpiar/clear: eliminar todos los documentos")
	fmt.Println("  - eliminar <nombre>/delete <nombre>: eliminar un documento específico")
}

// PrintStats muestra estadísticas del store
func PrintStats(storeName string) {
	fmt.Printf("\n📊 Estadísticas del Store:\n")
	fmt.Printf("   Store ID: %s\n", storeName)
}
