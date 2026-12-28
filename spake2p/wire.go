package spake2p

import (
	"bytes"
	"errors"
	"filippo.io/edwards25519"
)

func Point(b []byte) (*edwards25519.Point, error) {
	p, err := new(edwards25519.Point).SetBytes(b)
	if err != nil || !bytes.Equal(p.Bytes(), b) || p.Equal(edwards25519.NewIdentityPoint()) == 1 {
		return nil, errors.New("invalid point")
	}
	// Multiplication by eight followed by its scalar inverse projects onto the prime subgroup.
	eight, _ := new(edwards25519.Scalar).SetCanonicalBytes(append([]byte{8}, make([]byte, 31)...))
	q := new(edwards25519.Point).MultByCofactor(p)
	if q.ScalarMult(eight.Invert(eight), q).Equal(p) != 1 {
		return nil, errors.New("invalid subgroup")
	}
	return p, nil
}
func (s ServerSecrets) Record() []byte { return append(s.secret0.Bytes(), s.verifier.Bytes()...) }
func ParseRecord(b []byte) (ServerSecrets, error) {
	var s ServerSecrets
	if len(b) != 64 {
		return s, errors.New("invalid record")
	}
	if _, err := s.secret0.SetCanonicalBytes(b[:32]); err != nil || s.secret0.Equal(new(edwards25519.Scalar)) == 1 {
		return s, errors.New("invalid scalar")
	}
	p, err := Point(b[32:])
	if err == nil {
		s.verifier = *p
	}
	return s, err
}
func (c *ClientSpake2pData) U() []byte  { return c.u.Bytes() }
func (s *ServerSpake2pData) V() []byte  { return s.v.Bytes() }
func (s *ServerSpake2pData) K1() []byte { return bytes.Clone(s.k1[:]) }
func (c *ClientSpake2pData) K2() []byte { return bytes.Clone(c.k2[:]) }
