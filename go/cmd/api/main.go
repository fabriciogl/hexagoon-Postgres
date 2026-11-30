// Comando api sobe o servidor HTTP do Hexagoon (equivalente a `python main.py`).
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fabriciogl/hexagoon-postgres/go/internal/banco"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/config"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/servidor"
	"github.com/fabriciogl/hexagoon-postgres/go/internal/web"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := executa(log); err != nil {
		log.Error("encerrando", "erro", err)
		os.Exit(1)
	}
}

func executa(log *slog.Logger) error {
	ctx, cancela := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancela()

	cfg, err := config.Carrega()
	if err != nil {
		return err
	}

	pool, err := banco.Conecta(ctx, cfg.DSN())
	if err != nil {
		return err
	}
	defer pool.Close()

	// Equivalente ao evento "startup" -> criar_tabelas().
	if err := banco.CriaTabelas(ctx, pool); err != nil {
		return err
	}
	if err := banco.CargaInicial(ctx, pool, cfg); err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Porta,
		Handler:           servidor.Novo(&web.App{Pool: pool, Cfg: cfg, Log: log}),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()
		desliga, c := context.WithTimeout(context.Background(), 10*time.Second)
		defer c()
		_ = srv.Shutdown(desliga)
	}()

	log.Info("servidor iniciado", "porta", cfg.Porta, "ambiente", cfg.Ambiente)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
