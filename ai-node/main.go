package main

import (
	"bufio"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type agentConfig struct {
	addr     string
	payTo    string
	model    string
	budget   int64
	ttl      time.Duration
	mnemonic string
	index    uint
}

func main() {
	log.Println("yoooo")
	err := loadDotEnvIfExists("ai-node/.env")
	if err != nil {
	}

	baseModel := envOrDefault("HF_MODEL", "")
	mnemonic := envOrDefault("QORE_MNEMONIC", "")
	payTo := envOrDefault("PAY_TO_ADDRESS", "")

	configs := []agentConfig{
		{
			addr:     ":4021",
			payTo:    payTo,
			model:    baseModel,
			budget:   1_000_000,
			ttl:      defaultTTL,
			mnemonic: mnemonic,
			index:    1,
		},
		{
			addr:     ":4022",
			payTo:    payTo,
			model:    envOrDefault("AI_NODE_2_MODEL", baseModel),
			budget:   500_000,
			ttl:      10 * time.Minute,
			mnemonic: mnemonic,
			index:    2,
		},
		{
			addr:     ":4023",
			payTo:    payTo,
			model:    envOrDefault("AI_NODE_3_MODEL", baseModel),
			budget:   500_000,
			ttl:      2 * time.Minute,
			mnemonic: mnemonic,
			index:    3,
		},
	}

	errCh := make(chan error, len(configs))
	log.Println("yoooo")

	for _, cfg := range configs {
		go func(c agentConfig) {
			srv, err := NewSessionServer(
				c.payTo,
				os.Getenv("HF_TOKEN"),
				c.model,
				c.budget,
				c.ttl,
				c.mnemonic,
				c.index,
			)
			if err != nil {
				errCh <- fmt.Errorf("%s init: %w", c.addr, err)
				return
			}

			mux := http.NewServeMux()
			mux.HandleFunc("/cnn", srv.HandleCNN)
			mux.HandleFunc("/sketchycnn", srv.HandleSketchyCNN)
			mux.HandleFunc("/.well-known/agent.json", srv.HandleAgentCard)

			log.Printf("listening on %s (model=%s, budget=%d)\n", c.addr, c.model, c.budget)
			if err := http.ListenAndServe(c.addr, mux); err != nil {
				errCh <- fmt.Errorf("%s serve: %w", c.addr, err)
			}
		}(cfg)
	}

	log.Fatal(<-errCh)
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// loadDotEnvIfExists loads a simple KEY=VALUE .env file. Real environment
// variables take precedence over values in the file.
func loadDotEnvIfExists(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
	return scanner.Err()
}
