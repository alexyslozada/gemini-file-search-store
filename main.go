package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"google.golang.org/genai"
)

// MarkdownFileSearcher gestiona archivos Markdown con File Search
type MarkdownFileSearcher struct {
	client    *genai.Client
	ctx       context.Context
	storeName string
}

// NewMarkdownFileSearcher crea una nueva instancia
func NewMarkdownFileSearcher(apiKey string) (*MarkdownFileSearcher, error) {
	ctx := context.Background()

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("error creando cliente: %w", err)
	}

	return &MarkdownFileSearcher{
		client: client,
		ctx:    ctx,
	}, nil
}

// CreateOrGetStore crea un nuevo store o devuelve uno existente
func (m *MarkdownFileSearcher) CreateOrGetStore(storeName string) error {
	fmt.Printf("🗄️  Configurando File Search Store: %s\n", storeName)

	// Intentar listar stores existentes para verificar si ya existe
	storesPage, err := m.client.FileSearchStores.List(m.ctx, &genai.ListFileSearchStoresConfig{
		PageSize: 20,
	})
	if err != nil {
		return fmt.Errorf("error listando stores: %w", err)
	}

	// Buscar store existente en todas las páginas
	for {
		for _, store := range storesPage.Items {
			if store.DisplayName == storeName {
				m.storeName = store.Name
				fmt.Printf("✅ Usando store existente: %s\n", store.Name)
				return nil
			}
		}

		// Si no hay más páginas, salir del loop
		if storesPage.NextPageToken == "" {
			break
		}

		// Obtener siguiente página
		storesPage, err = storesPage.Next(m.ctx)
		if err != nil {
			return fmt.Errorf("error obteniendo siguiente página: %w", err)
		}
	}

	// Crear nuevo store si no existe
	store, err := m.client.FileSearchStores.Create(m.ctx, &genai.CreateFileSearchStoreConfig{
		DisplayName: storeName,
	})
	if err != nil {
		return fmt.Errorf("error creando store: %w", err)
	}

	m.storeName = store.Name
	fmt.Printf("✅ Store creado: %s\n", store.Name)
	return nil
}

// findMarkdownFiles busca todos los archivos .md en una carpeta
func (m *MarkdownFileSearcher) findMarkdownFiles(folderPath string) ([]string, error) {
	var mdFiles []string

	err := filepath.Walk(folderPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Verificar si es archivo markdown
		if !info.IsDir() && strings.HasSuffix(strings.ToLower(info.Name()), ".md") {
			mdFiles = append(mdFiles, path)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return mdFiles, nil
}

// UploadMarkdownFile sube un archivo markdown al store
func (m *MarkdownFileSearcher) UploadMarkdownFile(filePath string) error {
	// Obtener nombre del archivo para display
	fileName := filepath.Base(filePath)
	relPath, _ := filepath.Rel(".", filePath)

	fmt.Printf("  📄 Subiendo: %s", relPath)

	// Configurar opciones de upload con metadata
	config := &genai.UploadToFileSearchStoreConfig{
		DisplayName: fileName,
		MIMEType:    "text/markdown",
		CustomMetadata: []*genai.CustomMetadata{
			{
				Key:         "file_type",
				StringValue: "markdown",
			},
			{
				Key:         "file_path",
				StringValue: relPath,
			},
		},
	}

	// Subir archivo
	operation, err := m.client.FileSearchStores.UploadToFileSearchStoreFromPath(
		m.ctx,
		filePath,
		m.storeName,
		config,
	)
	if err != nil {
		return fmt.Errorf("\n    ❌ Error subiendo %s: %w", fileName, err)
	}

	// Esperar a que complete
	dots := 0
	for !operation.Done {
		time.Sleep(1 * time.Second)
		operation, err = m.client.Operations.GetUploadToFileSearchStoreOperation(m.ctx, operation, nil)
		if err != nil {
			return fmt.Errorf("\n    ❌ Error verificando operación: %w", err)
		}
		dots++
		if dots%3 == 0 {
			fmt.Print(".")
		}
	}
	fmt.Println(" ✅")

	return nil
}

// LoadFolder carga todos los archivos markdown de una carpeta
func (m *MarkdownFileSearcher) LoadFolder(folderPath string, replaceDuplicates bool) error {
	fmt.Printf("\n📂 Buscando archivos Markdown en: %s\n", folderPath)

	// Buscar archivos markdown
	mdFiles, err := m.findMarkdownFiles(folderPath)
	if err != nil {
		return fmt.Errorf("error buscando archivos: %w", err)
	}

	if len(mdFiles) == 0 {
		return fmt.Errorf("no se encontraron archivos .md en %s", folderPath)
	}

	fmt.Printf("📊 Encontrados %d archivos Markdown\n", len(mdFiles))

	// Obtener documentos existentes si se quiere reemplazar duplicados
	var existingDocs map[string]string
	if replaceDuplicates {
		fmt.Printf("🔍 Verificando documentos existentes...\n")
		existingDocs, err = m.getExistingDocuments()
		if err != nil {
			return fmt.Errorf("error obteniendo documentos existentes: %w", err)
		}
		fmt.Printf("📋 Documentos existentes: %d\n", len(existingDocs))
	}

	fmt.Println()

	// Subir cada archivo
	successCount := 0
	replacedCount := 0
	failedFiles := []string{}

	for i, file := range mdFiles {
		fileName := filepath.Base(file)
		fmt.Printf("[%d/%d]", i+1, len(mdFiles))

		// Verificar si existe y reemplazar
		if replaceDuplicates {
			if docName, exists := existingDocs[fileName]; exists {
				fmt.Printf("  🔄 Archivo existente, reemplazando: %s\n", fileName)
				fmt.Printf("     🗑️  Eliminando versión antigua... ")
				err := m.DeleteDocument(docName)
				if err != nil {
					fmt.Printf("❌ Error eliminando\n")
					fmt.Printf("    ⚠️  Error: %v\n", err)
					failedFiles = append(failedFiles, file)
					continue
				}
				fmt.Printf("✅\n")
				replacedCount++
			}
		}

		err := m.UploadMarkdownFile(file)
		if err != nil {
			fmt.Printf("    ⚠️  Error: %v\n", err)
			failedFiles = append(failedFiles, file)
		} else {
			successCount++
		}
	}

	// Resumen
	fmt.Printf("\n📈 Resumen de carga:\n")
	fmt.Printf("   ✅ Exitosos: %d\n", successCount)
	if replacedCount > 0 {
		fmt.Printf("   🔄 Reemplazados: %d\n", replacedCount)
	}
	if len(failedFiles) > 0 {
		fmt.Printf("   ❌ Fallidos: %d\n", len(failedFiles))
		for _, f := range failedFiles {
			fmt.Printf("      - %s\n", filepath.Base(f))
		}
	}

	return nil
}

// Query realiza una consulta sobre los documentos
func (m *MarkdownFileSearcher) Query(query string) (string, error) {
	// Configurar el modelo con File Search
	model := "gemini-2.5-flash"

	// System instruction con constraints estrictos
	systemInstruction := `Eres un asistente especializado en responder preguntas basándote ÚNICAMENTE en los documentos disponibles en el File Search Store.

REGLAS ESTRICTAS:
1. Solo responde usando información que se encuentre explícitamente en los documentos del store
2. Si no encuentras información relevante en los documentos, responde: "No encontré información sobre esto en los documentos disponibles."
3. NUNCA inventes, supongas o uses conocimiento externo que no esté en los documentos
4. NUNCA ofrezcas alternativas, sugerencias o información adicional fuera de los documentos
5. Si la información está incompleta en los documentos, indícalo claramente
6. Siempre cita o referencia el documento del cual obtuviste la información cuando sea posible
7. Si tienes dudas sobre si la información está en los documentos, indica que no la encontraste

FORMATO DE CURSOS:
- Cuando encuentres información sobre cursos en los documentos y los recomiendes al usuario, DEBES crear enlaces clickeables
- El formato del enlace es: https://ed.team/cursos/{{slug}}
- Reemplaza {{slug}} con el slug exacto del curso que aparece en los documentos
- Ejemplo: Si el documento menciona un curso con slug "javascript-desde-cero", genera: https://ed.team/cursos/javascript-desde-cero
- Presenta los enlaces en formato Markdown: [Nombre del Curso](https://ed.team/cursos/{{slug}})
- IMPORTANTE: El slug debe ser exactamente como aparece en los documentos, no lo modifiques ni lo inventes
- Si mencionas múltiples cursos, crea un enlace para cada uno

FORMATO DE RESPUESTA:
- Usa Markdown para formatear tus respuestas
- Crea listas con bullets (-) cuando presentes múltiples items
- Usa negritas (**texto**) para resaltar información importante
- Mantén las respuestas organizadas y fáciles de leer

Tu única función es ser un buscador preciso de información en los documentos cargados. No eres un asistente general.`

	config := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{
				{Text: systemInstruction},
			},
		},
		Tools: []*genai.Tool{
			{
				FileSearch: &genai.FileSearch{
					FileSearchStoreNames: []string{m.storeName},
				},
			},
		},
	}

	contents := []*genai.Content{
		{
			Role: "user",
			Parts: []*genai.Part{
				{Text: query},
			},
		},
	}

	result, err := m.client.Models.GenerateContent(
		m.ctx,
		model,
		contents,
		config,
	)
	if err != nil {
		return "", fmt.Errorf("error generando respuesta: %w", err)
	}

	if len(result.Candidates) > 0 && result.Candidates[0].Content != nil {
		var response string
		for _, part := range result.Candidates[0].Content.Parts {
			if part.Text != "" {
				response += part.Text
			}
		}
		return response, nil
	}

	return "", fmt.Errorf("no se recibió respuesta")
}

// InteractiveMode inicia el modo interactivo de consultas
func (m *MarkdownFileSearcher) InteractiveMode() {
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("🤖 MODO DE CONSULTA INTERACTIVA")
	fmt.Println(strings.Repeat("=", 50))
	fmt.Println("Escribe tu pregunta sobre los documentos cargados.")
	fmt.Println("Comandos especiales:")
	fmt.Println("  - 'salir' o 'exit': terminar el programa")
	fmt.Println("  - 'ayuda' o 'help': mostrar esta ayuda")
	fmt.Println("  - 'listar' o 'list': ver documentos cargados")
	fmt.Println("  - 'limpiar' o 'clear': eliminar todos los documentos")
	fmt.Println("  - 'eliminar <nombre>' o 'delete <nombre>': eliminar un documento")
	fmt.Println(strings.Repeat("-", 50))

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("\n❓ Tu pregunta: ")
		scanner.Scan()
		query := strings.TrimSpace(scanner.Text())

		// Comandos especiales
		lowerQuery := strings.ToLower(query)

		switch {
		case lowerQuery == "salir" || lowerQuery == "exit" || lowerQuery == "quit":
			fmt.Println("\n👋 ¡Hasta luego!")
			return

		case lowerQuery == "ayuda" || lowerQuery == "help":
			fmt.Println("\n💡 Puedes hacer preguntas como:")
			fmt.Println("  - ¿De qué tratan los documentos?")
			fmt.Println("  - Resume el contenido principal")
			fmt.Println("  - ¿Qué dice sobre [tema específico]?")
			fmt.Println("  - Encuentra información sobre...")
			fmt.Println("\n📋 Comandos:")
			fmt.Println("  - listar/list: ver todos los documentos cargados")
			fmt.Println("  - limpiar/clear: eliminar todos los documentos")
			fmt.Println("  - eliminar <nombre>/delete <nombre>: eliminar un documento específico")
			continue

		case lowerQuery == "listar" || lowerQuery == "list":
			err := m.ListDocuments()
			if err != nil {
				fmt.Printf("❌ Error: %v\n", err)
			}
			continue

		case lowerQuery == "limpiar" || lowerQuery == "clear":
			fmt.Print("\n⚠️  ¿Estás seguro de que quieres eliminar TODOS los documentos? (s/N): ")
			scanner.Scan()
			confirm := strings.ToLower(strings.TrimSpace(scanner.Text()))
			if confirm == "s" || confirm == "si" || confirm == "yes" || confirm == "y" {
				err := m.ClearAllDocuments()
				if err != nil {
					fmt.Printf("❌ Error: %v\n", err)
				}
			} else {
				fmt.Println("❌ Operación cancelada")
			}
			continue

		case strings.HasPrefix(lowerQuery, "eliminar ") || strings.HasPrefix(lowerQuery, "delete "):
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
				continue
			}

			err := m.DeleteDocumentByDisplayName(fileName)
			if err != nil {
				fmt.Printf("❌ Error: %v\n", err)
			} else {
				fmt.Printf("✅ Documento eliminado exitosamente\n")
			}
			continue

		case query == "":
			continue
		}

		// Procesar consulta
		fmt.Println("\n🔍 Buscando en los documentos...")

		response, err := m.Query(query)
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			continue
		}

		// Mostrar respuesta con formato
		fmt.Println("\n" + strings.Repeat("-", 50))
		fmt.Println("📝 RESPUESTA:")
		fmt.Println(strings.Repeat("-", 50))
		fmt.Println(response)
		fmt.Println(strings.Repeat("-", 50))
	}
}

// ListDocuments lista todos los documentos en el store
func (m *MarkdownFileSearcher) ListDocuments() error {
	fmt.Printf("\n📚 Documentos en el Store: %s\n", m.storeName)
	fmt.Println(strings.Repeat("-", 80))

	// Listar documentos
	docsPage, err := m.client.FileSearchStores.Documents.List(m.ctx, m.storeName, &genai.ListDocumentsConfig{
		PageSize: 20,
	})
	if err != nil {
		return fmt.Errorf("error listando documentos: %w", err)
	}

	totalDocs := 0
	totalSize := int64(0)

	// Iterar por todas las páginas
	for {
		for _, doc := range docsPage.Items {
			totalDocs++
			totalSize += doc.SizeBytes

			fmt.Printf("\n[%d] %s\n", totalDocs, doc.DisplayName)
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

		// Si no hay más páginas, salir
		if docsPage.NextPageToken == "" {
			break
		}

		// Obtener siguiente página
		docsPage, err = docsPage.Next(m.ctx)
		if err != nil {
			return fmt.Errorf("error obteniendo siguiente página: %w", err)
		}
	}

	fmt.Println(strings.Repeat("-", 80))
	fmt.Printf("\n📊 Total: %d documentos | Tamaño total: %.2f MB\n", totalDocs, float64(totalSize)/(1024*1024))

	return nil
}

// DeleteDocument elimina un documento específico del store
func (m *MarkdownFileSearcher) DeleteDocument(docName string) error {
	err := m.client.FileSearchStores.Documents.Delete(m.ctx, docName, nil)
	if err != nil {
		return fmt.Errorf("error eliminando documento: %w", err)
	}
	return nil
}

// ClearAllDocuments elimina todos los documentos del store
func (m *MarkdownFileSearcher) ClearAllDocuments() error {
	fmt.Printf("\n🗑️  Limpiando todos los documentos del store...\n")

	// Listar documentos
	docsPage, err := m.client.FileSearchStores.Documents.List(m.ctx, m.storeName, &genai.ListDocumentsConfig{
		PageSize: 20,
	})
	if err != nil {
		return fmt.Errorf("error listando documentos: %w", err)
	}

	totalDeleted := 0
	failedDocs := []string{}

	// Iterar por todas las páginas y eliminar
	for {
		for _, doc := range docsPage.Items {
			fmt.Printf("  🗑️  Eliminando: %s... ", doc.DisplayName)
			err := m.DeleteDocument(doc.Name)
			if err != nil {
				fmt.Printf("❌ Error\n")
				failedDocs = append(failedDocs, doc.DisplayName)
			} else {
				fmt.Printf("✅\n")
				totalDeleted++
			}
		}

		// Si no hay más páginas, salir
		if docsPage.NextPageToken == "" {
			break
		}

		// Obtener siguiente página
		docsPage, err = docsPage.Next(m.ctx)
		if err != nil {
			return fmt.Errorf("error obteniendo siguiente página: %w", err)
		}
	}

	fmt.Printf("\n📊 Resumen:\n")
	fmt.Printf("   ✅ Eliminados: %d\n", totalDeleted)
	if len(failedDocs) > 0 {
		fmt.Printf("   ❌ Fallidos: %d\n", len(failedDocs))
		for _, f := range failedDocs {
			fmt.Printf("      - %s\n", f)
		}
	}

	return nil
}

// DeleteDocumentByDisplayName elimina un documento por su nombre de visualización
func (m *MarkdownFileSearcher) DeleteDocumentByDisplayName(displayName string) error {
	fmt.Printf("\n🔍 Buscando documento: %s\n", displayName)

	// Listar documentos
	docsPage, err := m.client.FileSearchStores.Documents.List(m.ctx, m.storeName, &genai.ListDocumentsConfig{
		PageSize: 20,
	})
	if err != nil {
		return fmt.Errorf("error listando documentos: %w", err)
	}

	// Buscar el documento
	for {
		for _, doc := range docsPage.Items {
			if doc.DisplayName == displayName {
				fmt.Printf("  📄 Encontrado: %s\n", doc.Name)
				fmt.Printf("  🗑️  Eliminando... ")
				err := m.DeleteDocument(doc.Name)
				if err != nil {
					fmt.Printf("❌\n")
					return err
				}
				fmt.Printf("✅\n")
				return nil
			}
		}

		// Si no hay más páginas, salir
		if docsPage.NextPageToken == "" {
			break
		}

		// Obtener siguiente página
		docsPage, err = docsPage.Next(m.ctx)
		if err != nil {
			return fmt.Errorf("error obteniendo siguiente página: %w", err)
		}
	}

	return fmt.Errorf("documento no encontrado: %s", displayName)
}

// getExistingDocuments obtiene un mapa de documentos existentes por DisplayName
func (m *MarkdownFileSearcher) getExistingDocuments() (map[string]string, error) {
	docs := make(map[string]string) // map[DisplayName]Name

	docsPage, err := m.client.FileSearchStores.Documents.List(m.ctx, m.storeName, &genai.ListDocumentsConfig{
		PageSize: 20,
	})
	if err != nil {
		return nil, fmt.Errorf("error listando documentos: %w", err)
	}

	// Iterar por todas las páginas
	for {
		for _, doc := range docsPage.Items {
			docs[doc.DisplayName] = doc.Name
		}

		if docsPage.NextPageToken == "" {
			break
		}

		docsPage, err = docsPage.Next(m.ctx)
		if err != nil {
			return nil, fmt.Errorf("error obteniendo siguiente página: %w", err)
		}
	}

	return docs, nil
}

// PrintStats muestra estadísticas del store
func (m *MarkdownFileSearcher) PrintStats() {
	fmt.Printf("\n📊 Estadísticas del Store:\n")
	fmt.Printf("   Store ID: %s\n", m.storeName)

	// Podrías agregar más estadísticas aquí si la API lo permite
}

func main() {
	// Configurar flags
	var (
		apiKey            = flag.String("api-key", os.Getenv("GEMINI_API_KEY"), "API Key de Gemini")
		folderPath        = flag.String("folder", "", "Carpeta con archivos Markdown")
		storeName         = flag.String("store-name", "markdown-knowledge-base", "Nombre del File Search Store")
		query             = flag.String("query", "", "Consulta directa (sin modo interactivo)")
		skipUpload        = flag.Bool("skip-upload", false, "Saltar carga de archivos y solo consultar")
		replaceDuplicates = flag.Bool("replace-duplicates", false, "Reemplazar archivos duplicados al subir")
	)
	flag.Parse()

	// Validaciones
	if *apiKey == "" {
		log.Fatal("❌ API Key requerida. Usa -api-key o configura GEMINI_API_KEY")
	}

	if !*skipUpload && *folderPath == "" {
		log.Fatal("❌ Se requiere -folder con la ruta a la carpeta de archivos Markdown")
	}

	// Banner inicial
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("🚀 GEMINI FILE SEARCH - MARKDOWN LOADER")
	fmt.Println(strings.Repeat("=", 50))

	// Crear instancia
	searcher, err := NewMarkdownFileSearcher(*apiKey)
	if err != nil {
		log.Fatal("❌ Error inicializando: ", err)
	}

	// Crear o obtener store
	err = searcher.CreateOrGetStore(*storeName)
	if err != nil {
		log.Fatal("❌ Error con el store: ", err)
	}

	// Cargar archivos si no se omite
	if !*skipUpload {
		err = searcher.LoadFolder(*folderPath, *replaceDuplicates)
		if err != nil {
			log.Fatal("❌ Error cargando archivos: ", err)
		}
	}

	// Modo de consulta
	if *query != "" {
		// Consulta directa
		fmt.Printf("\n🔍 Procesando consulta: %s\n", *query)
		response, err := searcher.Query(*query)
		if err != nil {
			log.Fatal("❌ Error en consulta: ", err)
		}
		fmt.Println("\n📝 Respuesta:")
		fmt.Println(response)
	} else {
		// Modo interactivo
		searcher.PrintStats()
		searcher.InteractiveMode()
	}

	fmt.Println("\n✨ Proceso completado")
}
