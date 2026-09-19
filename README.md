# pwgen-seeded

Deterministic password generator built on the Go standard library. The same
length, charset set and seed always produce the same passwords, so a run can be
reproduced on any machine with a matching Go release.

## Quick start

go run . --length 20 --seed 3

Sample output:

kt7Qm2vLr9Xw4Zp8Bn6s

## How it works

The seed is hashed with SHA-256 and the first eight bytes of the digest become
the state of a math/rand source. Characters are drawn from the union of the
selected charsets in sorted order, so the order of the flags never changes the
output. Nothing reads the clock, the network or the filesystem.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| --length | 20 | password length, 4 to 128 |
| --seed | 0 | integer seed for the stream |
| --count | 1 | how many passwords, 1 to 64 |
| --charset | lower,upper,digits | repeatable charset name |
| --require-each | false | keep one character per charset |
| --json | false | print a JSON document |

Charset names are lower, upper, digits and symbols. Repeating the flag and
passing a comma separated list behave the same way.

## JSON output

go run . --length 12 --seed 7 --json

The document repeats the request fields, adds the joined alphabet and lists the
passwords:

{
  "length": 12,
  "seed": 7,
  "count": 1,
  "charsets": ["digits", "lower", "upper"],
  "alphabet": "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ",
  "passwords": ["b7Xd2k9Qm4Lp"]
}

## Project layout

main.go      flag parsing, plain and JSON output
generator.go charset tables, seed derivation, password drawing
*_test.go    table driven tests for the helpers above

## Development and tests

go install github.com/vhanov/pwgen-seeded@latest
go vet ./...
go test ./...

## Limits

Output is deterministic rather than cryptographically secure, so treat the tool
as a fixture generator. Seeds are not secrets: identical flags leak identical
passwords, which is exactly what makes the runs comparable.
