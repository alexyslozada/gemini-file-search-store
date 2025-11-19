.PHONY: build test clean run install help

# Variables
BINARY_NAME=gemini-markdown-search
CMD_PATH=./cmd/gemini-search
GO=go
GOFLAGS=-v

help: ## Mostrar ayuda
	@echo "Comandos disponibles:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

build: ## Compilar el binario
	@echo "🔨 Compilando $(BINARY_NAME)..."
	$(GO) build $(GOFLAGS) -o $(BINARY_NAME) $(CMD_PATH)
	@echo "✅ Binario creado: $(BINARY_NAME)"

test: ## Ejecutar tests
	@echo "🧪 Ejecutando tests..."
	$(GO) test -v ./...
	@echo "✅ Tests completados"

test-cover: ## Ejecutar tests con cobertura
	@echo "🧪 Ejecutando tests con cobertura..."
	$(GO) test -cover ./...

test-race: ## Ejecutar tests con detector de race conditions
	@echo "🧪 Ejecutando tests con race detector..."
	$(GO) test -race ./...

bench: ## Ejecutar benchmarks
	@echo "⚡ Ejecutando benchmarks..."
	$(GO) test -bench=. -benchmem ./...

vet: ## Ejecutar go vet
	@echo "🔍 Ejecutando go vet..."
	$(GO) vet ./...
	@echo "✅ Go vet OK"

lint: vet ## Ejecutar linters (go vet)
	@echo "✅ Linting completado"

clean: ## Limpiar archivos generados
	@echo "🧹 Limpiando..."
	rm -f $(BINARY_NAME)
	$(GO) clean
	@echo "✅ Limpieza completada"

run: build ## Compilar y ejecutar (requiere GEMINI_API_KEY)
	@echo "🚀 Ejecutando $(BINARY_NAME)..."
	./$(BINARY_NAME) -skip-upload

install: ## Instalar el binario globalmente
	@echo "📦 Instalando $(BINARY_NAME)..."
	$(GO) install $(CMD_PATH)
	@echo "✅ Instalado en $(GOPATH)/bin/$(BINARY_NAME)"

deps: ## Descargar dependencias
	@echo "📥 Descargando dependencias..."
	$(GO) mod download
	@echo "✅ Dependencias descargadas"

tidy: ## Limpiar dependencias
	@echo "🧹 Limpiando dependencias..."
	$(GO) mod tidy
	@echo "✅ Dependencias limpiadas"

fmt: ## Formatear código
	@echo "💅 Formateando código..."
	$(GO) fmt ./...
	@echo "✅ Código formateado"

all: clean fmt vet test build ## Ejecutar todo: clean, fmt, vet, test, build
	@echo "✅ Todo completado"

dev: ## Modo desarrollo (sin build, ejecuta directamente)
	@echo "🚀 Ejecutando en modo desarrollo..."
	$(GO) run $(CMD_PATH) -skip-upload

check: fmt vet test ## Verificar código (fmt, vet, test)
	@echo "✅ Verificaciones completadas"
