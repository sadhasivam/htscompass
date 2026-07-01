package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	nethttp "net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/sadhasivam/htscompass/internal/db"
	htshttp "github.com/sadhasivam/htscompass/internal/http"
	"github.com/sadhasivam/htscompass/internal/hts"
)

const defaultAddr = "localhost:8080"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "import":
		if err := runImport(args); err != nil {
			log.Fatalf("import failed: %v", err)
		}
	case "serve":
		if err := runServe(args); err != nil {
			log.Fatalf("serve failed: %v", err)
		}
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", cmd)
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "htsval - U.S. HTS code validator")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Usage:")
	fmt.Fprintln(os.Stderr, "  htsval import <csv-path> <duckdb-path>")
	fmt.Fprintln(os.Stderr, "  htsval serve  <duckdb-path> [addr]")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Examples:")
	fmt.Fprintln(os.Stderr, "  htsval import ./htsdata.csv ./hts.duckdb")
	fmt.Fprintln(os.Stderr, "  htsval serve ./hts.duckdb")
}

func runImport(args []string) error {
	if len(args) != 2 {
		return errors.New("usage: htsval import <csv-path> <duckdb-path>")
	}
	csvPath, dbPath := args[0], args[1]

	absCSV, err := filepath.Abs(csvPath)
	if err != nil {
		return fmt.Errorf("resolve csv path: %w", err)
	}
	if _, err := os.Stat(absCSV); err != nil {
		return fmt.Errorf("csv file: %w", err)
	}

	conn, err := db.Open(dbPath)
	if err != nil {
		return err
	}
	defer conn.Close()

	log.Printf("importing %s into %s ...", absCSV, dbPath)
	start := time.Now()
	n, err := hts.Import(context.Background(), conn, absCSV)
	if err != nil {
		return err
	}
	log.Printf("imported %d rows in %s", n, time.Since(start).Round(time.Millisecond))
	return nil
}

func runServe(args []string) error {
	if len(args) < 1 {
		return errors.New("usage: htsval serve <duckdb-path> [addr]")
	}
	dbPath := args[0]
	addr := defaultAddr
	if len(args) >= 2 && args[1] != "" {
		addr = args[1]
	}

	if _, err := os.Stat(dbPath); err != nil {
		return fmt.Errorf("duckdb file: %w", err)
	}

	conn, err := db.Open(dbPath)
	if err != nil {
		return err
	}
	defer conn.Close()

	repo := hts.NewRepository(conn)
	svc := hts.NewService(repo)
	server := htshttp.NewServer(svc)

	httpSrv := &nethttp.Server{
		Addr:              addr,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Printf("htsval serving on http://%s", addr)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, nethttp.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		log.Println("shutting down ...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return httpSrv.Shutdown(shutdownCtx)
	}
}
