//go:build ignore

// Prints the public half of the update key in SPARKLE_PRIVATE_KEY, the form
// Sparkle reads: base64 of a 32-byte Ed25519 seed.
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"os"
	"strings"
)

func main() {
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(os.Getenv("SPARKLE_PRIVATE_KEY")))
	if err != nil || len(seed) != ed25519.SeedSize {
		fmt.Fprintln(os.Stderr, "SPARKLE_PRIVATE_KEY is not a 32-byte key in base64")
		os.Exit(1)
	}
	fmt.Println(base64.StdEncoding.EncodeToString(ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey)))
}
