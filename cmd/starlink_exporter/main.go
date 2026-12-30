// Copyright (c) 2024-2025 Joshua Sing <joshua@joshuasing.dev>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

// Package main is a Prometheus Exporter for Starlink Dishy metrics.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	_ "net/http/pprof" //nolint: gosec // pprof is exposed intentionally.
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	versionCollector "github.com/prometheus/client_golang/prometheus/collectors/version"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/prometheus/common/version"
	"github.com/prometheus/exporter-toolkit/web"
	"github.com/spf13/pflag"
	"google.golang.org/grpc/connectivity"

	"github.com/joshuasing/starlink_exporter/internal/exporter"
)

const (
	// defaultListenAddress is the default listen address for the exporter.
	defaultListenAddress = ":9451"

	// shutdownTimeout is how long to wait for in-flight requests to finish
	// when shutting down. Scrapes time out after 1 second, so this is usually
	// enough for a scrape in progress to complete.
	shutdownTimeout = 2 * time.Second
)

var (
	dishAddress   string // Starlink gRPC address
	listenAddress string // Exporter HTTP listen address
)

// legacyFlags are flags that the stdlib flag package accepted with one dash,
// such as -dish. pflag needs two dashes for long flags.
// TODO: remove before v1.0.0.
var legacyFlags = []string{"dish", "listen"}

func run() error {
	slog.Info("Starting Starlink exporter", slog.String("version", version.Info()))
	slog.Info("Build context", slog.String("build_context", version.BuildContext()))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ex, err := exporter.NewExporter(dishAddress)
	if err != nil {
		return fmt.Errorf("create exporter: %w", err)
	}
	defer ex.Close()

	// Prometheus registry
	r := prometheus.NewRegistry()
	r.MustRegister(ex)
	r.MustRegister(versionCollector.NewCollector("starlink_exporter"))

	// Health check handler.
	http.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		connState := ex.ConnState()
		switch connState {
		case connectivity.Ready, connectivity.Idle:
			w.WriteHeader(http.StatusOK)
		case connectivity.Connecting, connectivity.TransientFailure:
			w.WriteHeader(http.StatusServiceUnavailable)
		case connectivity.Shutdown:
			w.WriteHeader(http.StatusInternalServerError)
		}
		_, _ = w.Write([]byte(strings.ToLower(connState.String())))
	})

	// Metrics handler.
	http.Handle("/metrics", promhttp.HandlerFor(r, promhttp.HandlerOpts{}))

	// Landing page.
	landingPage, err := web.NewLandingPage(web.LandingConfig{
		Name:        "Starlink Exporter",
		Description: "A simple Prometheus exporter for Starlink",
		Version:     version.Info(),
		Links: []web.LandingLinks{
			{Address: "/metrics", Text: "Metrics"},
			{Address: "/health", Text: "Health"},
			{Address: "https://github.com/joshuasing/starlink_exporter", Text: "GitHub"},
		},
	})
	if err != nil {
		return fmt.Errorf("create landing page: %w", err)
	}
	http.Handle("/", landingPage)

	srv := &http.Server{
		Addr:         listenAddress,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}
	ln, err := new(net.ListenConfig).Listen(ctx, "tcp", srv.Addr)
	if err != nil {
		return fmt.Errorf("open listener: %w", err)
	}

	// Shut down gracefully when a signal is received.
	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		<-ctx.Done()
		// Restore default signal handling, so a second signal exits immediately.
		stop()

		slog.Info("Shutting down HTTP server",
			slog.Any("reason", context.Cause(ctx)),
			slog.Duration("timeout", shutdownTimeout),
		)
		sctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(sctx); err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				slog.Warn("Timed out waiting for HTTP connections to close",
					slog.Duration("timeout", shutdownTimeout))
				return
			}
			slog.Error("Failed to shut down HTTP server", slog.Any("err", err))
		}
	}()

	slog.Info("HTTP server listening", slog.String("address", srv.Addr))
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("http server exited ungracefully: %w", err)
	}
	<-shutdownDone
	return nil
}

// legacyArgs rewrites legacy flags written with one dash, such as -dish, to
// the two-dash form pflag expects.
// TODO: remove before v1.0.0.
func legacyArgs(args []string) []string {
	out := slices.Clone(args)
	for i, arg := range out {
		if arg == "--" {
			break
		}
		if !strings.HasPrefix(arg, "-") || strings.HasPrefix(arg, "--") {
			continue
		}
		name, _, _ := strings.Cut(arg[1:], "=")
		if slices.Contains(legacyFlags, name) {
			slog.Warn("Flags written with one dash are deprecated, use two dashes instead",
				slog.String("flag", "-"+name), slog.String("use", "--"+name))
			out[i] = "-" + arg
		}
	}
	return out
}

func main() {
	pflag.StringVar(&dishAddress, "dish", exporter.DefaultDishAddress, "Dish address")
	pflag.StringVar(&listenAddress, "listen", defaultListenAddress, "Exporter HTTP listen address")
	_ = pflag.CommandLine.Parse(legacyArgs(os.Args[1:]))

	if err := run(); err != nil {
		slog.Error("Exited with error", slog.Any("err", err))
		os.Exit(1)
	}
}
