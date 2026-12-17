// Command kouak-server runs the Kouak game server.
//
//	kouak-server -addr :7676 -db /var/lib/kouak/kouak.db
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MaxEntz/kouak/internal/server"
	"github.com/MaxEntz/kouak/internal/store"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	addr := flag.String("addr", env("KOUAK_ADDR", ":7676"), "adresse d'écoute (env KOUAK_ADDR)")
	dbPath := flag.String("db", env("KOUAK_DB", "kouak.db"), "fichier SQLite (env KOUAK_DB)")
	motd := flag.String("motd", env("KOUAK_MOTD", ""), "message du jour affiché aux clients (env KOUAK_MOTD)")
	version := flag.Bool("version", false, "affiche la version")
	flag.Parse()

	if *version {
		println(server.BuildVersion)
		return
	}

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	st, err := store.Open(*dbPath)
	if err != nil {
		log.Error("ouverture de la base", "err", err)
		os.Exit(1)
	}
	defer st.Close()

	s := server.New(st, log)
	s.Motd = *motd
	srv := &http.Server{
		Addr:              *addr,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		log.Info("kouak-server démarré", "addr", *addr, "db", *dbPath, "version", server.BuildVersion)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("serveur", "err", err)
			stop()
		}
	}()
	<-ctx.Done()
	log.Info("arrêt en cours…")
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Shutdown(shutdown)
}
