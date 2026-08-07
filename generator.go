package main

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"strings"
)

// Charset names accepted on the command line and inside JSON documents.
const (
	CharsetLower   = "lower"
	CharsetUpper   = "upper"
	CharsetDigits  = "digits"
	CharsetSymbols = "symbols"
)

// Bounds enforced for every generation request.
const (
	MinLength = 4
	MaxLength = 128
	MaxCount  = 64
)

var alphabetPool = map[string]string{
	CharsetLower:   "abcdefghijklmnopqrstuvwxyz",
	CharsetUpper:   "ABCDEFGHIJKLMNOPQRSTUVWXYZ",
	CharsetDigits:  "0123456789",
	CharsetSymbols: "!@#$%^&*()-_=+[]{};:,.?",
}

var defaultCharsets = []string{CharsetLower, CharsetUpper, CharsetDigits}

var (
	ErrLengthRange    = errors.New("length out of range")
	ErrCountRange     = errors.New("count out of range")
	ErrUnknownCharset = errors.New("unknown charset")
	ErrEmptyAlphabet  = errors.New("empty alphabet")
)

// Config is one deterministic generation request.
type Config struct {
	Length      int      `json:"length"`
	Seed        int64    `json:"seed"`
	Count       int      `json:"count"`
	Charsets    []string `json:"charsets"`
	RequireEach bool     `json:"require_each"`
}

// Result mirrors Config and adds the joined alphabet plus the passwords.
type Result struct {
	Length    int      `json:"length"`
	Seed      int64    `json:"seed"`
	Count     int      `json:"count"`
	Charsets  []string `json:"charsets"`
	Alphabet  string   `json:"alphabet"`
	Passwords []string `json:"passwords"`
}

// NormalizeCharsets trims, lowercases, dedupes and sorts charset names.
func NormalizeCharsets(names []string) ([]string, error) {
	if len(names) == 0 {
		names = defaultCharsets
	}
	seen := make(map[string]bool, len(names))
	out := make([]string, 0, len(names))
	for _, raw := range names {
		key := strings.ToLower(strings.TrimSpace(raw))
		if key == "" {
			continue
		}
		if _, ok := alphabetPool[key]; !ok {
			return nil, fmt.Errorf("%w: %q", ErrUnknownCharset, key)
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, key)
	}
	if len(out) == 0 {
		return nil, ErrEmptyAlphabet
	}
	sort.Strings(out)
	return out, nil
}

// Alphabet joins the selected charsets in the order they are given.
func Alphabet(names []string) string {
	var b strings.Builder
	for _, name := range names {
		b.WriteString(alphabetPool[name])
	}
	return b.String()
}

// DeriveSeed hashes the user seed so neighbouring values produce unrelated streams.
func DeriveSeed(seed int64) uint64 {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], uint64(seed))
	sum := sha256.Sum256(buf[:])
	return binary.BigEndian.Uint64(sum[:8])
}

// Generate validates cfg and returns cfg.Count deterministic passwords.
func Generate(cfg Config) (Result, error) {
	if cfg.Length < MinLength || cfg.Length > MaxLength {
		return Result{}, fmt.Errorf("%w: %d", ErrLengthRange, cfg.Length)
	}
	if cfg.Count < 1 || cfg.Count > MaxCount {
		return Result{}, fmt.Errorf("%w: %d", ErrCountRange, cfg.Count)
	}
	names, err := NormalizeCharsets(cfg.Charsets)
	if err != nil {
		return Result{}, err
	}
	if cfg.RequireEach && cfg.Length < len(names) {
		return Result{}, fmt.Errorf("%w: %d is shorter than the %d charsets", ErrLengthRange, cfg.Length, len(names))
	}
	alphabet := Alphabet(names)
	rng := rand.New(rand.NewSource(int64(DeriveSeed(cfg.Seed))))
	passwords := make([]string, 0, cfg.Count)
	for i := 0; i < cfg.Count; i++ {
		passwords = append(passwords, buildPassword(rng, alphabet, names, cfg))
	}
	return Result{
		Length:    cfg.Length,
		Seed:      cfg.Seed,
		Count:     cfg.Count,
		Charsets:  names,
		Alphabet:  alphabet,
		Passwords: passwords,
	}, nil
}

// buildPassword draws cfg.Length characters and optionally seeds each charset once.
func buildPassword(rng *rand.Rand, alphabet string, names []string, cfg Config) string {
	chars := make([]byte, cfg.Length)
	for i := range chars {
		chars[i] = alphabet[rng.Intn(len(alphabet))]
	}
	if !cfg.RequireEach {
		return string(chars)
	}
	for i, name := range names {
		pool := alphabetPool[name]
		chars[i] = pool[rng.Intn(len(pool))]
	}
	rng.Shuffle(len(chars), func(i, j int) { chars[i], chars[j] = chars[j], chars[i] })
	return string(chars)
}
