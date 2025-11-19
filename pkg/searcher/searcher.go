package searcher

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"google.golang.org/genai"
)

// MarkdownFileSearcher gestiona archivos Markdown con File Search
type MarkdownFileSearcher struct {
	client    *genai.Client
	storeName string
	logger    *slog.Logger
}

// New crea una nueva instancia del searcher
func New(ctx context.Context, apiKey string, logger *slog.Logger) (*MarkdownFileSearcher, error) {
	if logger == nil {
		logger = slog.Default()
	}

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("error creando cliente: %w", err)
	}

	return &MarkdownFileSearcher{
		client: client,
		logger: logger,
	}, nil
}

// CreateOrGetStore crea un nuevo store o devuelve uno existente
func (m *MarkdownFileSearcher) CreateOrGetStore(ctx context.Context, storeName string) error {
	m.logger.Info("Configurando File Search Store", "store_name", storeName)

	// Intentar listar stores existentes para verificar si ya existe
	storesPage, err := m.client.FileSearchStores.List(ctx, &genai.ListFileSearchStoresConfig{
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
				m.logger.Info("Usando store existente", "store_id", store.Name)
				return nil
			}
		}

		// Si no hay más páginas, salir del loop
		if storesPage.NextPageToken == "" {
			break
		}

		// Obtener siguiente página
		storesPage, err = storesPage.Next(ctx)
		if err != nil {
			return fmt.Errorf("error obteniendo siguiente página: %w", err)
		}
	}

	// Crear nuevo store si no existe
	store, err := m.client.FileSearchStores.Create(ctx, &genai.CreateFileSearchStoreConfig{
		DisplayName: storeName,
	})
	if err != nil {
		return fmt.Errorf("error creando store: %w", err)
	}

	m.storeName = store.Name
	m.logger.Info("Store creado exitosamente", "store_id", store.Name)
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
func (m *MarkdownFileSearcher) UploadMarkdownFile(ctx context.Context, filePath string) error {
	// Obtener nombre del archivo para display
	fileName := filepath.Base(filePath)
	relPath, _ := filepath.Rel(".", filePath)

	m.logger.Debug("Subiendo archivo", "file", relPath)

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
		ctx,
		filePath,
		m.storeName,
		config,
	)
	if err != nil {
		return fmt.Errorf("error subiendo %s: %w", fileName, err)
	}

	// Esperar a que complete
	for !operation.Done {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(1 * time.Second):
			operation, err = m.client.Operations.GetUploadToFileSearchStoreOperation(ctx, operation, nil)
			if err != nil {
				return fmt.Errorf("error verificando operación: %w", err)
			}
		}
	}

	m.logger.Info("Archivo subido exitosamente", "file", fileName)
	return nil
}

// LoadFolder carga todos los archivos markdown de una carpeta
func (m *MarkdownFileSearcher) LoadFolder(ctx context.Context, folderPath string, replaceDuplicates bool) error {
	m.logger.Info("Buscando archivos Markdown", "folder", folderPath)

	// Buscar archivos markdown
	mdFiles, err := m.findMarkdownFiles(folderPath)
	if err != nil {
		return fmt.Errorf("error buscando archivos: %w", err)
	}

	if len(mdFiles) == 0 {
		return fmt.Errorf("no se encontraron archivos .md en %s", folderPath)
	}

	m.logger.Info("Archivos encontrados", "count", len(mdFiles))

	// Obtener documentos existentes si se quiere reemplazar duplicados
	var existingDocs map[string]string
	if replaceDuplicates {
		m.logger.Debug("Verificando documentos existentes")
		existingDocs, err = m.getExistingDocuments(ctx)
		if err != nil {
			return fmt.Errorf("error obteniendo documentos existentes: %w", err)
		}
		m.logger.Debug("Documentos existentes", "count", len(existingDocs))
	}

	// Subir cada archivo
	successCount := 0
	replacedCount := 0
	var failedFiles []string

	for i, file := range mdFiles {
		// Check context cancellation
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		fileName := filepath.Base(file)
		m.logger.Debug("Procesando archivo", "index", i+1, "total", len(mdFiles), "file", fileName)

		// Verificar si existe y reemplazar
		if replaceDuplicates {
			if docName, exists := existingDocs[fileName]; exists {
				m.logger.Info("Reemplazando archivo existente", "file", fileName)
				if err := m.DeleteDocument(ctx, docName); err != nil {
					m.logger.Error("Error eliminando versión antigua", "file", fileName, "error", err)
					failedFiles = append(failedFiles, file)
					continue
				}
				replacedCount++
			}
		}

		if err := m.UploadMarkdownFile(ctx, file); err != nil {
			m.logger.Error("Error subiendo archivo", "file", fileName, "error", err)
			failedFiles = append(failedFiles, file)
		} else {
			successCount++
		}
	}

	// Resumen
	m.logger.Info("Carga completada",
		"exitosos", successCount,
		"reemplazados", replacedCount,
		"fallidos", len(failedFiles),
	)

	if len(failedFiles) > 0 {
		m.logger.Warn("Archivos fallidos", "files", failedFiles)
	}

	return nil
}

// Query realiza una consulta sobre los documentos
func (m *MarkdownFileSearcher) Query(ctx context.Context, query string) (string, error) {
	m.logger.Debug("Ejecutando consulta", "query", query)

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
		ctx,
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
		m.logger.Debug("Consulta completada", "response_length", len(response))
		return response, nil
	}

	return "", fmt.Errorf("no se recibió respuesta")
}

// ListDocuments lista todos los documentos en el store
func (m *MarkdownFileSearcher) ListDocuments(ctx context.Context) ([]genai.Document, error) {
	m.logger.Debug("Listando documentos")

	// Listar documentos
	docsPage, err := m.client.FileSearchStores.Documents.List(ctx, m.storeName, &genai.ListDocumentsConfig{
		PageSize: 20,
	})
	if err != nil {
		return nil, fmt.Errorf("error listando documentos: %w", err)
	}

	var allDocs []genai.Document

	// Iterar por todas las páginas
	for {
		for _, doc := range docsPage.Items {
			allDocs = append(allDocs, *doc)
		}

		// Si no hay más páginas, salir
		if docsPage.NextPageToken == "" {
			break
		}

		// Check context cancellation
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		// Obtener siguiente página
		docsPage, err = docsPage.Next(ctx)
		if err != nil {
			return nil, fmt.Errorf("error obteniendo siguiente página: %w", err)
		}
	}

	m.logger.Debug("Documentos listados", "count", len(allDocs))
	return allDocs, nil
}

// DeleteDocument elimina un documento específico del store
func (m *MarkdownFileSearcher) DeleteDocument(ctx context.Context, docName string) error {
	m.logger.Debug("Eliminando documento", "doc_name", docName)

	err := m.client.FileSearchStores.Documents.Delete(ctx, docName, nil)
	if err != nil {
		return fmt.Errorf("error eliminando documento: %w", err)
	}

	m.logger.Info("Documento eliminado", "doc_name", docName)
	return nil
}

// ClearAllDocuments elimina todos los documentos del store
func (m *MarkdownFileSearcher) ClearAllDocuments(ctx context.Context) error {
	m.logger.Info("Limpiando todos los documentos del store")

	docs, err := m.ListDocuments(ctx)
	if err != nil {
		return err
	}

	totalDeleted := 0
	var failedDocs []string

	for _, doc := range docs {
		// Check context cancellation
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if err := m.DeleteDocument(ctx, doc.Name); err != nil {
			m.logger.Error("Error eliminando documento", "doc_name", doc.DisplayName, "error", err)
			failedDocs = append(failedDocs, doc.DisplayName)
		} else {
			totalDeleted++
		}
	}

	m.logger.Info("Limpieza completada",
		"eliminados", totalDeleted,
		"fallidos", len(failedDocs),
	)

	return nil
}

// DeleteDocumentByDisplayName elimina un documento por su nombre de visualización
func (m *MarkdownFileSearcher) DeleteDocumentByDisplayName(ctx context.Context, displayName string) error {
	m.logger.Debug("Buscando documento por nombre", "display_name", displayName)

	docs, err := m.ListDocuments(ctx)
	if err != nil {
		return err
	}

	for _, doc := range docs {
		if doc.DisplayName == displayName {
			return m.DeleteDocument(ctx, doc.Name)
		}
	}

	return fmt.Errorf("documento no encontrado: %s", displayName)
}

// getExistingDocuments obtiene un mapa de documentos existentes por DisplayName
func (m *MarkdownFileSearcher) getExistingDocuments(ctx context.Context) (map[string]string, error) {
	docs, err := m.ListDocuments(ctx)
	if err != nil {
		return nil, err
	}

	existingDocs := make(map[string]string, len(docs))
	for _, doc := range docs {
		existingDocs[doc.DisplayName] = doc.Name
	}

	return existingDocs, nil
}

// GetStoreName returns the store name
func (m *MarkdownFileSearcher) GetStoreName() string {
	return m.storeName
}

// Close closes the client connection
func (m *MarkdownFileSearcher) Close() {
	// genai.Client doesn't have a Close method yet, but we keep this for future compatibility
	m.logger.Debug("Cerrando searcher")
}
