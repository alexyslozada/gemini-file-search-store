package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"gemini-markdown-search/internal/ui"
	"gemini-markdown-search/pkg/config"
	"gemini-markdown-search/pkg/searcher"
)

func main() {
	if err := run(); err != nil {
		slog.Error("Error fatal", "error", err)
		os.Exit(1)
	}
}

func run() error {
	// Cargar configuración
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("error cargando configuración: %w", err)
	}

	// Configurar logger estructurado
	logHandler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.GetLogLevel(),
	})
	logger := slog.New(logHandler)
	slog.SetDefault(logger)

	// Crear contexto con cancelación por señales
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Manejar señales para graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		sig := <-sigChan
		logger.Info("Señal recibida, iniciando shutdown", "signal", sig)
		cancel()
	}()

	// Banner inicial
	printBanner()

	// Crear instancia del searcher
	logger.Info("Inicializando Gemini File Search")
	search, err := searcher.New(ctx, cfg.APIKey, logger)
	if err != nil {
		return fmt.Errorf("error inicializando searcher: %w", err)
	}
	defer search.Close()

	// Crear o obtener store
	if err := search.CreateOrGetStore(ctx, cfg.StoreName); err != nil {
		return fmt.Errorf("error con el store: %w", err)
	}

	// Cargar archivos si no se omite
	if !cfg.SkipUpload {
		if err := search.LoadFolder(ctx, cfg.FolderPath, cfg.ReplaceDuplicates); err != nil {
			// Check if it was a context cancellation
			if ctx.Err() != nil {
				return fmt.Errorf("carga cancelada: %w", ctx.Err())
			}
			return fmt.Errorf("error cargando archivos: %w", err)
		}
	}

	// Modo de consulta
	if cfg.Query != "" {
		// Consulta directa
		return handleDirectQuery(ctx, search, cfg.Query, logger)
	}

	// Modo interactivo
	ui.PrintStats(search.GetStoreName())
	interactive := ui.NewInteractive(search, logger)
	if err := interactive.Run(ctx); err != nil {
		if ctx.Err() != nil {
			logger.Info("Sesión interactiva cancelada")
			return nil
		}
		return fmt.Errorf("error en modo interactivo: %w", err)
	}

	fmt.Println("\n✨ Proceso completado")
	return nil
}

func handleDirectQuery(ctx context.Context, search *searcher.MarkdownFileSearcher, query string, logger *slog.Logger) error {
	fmt.Printf("\n🔍 Procesando consulta: %s\n", query)

	response, err := search.Query(ctx, query)
	if err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("consulta cancelada: %w", ctx.Err())
		}
		return fmt.Errorf("error en consulta: %w", err)
	}

	fmt.Println("\n📝 Respuesta:")
	fmt.Println(response)
	return nil
}

func printBanner() {
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("🚀 GEMINI FILE SEARCH - MARKDOWN LOADER")
	fmt.Println(strings.Repeat("=", 50))
}
