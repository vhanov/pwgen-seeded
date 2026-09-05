package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRunPrintsPlainLines(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run([]string{"--length", "12", "--seed", "3", "--count", "2"}, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 passwords, got %d", len(lines))
	}
	for _, line := range lines {
		if len(line) != 12 {
			t.Fatalf("unexpected password length %d", len(line))
		}
	}
}

func TestRunJSONMatchesPlainOutput(t *testing.T) {
	var plain, stderr bytes.Buffer
	if err := run([]string{"--length", "10", "--seed", "9"}, &plain, &stderr); err != nil {
		t.Fatalf("run: %v", err)
	}
	var document bytes.Buffer
	if err := run([]string{"--length", "10", "--seed", "9", "--json"}, &document, &stderr); err != nil {
		t.Fatalf("run: %v", err)
	}
	var result Result
	if err := json.Unmarshal(document.Bytes(), &result); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(result.Passwords) != 1 || result.Passwords[0] != strings.TrimSpace(plain.String()) {
		t.Fatal("json and plain output disagree")
	}
}

func TestRunRejectsShortLength(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run([]string{"--length", "3"}, &stdout, &stderr); err == nil {
		t.Fatal("expected an error for a too short length")
	}
}
