// Package laravelqr integrates github.com/Linkxtr/laravel-qrcode-go with
// go.laravel.com (environment configuration, Laravel cache, Artisan-style
// console commands, HTML template helpers, HTTP handlers, and laravel.Package).
package laravelqr

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"

	qrcode "github.com/Linkxtr/laravel-qrcode-go"
)

// LoadConfigFromEnv loads QR code defaults from QRCODE_* environment variables.
// When no *config.Env is provided, it reads from config.ReadEnv(config.Root()).
func LoadConfigFromEnv(envs ...*config.Env) (qrcode.Config, error) {
	var env *config.Env
	if len(envs) > 0 && envs[0] != nil {
		env = envs[0]
	} else {
		env = config.ReadEnv(config.Root())
	}

	cfg := qrcode.DefaultConfig()
	cfg.Format = envValue(env, "QRCODE_FORMAT", cfg.Format, qrcode.ParseFormat)
	cfg.Size = envValue(env, "QRCODE_SIZE", cfg.Size, parsePositiveInt)
	cfg.Margin = envValue(env, "QRCODE_MARGIN", cfg.Margin, parseNonNegativeInt)
	cfg.ErrorCorrection = envValue(env, "QRCODE_ERROR_CORRECTION", cfg.ErrorCorrection, qrcode.ParseErrorCorrectionLevel)
	cfg.CacheEnabled = env.Bool("QRCODE_CACHE_ENABLED", cfg.CacheEnabled)

	if _, ok := env.Lookup("QRCODE_CACHE_TTL"); ok {
		ttl := envValue(env, "QRCODE_CACHE_TTL", time.Duration(0), parseTTLDuration)
		cfg.CacheTTL = &ttl
	}

	if store := strings.TrimSpace(env.String("QRCODE_CACHE_STORE", "")); store != "" {
		cfg.CacheStore = store
	}

	if err := env.Err(); err != nil {
		return cfg, err
	}
	return cfg, nil
}

// NewFromEnv builds a *qrcode.Generator configured from QRCODE_* environment variables.
func NewFromEnv(envs ...*config.Env) (*qrcode.Generator, error) {
	cfg, err := LoadConfigFromEnv(envs...)
	if err != nil {
		return nil, err
	}
	return qrcode.FromConfig(cfg), nil
}

func envValue[T any](env *config.Env, key string, fallback T, parse func(string) (T, error)) T {
	raw, ok := env.Lookup(key)
	if !ok {
		return fallback
	}
	v, err := parse(raw)
	if err == nil {
		return v
	}
	// Delegate to config.Env.Value so invalid settings are aggregated in env.Err().
	return env.Value(key, fallback, func(s string) (T, error) {
		val, parseErr := parse(s)
		if parseErr != nil {
			var zero T
			return zero, errors.New("is invalid: " + parseErr.Error())
		}
		return val, nil
	})
}

func parsePositiveInt(raw string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n <= 0 {
		return 0, errors.New("must be a whole number greater than 0")
	}
	return n, nil
}

func parseNonNegativeInt(raw string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n < 0 {
		return 0, errors.New("must be a non-negative whole number")
	}
	return n, nil
}

func parseTTLDuration(raw string) (time.Duration, error) {
	trimmed := strings.TrimSpace(raw)
	if secs, err := strconv.Atoi(trimmed); err == nil {
		if secs < 0 {
			return 0, errors.New("must be >= 0 seconds")
		}
		return time.Duration(secs) * time.Second, nil
	}
	d, err := time.ParseDuration(trimmed)
	if err != nil || d < 0 {
		return 0, errors.New("must be non-negative seconds or a valid duration")
	}
	return d, nil
}
