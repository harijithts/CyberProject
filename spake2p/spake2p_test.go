package spake2p

import (
	"filippo.io/edwards25519"
	"sync"
	"testing"
)

func BenchmarkPasswordDerivation(b *testing.B) {
	passwords := []string{

		"correct horse battery staple",
	}
	idProver := []byte("alice")
	idVerifier := []byte("server")
	salt := []byte("test-salt")

	for _, pw := range passwords {
		b.Run(pw, func(b *testing.B) {
			for b.Loop() {
				DeriveSecrets(
					pw,
					string(idProver),
					string(idVerifier),
					string(salt),
				)
			}
		})
	}
}

func BenchmarkFullHandShake(b *testing.B) {
	pool := &sync.Pool{
		New: func() any {
			return new(edwards25519.Point)
		},
	}
	passwords := []string{
		"correct horse battery staple",
	}
	idProver := []byte("alice")
	idVerifier := []byte("server")
	salt := []byte("test-salt")

	for _, pw := range passwords {
		b.Run(pw, func(b *testing.B) {
			for b.Loop() {

				clientSecrets := DeriveSecrets(
					pw,
					string(idProver),
					string(idVerifier),
					string(salt),
				)

				serverSecrets := DeriveServerSecrets(clientSecrets)

				// System parameter
				a := DerivePublicParameter()

				// Client -> Server
				clientData := ClientInitSpake2p(
					pool,
					&a,
					clientSecrets,
				)

				// Server -> Client
				serverData := ServerInitSpake2p(
					pool,
					clientData.u,
					serverSecrets,
					&a,
					idProver,
					idVerifier,
					salt,
				)

				// Client validates K1
				clientData, ok := ClientValidateK1(
					pool,
					serverData.v,
					serverData.k1,
					clientData,
					&clientSecrets,
					idProver,
					idVerifier,
					salt,
				)
				if !ok {
					panic("error")
				}

			}
		})
	}
}

func TestFullHandshake(t *testing.T) {
	pool := &sync.Pool{
		New: func() any {
			return new(edwards25519.Point)
		},
	}

	password := "correct horse battery staple"
	idProver := []byte("alice")
	idVerifier := []byte("server")
	salt := []byte("test-salt")

	// Registration phase
	clientSecrets := DeriveSecrets(
		password,
		string(idProver),
		string(idVerifier),
		string(salt),
	)

	serverSecrets := DeriveServerSecrets(clientSecrets)

	// System parameter
	a := DerivePublicParameter()

	// Client -> Server
	clientData := ClientInitSpake2p(
		pool,
		&a,
		clientSecrets,
	)

	// Server -> Client
	serverData := ServerInitSpake2p(
		pool,
		clientData.u,
		serverSecrets,
		&a,
		idProver,
		idVerifier,
		salt,
	)

	// Client validates K1
	clientData, ok := ClientValidateK1(
		pool,
		serverData.v,
		serverData.k1,
		clientData,
		&clientSecrets,
		idProver,
		idVerifier,
		salt,
	)

	if !ok {
		t.Fatal("client failed K1 validation")
	}

	// Server validates K2
	if !ServerValidateK2(clientData.k2, serverData) {
		t.Fatal("server failed K2 validation")
	}

	// Verify both sides derived same keys
	if clientData.k1 != serverData.k1 {
		t.Fatal("K1 mismatch")
	}

	if clientData.k2 != serverData.k2 {
		t.Fatal("K2 mismatch")
	}
}

func TestWrongPasswordFails(t *testing.T) {
	pool := &sync.Pool{
		New: func() any {
			return new(edwards25519.Point)
		},
	}

	idProver := []byte("alice")
	idVerifier := []byte("server")
	salt := []byte("test-salt")

	clientSecrets := DeriveSecrets(
		"wrong-password",
		string(idProver),
		string(idVerifier),
		string(salt),
	)

	serverSecrets := DeriveServerSecrets(
		DeriveSecrets(
			"correct-password",
			string(idProver),
			string(idVerifier),
			string(salt),
		),
	)

	a := DerivePublicParameter()

	clientData := ClientInitSpake2p(
		pool,
		&a,
		clientSecrets,
	)

	serverData := ServerInitSpake2p(
		pool,
		clientData.u,
		serverSecrets,
		&a,
		idProver,
		idVerifier,
		salt,
	)

	_, ok := ClientValidateK1(
		pool,
		serverData.v,
		serverData.k1,
		clientData,
		&clientSecrets,
		idProver,
		idVerifier,
		salt,
	)

	if ok {
		t.Fatal("authentication succeeded with wrong password")
	}
}

func TestMalformedU(t *testing.T) {
	pool := &sync.Pool{
		New: func() any {
			return new(edwards25519.Point)
		},
	}

	idProver := []byte("alice")
	idVerifier := []byte("server")
	salt := []byte("test-salt")

	clientSecrets := DeriveSecrets(
		"password",
		string(idProver),
		string(idVerifier),
		string(salt),
	)

	serverSecrets := DeriveServerSecrets(
		clientSecrets,
	)

	a := DerivePublicParameter()

	clientData := ClientInitSpake2p(
		pool,
		&a,
		clientSecrets,
	)
	encoded := clientData.u.Bytes()

	encoded[0] ^= 1

	var badU edwards25519.Point
	_, err := badU.SetBytes(encoded)
	if err != nil {
		panic(err)
	}

	serverData := ServerInitSpake2p(
		pool,
		badU,
		serverSecrets,
		&a,
		idProver,
		idVerifier,
		salt,
	)

	_, ok := ClientValidateK1(
		pool,
		serverData.v,
		serverData.k1,
		clientData,
		&clientSecrets,
		idProver,
		idVerifier,
		salt,
	)

	if ok {
		t.Fatal("authentication succeeded with wrong U")
	}
}

func TestMalformedV(t *testing.T) {
	pool := &sync.Pool{
		New: func() any {
			return new(edwards25519.Point)
		},
	}

	idProver := []byte("alice")
	idVerifier := []byte("server")
	salt := []byte("test-salt")

	clientSecrets := DeriveSecrets(
		"password",
		string(idProver),
		string(idVerifier),
		string(salt),
	)

	serverSecrets := DeriveServerSecrets(
		clientSecrets,
	)

	a := DerivePublicParameter()

	clientData := ClientInitSpake2p(
		pool,
		&a,
		clientSecrets,
	)

	serverData := ServerInitSpake2p(
		pool,
		clientData.u,
		serverSecrets,
		&a,
		idProver,
		idVerifier,
		salt,
	)

	encoded := serverData.v.Bytes()

	encoded[0] ^= 1

	var badV edwards25519.Point
	_, err := badV.SetBytes(encoded)
	if err != nil {
		panic(err)
	}
	_, ok := ClientValidateK1(
		pool,
		badV,
		serverData.k1,
		clientData,
		&clientSecrets,
		idProver,
		idVerifier,
		salt,
	)

	if ok {
		t.Fatal("authentication succeeded with wrong V")
	}
}