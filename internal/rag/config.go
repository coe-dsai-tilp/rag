package rag

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds runtime settings loaded from environment variables.
// Defaults marked assumed in docs/api.md can be tuned later without code changes.
type Config struct {
	Addr            string
	SearchURL       string
	SearchTimeout   time.Duration
	LLMURL          string
	LLMModel        string
	LLMKey          string
	LLMTimeout      time.Duration
	MaxPassages     int
	RateLimit       int
	ClientIPHeader  string
	ProblemBase     string
	ForumBasePath   string
	ShutdownTimeout time.Duration
}

// LoadConfig reads settings from the environment and validates required URLs.
func LoadConfig() (Config, error) {
	cfg := Config{
		Addr:            envOr("ADDR", ":8095"),
		SearchURL:       strings.TrimRight(os.Getenv("SEARCH_URL"), "/"),
		SearchTimeout:   5 * time.Second,
		LLMURL:          strings.TrimSpace(os.Getenv("LLM_URL")),
		LLMModel:        strings.TrimSpace(os.Getenv("LLM_MODEL")),
		LLMKey:          os.Getenv("LLM_KEY"),
		LLMTimeout:      30 * time.Second,
		MaxPassages:     5,
		RateLimit:       30,
		ClientIPHeader:  strings.TrimSpace(os.Getenv("CLIENT_IP_HEADER")),
		ProblemBase:     envOr("PROBLEM_BASE", "https://commons.example/problems/"),
		ForumBasePath:   strings.TrimRight(envOr("FORUM_BASE_PATH", "/forum"), "/"),
		ShutdownTimeout: 10 * time.Second,
	}
	if cfg.SearchURL == "" {
		return Config{}, fmt.Errorf("SEARCH_URL is required")
	}
	if err := checkHTTPURL("SEARCH_URL", cfg.SearchURL); err != nil {
		return Config{}, err
	}
	if cfg.LLMURL != "" {
		if err := checkHTTPURL("LLM_URL", cfg.LLMURL); err != nil {
			return Config{}, err
		}
		if cfg.LLMModel == "" {
			return Config{}, fmt.Errorf("LLM_MODEL is required when LLM_URL is set")
		}
	}
	var err error
	if cfg.SearchTimeout, err = envDuration("SEARCH_TIMEOUT", cfg.SearchTimeout); err != nil {
		return Config{}, err
	}
	if cfg.LLMTimeout, err = envDuration("LLM_TIMEOUT", cfg.LLMTimeout); err != nil {
		return Config{}, err
	}
	if cfg.ShutdownTimeout, err = envDuration("SHUTDOWN_TIMEOUT", cfg.ShutdownTimeout); err != nil {
		return Config{}, err
	}
	if cfg.MaxPassages, err = envInt("MAX_PASSAGES", cfg.MaxPassages, 1, 10); err != nil {
		return Config{}, err
	}
	if cfg.RateLimit, err = envInt("RAG_RATE_LIMIT", cfg.RateLimit, 0, 10000); err != nil {
		return Config{}, err
	}
	if !strings.HasSuffix(cfg.ProblemBase, "/") {
		cfg.ProblemBase += "/"
	}
	return cfg, nil
}

func envOr(name, def string) string {
	if v := strings.TrimSpace(os.Getenv(name)); v != "" {
		return v
	}
	return def
}

func envDuration(name string, def time.Duration) (time.Duration, error) {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		return def, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration", name)
	}
	return d, nil
}

func envInt(name string, def, min, max int) (int, error) {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < min || n > max {
		return 0, fmt.Errorf("%s must be between %d and %d", name, min, max)
	}
	return n, nil
}

func checkHTTPURL(name, raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("%s must be a valid http or https URL", name)
	}
	return nil
}
