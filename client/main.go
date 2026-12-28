//go:build js && wasm

package main

import (
	p "demo/spake2p"
	"encoding/base64"
	"filippo.io/edwards25519"
	"sync"
	"syscall/js"
)

var pool = sync.Pool{New: func() any { return new(edwards25519.Point) }}
var state *p.ClientSpake2pData
var secrets p.Secrets
var name, salt string

const server = "relay.local"

func exchange(_ js.Value, args []js.Value) any {
	enc := base64.StdEncoding
	op := args[0].String()
	if op == "confirm" {
		v, _ := enc.DecodeString(args[1].String())
		k, _ := enc.DecodeString(args[2].String())
		point, err := p.Point(v)
		if err != nil || len(k) != 64 || state == nil {
			return nil
		}
		result, ok := p.ClientValidateK1(&pool, *point, [64]byte(k), state, &secrets, []byte(name), []byte(server), []byte(salt))
		state = nil
		if !ok {
			return nil
		}
		return enc.EncodeToString(result.K2())
	}
	name = args[1].String()
	salt = args[3].String()
	secrets = p.DeriveSecrets(args[2].String(), name, server, salt)
	if op == "register" {
		return enc.EncodeToString(p.DeriveServerSecrets(secrets).Record())
	}
	raw, _ := enc.DecodeString(args[4].String())
	a, err := p.Point(raw)
	if err != nil {
		return nil
	}
	state = p.ClientInitSpake2p(&pool, a, secrets)
	return enc.EncodeToString(state.U())
}
func main() { js.Global().Set("exchange", js.FuncOf(exchange)); select {} }
