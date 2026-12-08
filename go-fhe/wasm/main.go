//go:build js && wasm

// Package main is a minimal feasibility probe: can lattigo's BGV compile to
// js/wasm so a BROWSER can produce lattigo-compatible ciphertexts (idea #11)?
// This is the client half that would retire the node-seal bridge.
package main

import (
	"encoding/base64"
	"syscall/js"

	gofhe "bobcoin-go-fhe"
)

// encryptScore(score) -> { ciphertext: base64, error } exposed to JS.
func encryptScore(this js.Value, args []js.Value) any {
	score := uint64(args[0].Int())
	scorer, err := gofhe.NewBlindScorer()
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	ct, err := scorer.EncryptScore(score)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	wire, err := gofhe.MarshalCiphertext(ct)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	return map[string]any{"ciphertext": base64.StdEncoding.EncodeToString(wire), "bytes": len(wire)}
}

func main() {
	js.Global().Set("bobcoinEncryptScore", js.FuncOf(encryptScore))
	<-make(chan struct{}) // keep the module alive for JS calls
}
