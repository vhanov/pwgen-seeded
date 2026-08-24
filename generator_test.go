package main

import (
	"errors"
	"strings"
	"testing"
)

func TestGenerateIsDeterministic(t *testing.T) {
	cfg := Config{Length: 16, Seed: 3, Count: 4}
	first, err := Generate(cfg)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	second, err := Generate(cfg)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	for i := range first.Passwords {
		if first.Passwords[i] != second.Passwords[i] {
			t.Fatalf("password %d differs: %q vs %q", i, first.Passwords[i], second.Passwords[i])
		}
	}
}

func TestDifferentSeedsDiffer(t *testing.T) {
	a, err := Generate(Config{Length: 20, Seed: 1, Count: 1})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	b, err := Generate(Config{Length: 20, Seed: 2, Count: 1})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if a.Passwords[0] == b.Passwords[0] {
		t.Fatal("seeds 1 and 2 produced the same password")
	}
}

func TestPasswordsStayInsideAlphabet(t *testing.T) {
	result, err := Generate(Config{Length: 32, Seed: 11, Count: 8, Charsets: []string{CharsetDigits}})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	for _, password := range result.Passwords {
		if len(password) != 32 {
			t.Fatalf("unexpected length %d", len(password))
		}
		if strings.Trim(password, alphabetPool[CharsetDigits]) != "" {
			t.Fatalf("password %q escaped the digits alphabet", password)
		}
	}
}

func TestRequireEachKeepsEveryCharset(t *testing.T) {
	result, err := Generate(Config{Length: 6, Seed: 5, Count: 16, RequireEach: true})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	for _, password := range result.Passwords {
		if !strings.ContainsAny(password, alphabetPool[CharsetLower]) ||
			!strings.ContainsAny(password, alphabetPool[CharsetUpper]) ||
			!strings.ContainsAny(password, alphabetPool[CharsetDigits]) {
			t.Fatalf("password %q is missing a charset", password)
		}
	}
}

func TestValidationErrors(t *testing.T) {
	cases := []struct {
		name string
		cfg  Config
		want error
	}{
		{"short length", Config{Length: 2, Count: 1}, ErrLengthRange},
		{"long length", Config{Length: 200, Count: 1}, ErrLengthRange},
		{"zero count", Config{Length: 8, Count: 0}, ErrCountRange},
		{"unknown charset", Config{Length: 8, Count: 1, Charsets: []string{"klingon"}}, ErrUnknownCharset},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Generate(tc.cfg); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestNormalizeCharsetsSortsAndDedupes(t *testing.T) {
	names, err := NormalizeCharsets([]string{"Upper", "digits", "upper"})
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	if joined := strings.Join(names, ","); joined != "digits,upper" {
		t.Fatalf("unexpected names %q", joined)
	}
}
