package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const usageText = `pwgen prints reproducible passwords from a seed.

Usage:
  pwgen --length 20 --seed 3 [--count 2] [--charset lower --charset digits]

Flags:
  --length int      password length, 4 to 128 (default 20)
  --seed int        integer seed for the stream (default 0)
  --count int       how many passwords, 1 to 64 (default 1)
  --charset name    lower, upper, digits or symbols; repeatable
  --require-each    keep at least one character per charset
  --json            print a JSON document instead of plain lines
`

// stringList collects repeatable and comma separated flag values.
type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }

func (s *stringList) Set(value string) error {
	for _, part := range strings.Split(value, ",") {
		if part = strings.TrimSpace(part); part != "" {
			*s = append(*s, part)
		}
	}
	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "pwgen:", err)
		os.Exit(2)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("pwgen", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var charsets stringList
	length := fs.Int("length", 20, "password length")
	seed := fs.Int64("seed", 0, "seed for the stream")
	count := fs.Int("count", 1, "number of passwords")
	requireEach := fs.Bool("require-each", false, "one character per charset")
	asJSON := fs.Bool("json", false, "emit a JSON document")
	fs.Var(&charsets, "charset", "charset name, repeatable")
	fs.Usage = func() { fmt.Fprint(stderr, usageText) }
	if err := fs.Parse(args); err != nil {
		return err
	}
	result, err := Generate(Config{
		Length:      *length,
		Seed:        *seed,
		Count:       *count,
		Charsets:    charsets,
		RequireEach: *requireEach,
	})
	if err != nil {
		return err
	}
	if *asJSON {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(result)
	}
	for _, password := range result.Passwords {
		fmt.Fprintln(stdout, password)
	}
	return nil
}
