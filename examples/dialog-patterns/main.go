package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/livetemplate/livetemplate"
)

var validate = validator.New()

type DialogController struct{}

type DialogState struct {
	Items []Item
}

type Item struct {
	ID    string
	Title string
}

type AddInput struct {
	Title string `json:"title" validate:"required,min=3"`
}

func (c *DialogController) Mount(state DialogState, ctx *livetemplate.Context) (DialogState, error) {
	if len(state.Items) == 0 {
		state.Items = []Item{
			{ID: "1", Title: "Learn LiveTemplate"},
			{ID: "2", Title: "Build a dialog example"},
			{ID: "3", Title: "Write E2E tests"},
		}
	}
	return state, nil
}

func (c *DialogController) Add(state DialogState, ctx *livetemplate.Context) (DialogState, error) {
	var input AddInput
	if err := ctx.BindAndValidate(&input, validate); err != nil {
		return state, err
	}
	id := fmt.Sprintf("%d", time.Now().UnixNano())
	state.Items = append(state.Items, Item{ID: id, Title: input.Title})
	return state, nil
}

func (c *DialogController) Delete(state DialogState, ctx *livetemplate.Context) (DialogState, error) {
	id := ctx.GetString("value")
	for i, item := range state.Items {
		if item.ID == id {
			state.Items = append(state.Items[:i], state.Items[i+1:]...)
			break
		}
	}
	return state, nil
}

func main() {
	// New applies the LVT_* variables itself; this app reads the log level
	// and shutdown timeout from them for its own logger and server.
	envConfig, err := livetemplate.LoadEnvConfig()
	if err != nil {
		slog.Error("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	level := envConfig.SlogLevel()

	var handler slog.Handler
	if os.Getenv("ENV") == "production" {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})
	} else {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level})
	}
	slog.SetDefault(slog.New(handler))

	controller := &DialogController{}
	initialState := &DialogState{}

	tmpl := livetemplate.Must(livetemplate.New("dialog-patterns"))

	mux := http.NewServeMux()
	mux.Handle("/", tmpl.Handle(controller, livetemplate.AsState(initialState)))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		slog.Info("Server starting", "url", "http://localhost:"+port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-quit

	shutdownTimeout := envConfig.ShutdownTimeout
	if shutdownTimeout == 0 {
		shutdownTimeout = 30 * time.Second
	}
	// The pages come first, because server.Shutdown does not wait for a WebSocket.
	// A form over HTTP can start until they are closed, so the server has 5 seconds more.
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout+5*time.Second)
	defer cancel()
	pagesCtx, pagesCancel := context.WithTimeout(ctx, shutdownTimeout)
	defer pagesCancel()

	slog.Info("Shutting down...")
	if err := errors.Join(livetemplate.Shutdown(pagesCtx), server.Shutdown(ctx)); err != nil {
		slog.Error("Shutdown error", "error", err)
	}

	slog.Info("Shutdown complete")
}
