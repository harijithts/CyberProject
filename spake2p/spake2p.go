// Package spake2p - Implimentation of kc-Spake2+
// Copyright (c) 2026 Harijith T S. Licensed under CC BY-NC-SA 4.0.
//Email : tsharijith@gmail.com
//original references:
//		• Security analysis of SPAKE2+ by Victor Shoup (https://eprint.iacr.org/2020/313.pdf)
//      • RFC 9383: SPAKE2+, an Augmented Password-Authenticated Key Exchange (PAKE) Protocol
// 		  by T. Taubert,  C. A. Wood (https://www.rfc-editor.org/info/rfc9383/)

package spake2p

import (
	"crypto/hkdf"
	"crypto/rand"
	"crypto/subtle"
	"crypto/sha512"
	"strconv"
	"sync"
	"filippo.io/edwards25519"
	"golang.org/x/crypto/argon2"
)

//please define a scalar pool for the whole system
// var edwardpointpool = sync.Pool{
//     New: func() any {
//         return new(edwards25519.Point)
//     },
// }

type Secrets struct {
	secret0 edwards25519.Scalar
	secret1 edwards25519.Scalar
}
type ServerSecrets struct {
	secret0  edwards25519.Scalar
	verifier edwards25519.Point
}

/* computes public parameter `a` for all sessions*/
func DerivePublicParameter() edwards25519.Point {
	r, err := RandomSecret()
	if err != nil {
		panic(err)
	}

	return *new(edwards25519.Point).ScalarBaseMult(r)
}

/*
Derives two randoms from the intial secret for offline registration
NOTE: Subject to change
*/
func DeriveSecrets(
	password string,
	idProver string,
	idVerifier string,
	salt string,
) Secrets {
	hash := argon2.IDKey(
		[]byte(strconv.Itoa(len(password))+password),
		[]byte(strconv.Itoa(len(idProver))+idProver+strconv.Itoa(len(idVerifier))+idVerifier+salt),
		uint32(3),
		uint32(64*1024),
		4,
		128)

	w0s, err := new(edwards25519.Scalar).SetUniformBytes(hash[:64])
	if err != nil {
		panic(err)
	}
	w1s, err := new(edwards25519.Scalar).SetUniformBytes(hash[64:])
	if err != nil {
		panic(err)
	}
	preSecret := Secrets{secret0: *w0s, secret1: *w1s} //deriving initial secrets w0s and w1s

	// passing password length , password and others with the addition of salt
	//password = len(pw) || pw
	//others = len(idProver) || idProver || len(idVerifier) || idVerifier
	// this much is as per RFC 9383 recommendation however
	// i am also using a salt value storable in server side for this implimentation

	return preSecret
}

func DeriveVerifier(w1s edwards25519.Scalar) edwards25519.Point { // w0 in RFC9383
	return *new(edwards25519.Point).ScalarBaseMult(&w1s)
}

func DeriveServerSecrets(presecrets Secrets) ServerSecrets {
	secrets := ServerSecrets{
		secret0:  presecrets.secret0,
		verifier: DeriveVerifier(presecrets.secret1),
	}
	return secrets
}

func RandomSecret() (*edwards25519.Scalar, error) {
	var wide [64]byte

	if _, err := rand.Read(wide[:]); err != nil {
		return nil, err
	}

	return new(edwards25519.Scalar).SetUniformBytes(wide[:])
}

type ServerSpake2pData struct {
	v  edwards25519.Point
	k  [64]byte
	k1 [64]byte
	k2 [64]byte
}

type ClientSpake2pData struct {
	alpha edwards25519.Scalar
	u     edwards25519.Point
	k1    [64]byte
	k2    [64]byte
}

/*start transaction with known secrets*/
func ClientInitSpake2p(
	edwardpointpool *sync.Pool,
	a *edwards25519.Point,
	secret Secrets,
) *ClientSpake2pData {
	// generate random session secret
	data := new(ClientSpake2pData)
	alpha, err := RandomSecret()
	if err != nil {
		panic(err)
	}
	data.alpha = *alpha
	//preps initial data u to be sent
	gAlpha := edwardpointpool.Get().(*edwards25519.Point).ScalarBaseMult(alpha)
	aPhi0 := edwardpointpool.Get().(*edwards25519.Point).ScalarMult(&secret.secret0, a)
	data.u.Add(gAlpha, aPhi0)
	edwardpointpool.Put(gAlpha)
	edwardpointpool.Put(aPhi0)
	return data
}

/* assuming client data u was recieved process and return the keys*/
func ServerInitSpake2p(
	edwardpointpool *sync.Pool,
	clientU edwards25519.Point,
	secret ServerSecrets,
	a *edwards25519.Point,
	idProver []byte,
	idVerifier []byte,
	salt []byte,
) *ServerSpake2pData {
	// generate random session secret
	data := new(ServerSpake2pData)
	beta, err := RandomSecret()
	if err != nil {
		panic(err)
	}

	// calculate server data v
	data.v.ScalarBaseMult(beta)

	// calculate w

	aPhi0 := edwardpointpool.Get().(*edwards25519.Point).ScalarMult(&secret.secret0, a)
	uByAPhi0 := edwardpointpool.Get().(*edwards25519.Point).Subtract(&clientU, aPhi0)
	w := edwardpointpool.Get().(*edwards25519.Point).ScalarMult(beta, uByAPhi0)
	//calculate d
	d := edwardpointpool.Get().(*edwards25519.Point).ScalarMult(beta, &secret.verifier)
	//calculate keys
	{
		hashable_secret := append(append(append(append(secret.secret0.Bytes(), clientU.Bytes()...), data.v.Bytes()...), w.Bytes()...), d.Bytes()...)
		transcript := []byte(string(salt) + strconv.Itoa(len(idProver)) + string(idProver) + strconv.Itoa(len(idVerifier)) + string(idVerifier))
		hash, err := hkdf.Key(
			sha512.New,
			hashable_secret,
			transcript,
			"spake2+key",
			64,
		)
		if err != nil {
			panic(err)
		}
		copy(data.k[:], hash[:])
		hash, err = hkdf.Key(
			sha512.New,
			hashable_secret,
			transcript,
			"spake2+key1",
			64,
		)
		if err != nil {
			panic(err)
		}
		copy(data.k1[:], hash[:])
		hash, err = hkdf.Key(
			sha512.New,
			hashable_secret,
			transcript,
			"spake2+key2",
			64,
		)
		if err != nil {
			panic(err)
		}
		copy(data.k2[:], hash[:])
	}
	edwardpointpool.Put(aPhi0)
	edwardpointpool.Put(uByAPhi0)
	edwardpointpool.Put(w)
	edwardpointpool.Put(d)
	return data
}

/* confirm k1 and return k2 to confirm*/
func ClientValidateK1(
	edwardpointpool *sync.Pool,
	Serverv edwards25519.Point,
	k1 [64]byte,
	data *ClientSpake2pData,
	secret *Secrets,
	idProver []byte,
	idVerifier []byte,
	salt []byte,
) (*ClientSpake2pData, bool) {
	w := edwardpointpool.Get().(*edwards25519.Point).ScalarMult(&data.alpha, &Serverv)
	d := edwardpointpool.Get().(*edwards25519.Point).ScalarMult(&secret.secret1, &Serverv)
	defer edwardpointpool.Put(w)
	defer edwardpointpool.Put(d)
	{
		hashable_secret := append(append(append(append(secret.secret0.Bytes(), data.u.Bytes()...), Serverv.Bytes()...), w.Bytes()...), d.Bytes()...)
		transcript := []byte(string(salt) + strconv.Itoa(len(idProver)) + string(idProver) + strconv.Itoa(len(idVerifier)) + string(idVerifier))

		hash, err := hkdf.Key(
			sha512.New,
			hashable_secret,
			transcript,
			"spake2+key1",
			64,
		)
		if err != nil {
			panic(err)
		}
		copy(data.k1[:], hash[:])
		if subtle.ConstantTimeCompare(k1[:],data.k1[:])==1 {

			hash, err = hkdf.Key(
				sha512.New,
				hashable_secret,
				transcript,
				"spake2+key2",
				64,
			)
			if err != nil {
				panic(err)
			}
			copy(data.k2[:], hash[:])
			return data, true
		} else {
			return nil, false
		}
	}

}

func ServerValidateK2(k2 [64]byte, data *ServerSpake2pData) bool {
	return subtle.ConstantTimeCompare(k2[:],data.k2[:])==1
	

}
