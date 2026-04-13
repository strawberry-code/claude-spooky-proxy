package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ccavo001/claude-spooky-proxy/internal/calibration"
	"github.com/ccavo001/claude-spooky-proxy/internal/handler"
	"github.com/ccavo001/claude-spooky-proxy/internal/proxy"
	"github.com/ccavo001/claude-spooky-proxy/internal/reader"
)

// Server wires all handlers and manages HTTP lifecycle with graceful shutdown.
type Server struct {
	port        string
	machineName string
	scanner     *reader.Scanner
	limitsStore *calibration.Store
	budgetProxy *proxy.BudgetProxy
}

// New creates a Server. Call Run() to start listening.
func New(port, machineName string, scanner *reader.Scanner, limitsStore *calibration.Store, budgetProxy *proxy.BudgetProxy) *Server {
	return &Server{
		port:        port,
		machineName: machineName,
		scanner:     scanner,
		limitsStore: limitsStore,
		budgetProxy: budgetProxy,
	}
}

// Run starts the HTTP server and blocks until SIGINT/SIGTERM is received.
func (s *Server) Run() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handler.UI)
	mux.HandleFunc("/health", handler.Health)
	mux.Handle("/stats", handler.NewStatsHandler(s.scanner, s.machineName, s.limitsStore))
	mux.Handle("/calibrate", handler.NewCalibrateHandler(s.scanner, s.machineName, s.limitsStore))
	mux.Handle("/budget", handler.NewBudgetHandler(s.limitsStore))
	mux.Handle("/v1/", s.budgetProxy)

	srv := &http.Server{
		Addr:        ":" + s.port,
		Handler:     mux,
		ReadTimeout: 60 * time.Second,
		// WriteTimeout must be 0 for streaming: Claude API SSE responses stay open
		// for the full duration of a complex task (easily >2 min). A non-zero value
		// would cut the connection mid-stream on any long tool-use chain.
		WriteTimeout: 0,
		IdleTimeout:  60 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("spooky-proxy ready on :%s  machine=%s", s.port, s.machineName)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "server: %v\n", err)
			os.Exit(1)
		}
	}()

	<-quit
	log.Println("spooky-proxy: shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(ctx)
}
