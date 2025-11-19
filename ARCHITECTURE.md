# Arquitectura del Proyecto

## Estructura de Directorios

Este proyecto sigue la estructura estándar de proyectos Go, utilizando el patrón `cmd/` para el punto de entrada de la aplicación.

```
gemini-markdown-search/
├── cmd/
│   └── gemini-search/          # Punto de entrada de la aplicación
│       └── main.go
├── pkg/                        # Paquetes públicos reutilizables
│   ├── config/                 # Gestión de configuración
│   │   ├── config.go
│   │   └── config_test.go
│   └── searcher/               # Motor de búsqueda
│       ├── searcher.go
│       └── searcher_test.go
├── internal/                   # Paquetes internos (no exportables)
│   └── ui/                     # Interfaz de usuario
│       ├── interactive.go
│       └── interactive_test.go
├── go.mod
├── go.sum
├── Makefile                    # Comandos de construcción
├── README.md                   # Documentación principal
└── .env.example               # Ejemplo de configuración
```

---

## ¿Por qué usar `cmd/` en lugar de `main.go` en la raíz?

### Ventajas de la Estructura `cmd/`

#### 1. **Escalabilidad**
Permite agregar múltiples binarios en el futuro sin reestructurar:

```
cmd/
├── gemini-search/      # CLI principal
│   └── main.go
├── gemini-server/      # Futuro: servidor HTTP
│   └── main.go
└── gemini-worker/      # Futuro: worker background
    └── main.go
```

#### 2. **Estándar de la Comunidad Go**
Es el patrón recomendado en proyectos Go medianos/grandes:
- Kubernetes
- Prometheus
- Docker
- Hugo
- Terraform

#### 3. **Separación Clara**
- `cmd/` = Puntos de entrada (binarios)
- `pkg/` = Código reutilizable público
- `internal/` = Código interno no exportable

#### 4. **Mejor para Go Modules**
Facilita la instalación desde módulos:
```bash
go install github.com/user/project/cmd/gemini-search@latest
```

---

## Comparación: cmd/ vs main.go en raíz

| Aspecto | `cmd/gemini-search/` | `main.go` (raíz) |
|---------|----------------------|------------------|
| **Escalabilidad** | ✅ Múltiples binarios | ❌ Solo un binario |
| **Estándar Go** | ✅ Patrón recomendado | ⚠️ OK para proyectos simples |
| **Build** | `go build ./cmd/gemini-search/` | `go build .` |
| **Instalación** | `go install ./cmd/gemini-search/` | `go install .` |
| **Complejidad** | Media | Baja |
| **Apropiado para** | Proyectos escalables | CLIs muy simples |

---

## Estructura de Paquetes

### `cmd/gemini-search/`
**Propósito:** Punto de entrada de la aplicación

**Responsabilidades:**
- Inicializar configuración
- Configurar logging
- Manejar señales del sistema
- Orquestar flujo principal
- Manejo de errores de alto nivel

**No debe contener:** Lógica de negocio (debe estar en `pkg/` o `internal/`)

### `pkg/`
**Propósito:** Código reutilizable que puede ser importado por otros proyectos

**Contenido:**
- `config/` - Gestión de configuración y validación
- `searcher/` - Motor de búsqueda con Gemini API

**Principio:** Todo aquí puede ser usado por terceros si publicas tu módulo.

### `internal/`
**Propósito:** Código que NO debe ser importado por otros proyectos

**Contenido:**
- `ui/` - Interfaz interactiva (específica de este CLI)

**Ventaja:** Go prohíbe importar código de `internal/` desde fuera del módulo.

---

## Flujo de Ejecución

```
1. cmd/gemini-search/main.go
   ↓
2. pkg/config - Cargar configuración
   ↓
3. pkg/searcher - Crear cliente Gemini
   ↓
4. pkg/searcher - Crear/obtener store
   ↓
5. pkg/searcher - Cargar archivos (opcional)
   ↓
6. internal/ui - Modo interactivo
   ↓
7. pkg/searcher - Ejecutar queries
```

---

## Decisiones de Diseño

### 1. Context-Aware Operations
Todas las operaciones I/O aceptan `context.Context`:
```go
func (m *MarkdownFileSearcher) LoadFolder(ctx context.Context, ...) error
func (i *Interactive) Run(ctx context.Context) error
```

**Beneficios:**
- Cancelación con Ctrl+C
- Timeouts configurables
- Propagación de deadlines

### 2. Structured Logging
Uso de `log/slog` (Go 1.21+):
```go
logger.Info("Archivo subido", "file", fileName, "size", size)
```

**Beneficios:**
- Campos estructurados
- Niveles configurables
- Mejor para agregación de logs

### 3. Dependency Injection
Logger inyectado en constructores:
```go
func New(ctx context.Context, apiKey string, logger *slog.Logger) (*MarkdownFileSearcher, error)
```

**Beneficios:**
- Testabilidad
- Flexibilidad
- Sin dependencias globales

### 4. Interfaces para Testabilidad
```go
type Searcher interface {
    Query(ctx context.Context, query string) (string, error)
    // ...
}
```

**Beneficios:**
- Fácil crear mocks
- Tests aislados
- Desacoplamiento

---

## Comandos de Construcción

### Usando Go directamente

```bash
# Build
go build -o gemini-markdown-search ./cmd/gemini-search/

# Run
go run ./cmd/gemini-search/ [flags]

# Install
go install ./cmd/gemini-search/

# Test
go test ./...
```

### Usando Make (Recomendado)

```bash
# Build
make build

# Test
make test

# Check (fmt + vet + test)
make check

# All (clean + fmt + vet + test + build)
make all

# Ver todos los comandos
make help
```

---

## Best Practices Aplicadas

### Go Standards
✅ Estructura estándar con `cmd/`, `pkg/`, `internal/`
✅ Módulos Go (`go.mod`)
✅ Tests en archivos `*_test.go`
✅ Interfaces para abstracciones
✅ Error wrapping con `fmt.Errorf`

### Patterns
✅ Context propagation
✅ Dependency injection
✅ Structured logging
✅ Graceful shutdown
✅ Configuration validation

### Testing
✅ Table-driven tests
✅ Test fixtures con `t.TempDir()`
✅ Mock interfaces
✅ Benchmarks

### Documentation
✅ README completo
✅ Comentarios en código
✅ Ejemplos de uso
✅ Documentación de arquitectura

---

## Extensibilidad

### Agregar Nuevo Comando

```bash
# 1. Crear directorio
mkdir -p cmd/nuevo-comando

# 2. Crear main.go
cat > cmd/nuevo-comando/main.go << 'EOF'
package main

import (
    "fmt"
    "gemini-markdown-search/pkg/searcher"
)

func main() {
    fmt.Println("Nuevo comando")
}
EOF

# 3. Build
go build -o nuevo-comando ./cmd/nuevo-comando/
```

### Agregar Nuevo Paquete

```bash
# 1. Crear directorio
mkdir -p pkg/nuevo-paquete

# 2. Crear código y tests
touch pkg/nuevo-paquete/nuevo.go
touch pkg/nuevo-paquete/nuevo_test.go

# 3. Importar desde cmd/
# import "gemini-markdown-search/pkg/nuevo-paquete"
```

---

## Referencias

- [Go Project Layout](https://github.com/golang-standards/project-layout)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Module Reference](https://go.dev/ref/mod)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)

---

**Última actualización:** 2025-01-19
