package utility

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

type mapFunc[E any] func(E) E

func SlicesMap[S ~[]E, E any](s S, f mapFunc[E]) S {
	result := make(S, len(s))
	for i := range s {
		result[i] = f(s[i])
	}
	return result
}

func SetPtrValue[T any](v T) *T {
	return &v
}

func DerefOrDefault[T any](ptr *T, defaultVal T) T {
	if ptr == nil {
		return defaultVal
	}
	return *ptr
}

func Round2(v float64) float64 {
	return math.Round(v*100) / 100
}

// Find returns the first element matching the predicate
func Find[T any](slice []T, predicate func(T) bool) (T, bool) {
	for _, v := range slice {
		if predicate(v) {
			return v, true
		}
	}
	var zero T
	return zero, false
}

// FindAll returns all elements matching the predicate
func FindAll[T any](slice []T, predicate func(T) bool) []T {
	var result []T
	for _, v := range slice {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

// FindIndex returns the index of the first matching element, or -1
func FindIndex[T any](slice []T, predicate func(T) bool) int {
	for i, v := range slice {
		if predicate(v) {
			return i
		}
	}
	return -1
}

// Contains returns true if any element matches the predicate
func Contains[T any](slice []T, predicate func(T) bool) bool {
	_, found := Find(slice, predicate)
	return found
}

// HasDuplicateBy checks for duplicates based on a key extracted from each element
func HasDuplicateBy[T any, K comparable](slice []T, keyFn func(T) K) bool {
	seen := make(map[K]struct{})
	for _, v := range slice {
		key := keyFn(v)
		if _, exists := seen[key]; exists {
			return true
		}
		seen[key] = struct{}{}
	}
	return false
}

var (
	slugNonAlphanumeric = regexp.MustCompile(`[^a-z0-9\s-]`)
	slugMultipleSpaces  = regexp.MustCompile(`[\s-]+`)
)

// Slugify converts a string to a URL-friendly slug.
// e.g. "Mobile Legends: Bang Bang!" -> "mobile-legends-bang-bang"
func Slugify(s string) string {
	s = strings.ToLower(s)
	s = slugNonAlphanumeric.ReplaceAllString(s, "")
	s = slugMultipleSpaces.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	s = s + fmt.Sprintf("-%d", time.Now().Unix()) // Append timestamp to ensure uniqueness
	return s
}

// Retry runs fn up to maxAttempts times. If fn returns an error, it waits
// baseDelay * attempt before retrying (incremental backoff).
// Returns the last error if all attempts fail.
// The context can be used to cancel retries early.
// GenerateOTP generates a cryptographically secure numeric OTP of the given digit length.
// digits must be between 1 and 10.
func GenerateOTP(digits int) (string, error) {
	if digits < 1 || digits > 10 {
		return "", fmt.Errorf("digits must be between 1 and 10")
	}

	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(digits)), nil)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", fmt.Errorf("failed to generate OTP: %w", err)
	}

	return fmt.Sprintf("%0*s", digits, n.String()), nil
}

// GenerateRandomToken generates a random token by creating a UUID v4
// Returns the hex-encoded hash string (64 characters).
func GenerateRandomToken() (string, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}
	return id.String(), nil
}

// HashToken hashes the given token string using SHA-256 and returns the hex-encoded hash.
func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

/* ------------------------- Retry Systems ------------------------ */

type RetryOption func(*retryConfig)

type retryConfig struct {
	maxDelay    time.Duration
	isRetriable func(error) bool
}

func WithMaxDelay(d time.Duration) RetryOption {
	return func(c *retryConfig) {
		c.maxDelay = d
	}
}

func WithRetriable(fn func(error) bool) RetryOption {
	return func(c *retryConfig) {
		c.isRetriable = fn
	}
}

func Retry(ctx context.Context, maxAttempts int, baseDelay time.Duration, fn func() error, opts ...RetryOption) error {
	cfg := &retryConfig{
		maxDelay: time.Hour, // default
	}
	for _, opt := range opts {
		opt(cfg)
	}

	var err error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		err = fn()
		if err == nil {
			return nil
		}

		if attempt == maxAttempts {
			break
		}

		if cfg.isRetriable != nil && !cfg.isRetriable(err) {
			return err
		}

		wait := min(baseDelay*(1<<(attempt-1)), cfg.maxDelay)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
	return err
}
