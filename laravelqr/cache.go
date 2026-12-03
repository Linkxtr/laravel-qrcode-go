package laravelqr

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/cache"

	qrcode "github.com/Linkxtr/laravel-qrcode-go"
)

const defaultLaravelCacheTTL = time.Hour

type cachedQRCode struct {
	Bytes  []byte        `json:"bytes"`
	Format qrcode.Format `json:"format"`
}

// GenerateCached generates a QR code for payload, using Laravel's configured cache
// backend when gen.Config().CacheEnabled is true.
func GenerateCached(ctx context.Context, gen *qrcode.Generator, payload string) (*qrcode.Result, error) {
	if gen == nil {
		gen = qrcode.New()
	}
	if err := gen.Err(); err != nil {
		return nil, err
	}

	cfg := gen.Config()
	if !cfg.CacheEnabled {
		return gen.WithoutCache().Generate(payload)
	}

	key := gen.CacheKey(payload)

	if entry, ok, err := cacheGet(ctx, cfg.CacheStore, key); err != nil {
		return nil, fmt.Errorf("laravelqr: cache get failed: %w", err)
	} else if ok {
		return qrcode.NewResult(entry.Bytes, entry.Format), nil
	}

	res, err := gen.WithoutCache().Generate(payload)
	if err != nil {
		return nil, err
	}

	ttl := defaultLaravelCacheTTL
	if cfg.CacheTTL != nil {
		ttl = *cfg.CacheTTL
	}
	if ttl > 0 {
		entry := cachedQRCode{
			Bytes:  res.Bytes(),
			Format: res.Format(),
		}
		if err := cachePut(ctx, cfg.CacheStore, key, entry, ttl); err != nil {
			return nil, fmt.Errorf("laravelqr: cache put failed: %w", err)
		}
	}
	return res, nil
}

// GenerateDataCached resolves dt and caches its rendered QR code via GenerateCached.
func GenerateDataCached(ctx context.Context, gen *qrcode.Generator, dt qrcode.DataType) (*qrcode.Result, error) {
	if dt == nil {
		return nil, fmt.Errorf("%w: nil DataType provided", qrcode.ErrInvalidDataTypeArgument)
	}
	payload, err := dt.Payload()
	if err != nil {
		return nil, err
	}
	return GenerateCached(ctx, gen, payload)
}

func cacheGet(ctx context.Context, storeName, key string) (cachedQRCode, bool, error) {
	if storeName != "" {
		return cache.Named(ctx, storeName).Get[cachedQRCode](ctx, key)
	}
	return cache.Get[cachedQRCode](ctx, key)
}

func cachePut(ctx context.Context, storeName, key string, entry cachedQRCode, ttl time.Duration) error {
	if storeName != "" {
		return cache.Named(ctx, storeName).Put(ctx, key, entry, ttl)
	}
	return cache.Put(ctx, key, entry, ttl)
}
