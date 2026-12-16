package main

import (
	"bytes"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"dropdock/internal/activity"
	"dropdock/internal/auth"
	"dropdock/internal/config"
	"dropdock/internal/httpapi"
	"dropdock/web"

	"golang.org/x/term"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "init-auth":
		if err := runInitAuth(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "init-auth failed: %v\n", err)
			os.Exit(1)
		}
	case "serve":
		if err := runServe(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "serve failed: %v\n", err)
			os.Exit(1)
		}
	default:
		printUsage()
		os.Exit(2)
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "Usage:")
	fmt.Fprintln(os.Stderr, "  dropdock init-auth --state-dir <abs-path>")
	fmt.Fprintln(os.Stderr, "  dropdock serve --state-dir <abs-path> [--listen 127.0.0.1:8787] [--dev-http]")
}

func defaultStateDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "state", "dropdock")
}

func runInitAuth(args []string) error {
	fs := flag.NewFlagSet("init-auth", flag.ContinueOnError)
	stateDir := fs.String("state-dir", defaultStateDir(), "NVMe service-state directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return fmt.Errorf("interactive terminal required for password input")
	}

	fmt.Fprint(os.Stderr, "Enter new DropDock owner password (min 12 chars): ")
	pw1, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return err
	}
	// Best-effort clear of password byte slices; Go's GC may copy memory before clearing.
	defer clear(pw1)

	fmt.Fprint(os.Stderr, "Confirm DropDock owner password: ")
	pw2, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return err
	}
	defer clear(pw2)

	if !bytes.Equal(pw1, pw2) {
		return fmt.Errorf("passwords do not match")
	}

	if err := auth.InitAuth(*stateDir, pw1, auth.DefaultArgon2Params()); err != nil {
		return err
	}
	if act, err := activity.NewLogger(*stateDir, activity.DefaultMaxFileBytes, activity.DefaultMaxFiles); err == nil {
		_ = act.Log("auth_initialized", "ok", "owner credentials initialized via CLI")
	}
	fmt.Println("Owner credentials initialized.")
	return nil
}

func runServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	stateDir := fs.String("state-dir", defaultStateDir(), "NVMe service-state directory")
	listenAddr := fs.String("listen", config.DefaultListenAddr, "Loopback listen address")
	devHTTP := fs.Bool("dev-http", false, "Local loopback HTTP dev mode (omits Secure cookie flag)")
	allowedOrigins := fs.String("allowed-origin", "", "Comma-separated canonical HTTPS origins (e.g. https://hp.tailnet.ts.net)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg := config.Default(*stateDir)
	cfg.ListenAddr = *listenAddr
	cfg.DevHTTP = *devHTTP
	if strings.TrimSpace(*allowedOrigins) != "" {
		for _, o := range strings.Split(*allowedOrigins, ",") {
			if trimmed := strings.TrimSpace(o); trimmed != "" {
				cfg.AllowedOrigins = append(cfg.AllowedOrigins, trimmed)
			}
		}
	}
	if err := cfg.Validate(); err != nil {
		return err
	}

	act, err := activity.NewLogger(cfg.StateDir, activity.DefaultMaxFileBytes, activity.DefaultMaxFiles)
	if err != nil {
		return err
	}
	_ = act.Log("app_started", "ok", "listening on "+cfg.ListenAddr)

	srv, err := httpapi.NewServer(cfg, auth.NewSessionStore(auth.DefaultSessionTTL), auth.NewRateLimiter(5, 60*time.Second), act, web.Dist)
	if err != nil {
		return err
	}

	// DD-024 only serves short auth/JSON/static-UI requests, so bounded ReadTimeout/WriteTimeout
	// protect against slowloris. When DD-026 adds multi-gigabyte streaming upload/download endpoints,
	// replace global ReadTimeout/WriteTimeout with per-request http.ResponseController progress deadlines.
	httpSrv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           srv,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 << 10, // 64 KiB
	}
	fmt.Printf("DropDock listening on http://%s (mode=%s)\n", cfg.ListenAddr, map[bool]string{true: "dev-http", false: "prod-https"}[cfg.DevHTTP])
	return httpSrv.ListenAndServe()
}
