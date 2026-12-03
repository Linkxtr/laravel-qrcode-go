package qrcode

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"hash"
	"math"
	"sync"
	"time"
)

const defaultCacheTTL = 24 * time.Hour

type cacheEntry struct {
	bytes     []byte
	format    Format
	expiresAt time.Time
}

// Cache is a thread-safe in-memory TTL cache for rendered QR codes.
type Cache struct {
	mu      sync.RWMutex
	entries map[string]cacheEntry
}

var globalCache = NewCache()

// NewCache creates an empty thread-safe in-memory QR code cache.
func NewCache() *Cache {
	return &Cache{
		entries: make(map[string]cacheEntry),
	}
}

// GlobalCache returns the process-wide default QR code cache.
func GlobalCache() *Cache { return globalCache }

// CacheKey computes a deterministic SHA-256 cache key for (cfg, payload).
func (c *Cache) CacheKey(cfg Config, payload string) string {
	return computeCacheKey(cfg, payload)
}

// computeCacheKey computes a deterministic SHA-256 key across all visual & payload settings.
func computeCacheKey(cfg Config, payload string) string {
	h := sha256.New()
	hashString(h, payload)
	hashUint32(h, uint32(cfg.Size))
	hashUint32(h, uint32(cfg.Margin))
	hashString(h, cfg.Format.String())
	hashString(h, cfg.ErrorCorrection.String())
	hashString(h, cfg.Style.String())
	hashUint64(h, math.Float64bits(cfg.StyleSize))
	hashString(h, cfg.EyeStyle.String())
	if cfg.InternalEyeStyle != nil {
		hashString(h, cfg.InternalEyeStyle.String())
	} else {
		hashString(h, "none")
	}
	hashColorValue(h, cfg.Color)
	hashColorValue(h, cfg.BackgroundColor)
	hashString(h, cfg.ColorModel.String())

	if cfg.Gradient != nil {
		h.Write([]byte{1})
		hashColorValue(h, cfg.Gradient.Start)
		hashColorValue(h, cfg.Gradient.End)
		hashString(h, cfg.Gradient.GradientType.String())
	} else {
		h.Write([]byte{0})
	}

	for _, eye := range cfg.EyeColors {
		if eye == nil {
			h.Write([]byte{0})
			continue
		}
		h.Write([]byte{1})
		hashColorValue(h, eye.Outer)
		if eye.Inner != nil {
			h.Write([]byte{1})
			hashColorValue(h, *eye.Inner)
		} else {
			h.Write([]byte{0})
		}
	}

	if cfg.Merge != nil {
		h.Write([]byte{1})
		hashUint64(h, uint64(len(cfg.Merge.Data)))
		h.Write(cfg.Merge.Data)
		hashUint64(h, math.Float64bits(cfg.Merge.Percentage))
	} else {
		h.Write([]byte{0})
	}

	return "qrcode_v1_" + hex.EncodeToString(h.Sum(nil))
}

// GetOrRender returns an unexpired cached Result or renders and stores it when CacheEnabled is true.
func (c *Cache) GetOrRender(cfg Config, payload string) (*Result, error) {
	if !cfg.CacheEnabled {
		return renderConfig(cfg, payload)
	}

	key := computeCacheKey(cfg, payload)
	if hit, ok := c.Get(key); ok {
		return hit, nil
	}

	res, err := renderConfig(cfg, payload)
	if err != nil {
		return nil, err
	}

	ttl := defaultCacheTTL
	if cfg.CacheTTL != nil {
		ttl = *cfg.CacheTTL
	}
	if ttl > 0 {
		c.insert(key, res, time.Now().Add(ttl))
	}
	return res, nil
}

// Get returns a cached Result if present and unexpired.
func (c *Cache) Get(key string) (*Result, bool) {
	now := time.Now()
	c.mu.RLock()
	entry, ok := c.entries[key]
	c.mu.RUnlock()
	if !ok || !entry.expiresAt.After(now) {
		return nil, false
	}
	return NewResult(entry.bytes, entry.format), true
}

// Clear removes all cached entries.
func (c *Cache) Clear() {
	c.mu.Lock()
	clear(c.entries)
	c.mu.Unlock()
}

// Len returns the number of stored entries (including not-yet-pruned expired entries).
func (c *Cache) Len() int {
	c.mu.RLock()
	n := len(c.entries)
	c.mu.RUnlock()
	return n
}

// IsEmpty reports whether the cache contains zero entries.
func (c *Cache) IsEmpty() bool { return c.Len() == 0 }

func (c *Cache) insert(key string, res *Result, expiresAt time.Time) {
	now := time.Now()
	c.mu.Lock()
	for k, e := range c.entries {
		if !e.expiresAt.After(now) {
			delete(c.entries, k)
		}
	}
	c.entries[key] = cacheEntry{
		bytes:     bytesCopy(res.content),
		format:    res.format,
		expiresAt: expiresAt,
	}
	c.mu.Unlock()
}

func bytesCopy(b []byte) []byte {
	out := make([]byte, len(b))
	copy(out, b)
	return out
}

func hashString(h hash.Hash, v string) {
	hashUint64(h, uint64(len(v)))
	h.Write([]byte(v))
}

func hashUint32(h hash.Hash, v uint32) {
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], v)
	h.Write(buf[:])
}

func hashUint64(h hash.Hash, v uint64) {
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], v)
	h.Write(buf[:])
}

func hashColorValue(h hash.Hash, cv ColorValue) {
	if cv == nil {
		h.Write([]byte{0, 0, 0, 0, 100})
		return
	}
	switch c := cv.(type) {
	case RGB:
		h.Write([]byte{0, c.R, c.G, c.B, c.A})
	case CMYK:
		h.Write([]byte{1, c.C, c.M, c.Y, c.K, c.A})
	case Gray:
		h.Write([]byte{2, c.Value, c.A})
	default:
		rgb := cv.ToRGB()
		h.Write([]byte{0, rgb.R, rgb.G, rgb.B, rgb.A})
	}
}
