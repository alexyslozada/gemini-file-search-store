# Gemini Markdown Search

Una aplicación CLI en Go que utiliza la API de Google Gemini para crear una base de conocimiento consultable desde archivos Markdown. Sube archivos Markdown a un File Search Store de Gemini y proporciona una interfaz de consulta interactiva para hacer preguntas sobre los documentos usando IA.

## Características

- 🚀 **Arquitectura Limpia**: Código organizado en paquetes modulares
- 📦 **File Search Store**: Gestión automática de stores reutilizables
- 🔍 **Búsqueda Inteligente**: Consultas en lenguaje natural sobre tus documentos
- 💬 **Modo Interactivo**: REPL para consultas continuas
- 📝 **Logger Estructurado**: Logging con `slog` (estándar Go 1.21+)
- ⚡ **Contexto con Cancelación**: Soporte para Ctrl+C y graceful shutdown
- ✅ **Tests Unitarios**: Cobertura de tests para componentes principales
- 🔄 **Reemplazo de Duplicados**: Actualización automática de archivos existentes

## Arquitectura

```
gemini-markdown-search/
├── cmd/
│   └── gemini-search/     # Punto de entrada de la aplicación
│       └── main.go
├── pkg/
│   ├── config/            # Gestión de configuración
│   │   ├── config.go
│   │   └── config_test.go
│   └── searcher/          # Lógica principal de búsqueda
│       ├── searcher.go
│       └── searcher_test.go
├── internal/
│   └── ui/                # Interfaz de usuario interactiva
│       ├── interactive.go
│       └── interactive_test.go
├── go.mod
└── CLAUDE.md             # Guía para Claude Code
```

### Componentes Principales

#### 1. **pkg/config** - Configuración
- Gestión centralizada de flags y variables de entorno
- Validación de configuración
- Soporte para diferentes niveles de log

#### 2. **pkg/searcher** - Motor de Búsqueda
- Cliente de Gemini API
- Gestión de File Search Stores
- Carga y procesamiento de archivos Markdown
- Sistema de consultas con IA

#### 3. **internal/ui** - Interfaz de Usuario
- Modo interactivo (REPL)
- Comandos especiales
- Gestión de documentos

## Instalación

```bash
# Clonar el repositorio
git clone <repository-url>
cd gemini-markdown-search

# Instalar dependencias
go mod download

# Compilar
go build -o gemini-markdown-search ./cmd/gemini-search/

# O usar Make (recomendado)
make build

# O instalar globalmente
go install ./cmd/gemini-search/
# O con Make
make install
```

### Comandos Make Disponibles

```bash
make help           # Mostrar todos los comandos disponibles
make build          # Compilar el binario
make test           # Ejecutar tests
make test-cover     # Ejecutar tests con cobertura
make check          # Verificar código (fmt, vet, test)
make clean          # Limpiar archivos generados
make all            # Ejecutar todo: clean, fmt, vet, test, build
```

## Uso

### Variables de Entorno

```bash
export GEMINI_API_KEY="tu_api_key_aquí"
```

### Comandos Básicos

#### Subir archivos y modo interactivo

```bash
./gemini-markdown-search -folder="./docs"
```

#### Subir archivos con reemplazo de duplicados

```bash
./gemini-markdown-search -folder="./docs" -replace-duplicates
```

#### Consulta directa sin modo interactivo

```bash
./gemini-markdown-search -folder="./docs" -query="¿De qué tratan estos documentos?"
```

#### Solo consultar (sin subir archivos)

```bash
./gemini-markdown-search -skip-upload -query="¿Cuál es el tema principal?"
```

#### Especificar API key por flag

```bash
./gemini-markdown-search -api-key="YOUR_KEY" -folder="./docs"
```

#### Configurar nivel de log

```bash
# debug, info, warn, error
./gemini-markdown-search -folder="./docs" -log-level=debug
```

### Flags Disponibles

| Flag | Descripción | Valor por defecto |
|------|-------------|-------------------|
| `-api-key` | API Key de Gemini | `$GEMINI_API_KEY` |
| `-folder` | Carpeta con archivos Markdown | (requerido si no `-skip-upload`) |
| `-store-name` | Nombre del File Search Store | `markdown-knowledge-base` |
| `-query` | Consulta directa (sin modo interactivo) | `""` |
| `-skip-upload` | Saltar carga de archivos | `false` |
| `-replace-duplicates` | Reemplazar archivos duplicados | `false` |
| `-log-level` | Nivel de log (debug/info/warn/error) | `info` |

## Modo Interactivo

Una vez iniciado el modo interactivo, puedes usar los siguientes comandos:

### Comandos Especiales

- `salir` / `exit` / `quit` - Terminar el programa
- `ayuda` / `help` - Mostrar ayuda
- `listar` / `list` - Ver todos los documentos cargados
- `limpiar` / `clear` - Eliminar todos los documentos (con confirmación)
- `eliminar <nombre>` / `delete <nombre>` - Eliminar un documento específico

### Ejemplo de Sesión

```
🤖 MODO DE CONSULTA INTERACTIVA
==================================================
❓ Tu pregunta: ¿De qué tratan los documentos?

🔍 Buscando en los documentos...

📝 RESPUESTA:
--------------------------------------------------
Los documentos tratan sobre...
--------------------------------------------------

❓ Tu pregunta: listar

📚 Documentos en el Store: markdown-knowledge-base
--------------------------------------------------------------------------------
[1] documento1.md
    📄 ID: fileSearchStores/abc123/documents/doc1
    📊 Tamaño: 15.23 KB
    ...

❓ Tu pregunta: salir

👋 ¡Hasta luego!
```

## Testing

```bash
# Ejecutar todos los tests
go test ./...

# Tests con verbose
go test -v ./...

# Tests con cobertura
go test -cover ./...

# Tests de un paquete específico
go test ./pkg/config/
go test ./pkg/searcher/
go test ./internal/ui/
```

## Desarrollo

### Estructura de Paquetes

- **cmd/** - Puntos de entrada de la aplicación
- **pkg/** - Paquetes públicos reutilizables
- **internal/** - Paquetes internos (no exportables)

### Mejores Prácticas Implementadas

1. ✅ **Separación de responsabilidades**: Código organizado en paquetes lógicos
2. ✅ **Manejo de contexto**: Cancelación de operaciones con Ctrl+C
3. ✅ **Logger estructurado**: Uso de `slog` para logging consistente
4. ✅ **Tests unitarios**: Cobertura de funciones críticas
5. ✅ **Validación de errores**: Manejo robusto con `fmt.Errorf` y wrapping
6. ✅ **Interfaces**: Desacoplamiento para mejor testabilidad
7. ✅ **Graceful shutdown**: Manejo de señales del sistema

### Agregar Nuevas Características

1. Agregar lógica en el paquete correspondiente (`pkg/` o `internal/`)
2. Crear tests en archivos `*_test.go`
3. Ejecutar `go test ./...` para verificar
4. Ejecutar `go build ./cmd/gemini-search/` para compilar

## Características Técnicas

### Manejo de Contexto

El código implementa cancelación de contexto para todas las operaciones largas:

```go
// Presiona Ctrl+C para cancelar cualquier operación
ctx, cancel := context.WithCancel(context.Background())
```

### Logger Estructurado

Todos los logs usan `slog` para formato consistente:

```go
logger.Info("Operación exitosa", "count", 10, "duration", duration)
logger.Error("Error en operación", "error", err, "file", filename)
logger.Debug("Información de debug", "details", details)
```

### Interface para Testabilidad

La UI usa una interfaz `Searcher` para facilitar mocking en tests:

```go
type Searcher interface {
    Query(ctx context.Context, query string) (string, error)
    ListDocuments(ctx context.Context) ([]genai.Document, error)
    // ...
}
```

## System Prompt y Comportamiento de IA

El sistema incluye un system prompt estricto que:

- Solo responde basándose en documentos del store
- Nunca usa conocimiento externo
- Genera enlaces automáticos para cursos encontrados (formato: `https://ed.team/cursos/{slug}`)
- Usa Markdown para respuestas formateadas
- Cita fuentes cuando es posible

## Troubleshooting

### Error: API Key requerida
```bash
export GEMINI_API_KEY="tu_api_key"
# o
./gemini-markdown-search -api-key="tu_api_key" -folder="./docs"
```

### Error: No se encontraron archivos .md
Verifica que la carpeta contenga archivos con extensión `.md` o `.MD`

### Cancelar operación en progreso
Presiona `Ctrl+C` en cualquier momento para cancelar de forma segura

### Ver logs detallados
```bash
./gemini-markdown-search -folder="./docs" -log-level=debug
```

## Licencia

[Especificar licencia]

## Contribuir

1. Fork el proyecto
2. Crea una rama para tu feature (`git checkout -b feature/amazing-feature`)
3. Commit tus cambios (`git commit -m 'Add amazing feature'`)
4. Push a la rama (`git push origin feature/amazing-feature`)
5. Abre un Pull Request

## Contacto

[Tu información de contacto]
