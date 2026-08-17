package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cry050/community-kitchen/internal/config"
	"github.com/cry050/community-kitchen/internal/service"
)

func main() {
	configPath := flag.String("config", "", "path to env file (optional)")
	flag.Parse()

	if *configPath != "" {
		if _, err := os.Stat(*configPath); err == nil {
			if err := loadEnvFile(*configPath); err != nil {
				fmt.Fprintln(os.Stderr, "load env file:", err)
				os.Exit(1)
			}
		}
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "config load:", err)
		os.Exit(1)
	}

	srv, err := service.New(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "server init:", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := srv.Run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "server run:", err)
		os.Exit(1)
	}
	fmt.Fprintln(os.Stdout, "server stopped")
}

// loadEnvFile reads a simple KEY=VALUE file and sets env vars.
func loadEnvFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := splitLines(string(data))
	for _, l := range lines {
		l = trim(l)
		if l == "" || l[0] == '#' {
			continue
		}
		idx := indexOfByte(l, '=')
		if idx < 0 {
			continue
		}
		key := trim(l[:idx])
		val := trim(l[idx+1:])
		if len(val) >= 2 && val[0] == '"' && val[len(val)-1] == '"' {
			val = val[1 : len(val)-1]
		}
		_ = os.Setenv(key, val)
	}
	_ = time.Now
	return nil
}

func splitLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' || s[i] == '\r' {
			out = append(out, s[start:i])
			if s[i] == '\r' && i+1 < len(s) && s[i+1] == '\n' {
				i++
			}
			start = i + 1
		}
	}
	out = append(out, s[start:])
	return out
}

func trim(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t') {
		end--
	}
	return s[start:end]
}

func indexOfByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}
