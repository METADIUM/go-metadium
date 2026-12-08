// Copyright 2026 The go-ethereum Authors
// This file is part of the go-ethereum library.
//
// The go-ethereum library is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// The go-ethereum library is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with the go-ethereum library. If not, see <http://www.gnu.org/licenses/>.

package vm

import (
	"bytes"
	"crypto/rand"
	"math/big"
	"testing"

	"github.com/consensys/gnark-crypto/ecc"
	bls12381 "github.com/consensys/gnark-crypto/ecc/bls12-381"
	"github.com/consensys/gnark-crypto/ecc/bls12-381/fr"
)

// msmSinglePairScalars returns 32-byte scalars for the single pair tests: the
// edge values, values at and above the group order, and random ones.
func msmSinglePairScalars(t *testing.T) [][]byte {
	t.Helper()
	var (
		order = fr.Modulus()
		max   = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
		out   [][]byte
	)
	for _, v := range []*big.Int{
		big.NewInt(0), big.NewInt(1), big.NewInt(2),
		new(big.Int).Sub(order, big.NewInt(1)), order, new(big.Int).Add(order, big.NewInt(1)), max,
	} {
		out = append(out, v.FillBytes(make([]byte, 32)))
	}
	for i := 0; i < 64; i++ {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			t.Fatal(err)
		}
		out = append(out, b)
	}
	return out
}

// TestBLS12381G1MSMSinglePair checks that the single pair path of the G1 MSM
// precompile returns what the multi-scalar multiplication returns.
func TestBLS12381G1MSMSinglePair(t *testing.T) {
	_, _, g1, _ := bls12381.Generators()
	points := []bls12381.G1Affine{g1, {}}
	for i := int64(2); i < 6; i++ {
		var p bls12381.G1Affine
		p.ScalarMultiplication(&g1, big.NewInt(i*7919))
		points = append(points, p)
	}
	for _, p := range points {
		for _, scalar := range msmSinglePairScalars(t) {
			have, err := (&bls12381G1MultiExp{}).Run(append(encodePointG1(&p), scalar...))
			if err != nil {
				t.Fatalf("scalar %x: %v", scalar, err)
			}
			var (
				s    = *new(fr.Element).SetBytes(scalar)
				want bls12381.G1Affine
			)
			if _, err := want.MultiExp([]bls12381.G1Affine{p}, []fr.Element{s}, ecc.MultiExpConfig{}); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(have, encodePointG1(&want)) {
				t.Fatalf("scalar %x: have %x, want %x", scalar, have, encodePointG1(&want))
			}
		}
	}
}

// TestBLS12381G2MSMSinglePair is the G2 counterpart of TestBLS12381G1MSMSinglePair.
func TestBLS12381G2MSMSinglePair(t *testing.T) {
	_, _, _, g2 := bls12381.Generators()
	points := []bls12381.G2Affine{g2, {}}
	for i := int64(2); i < 6; i++ {
		var p bls12381.G2Affine
		p.ScalarMultiplication(&g2, big.NewInt(i*7919))
		points = append(points, p)
	}
	for _, p := range points {
		for _, scalar := range msmSinglePairScalars(t) {
			have, err := (&bls12381G2MultiExp{}).Run(append(encodePointG2(&p), scalar...))
			if err != nil {
				t.Fatalf("scalar %x: %v", scalar, err)
			}
			var (
				s    = *new(fr.Element).SetBytes(scalar)
				want bls12381.G2Affine
			)
			if _, err := want.MultiExp([]bls12381.G2Affine{p}, []fr.Element{s}, ecc.MultiExpConfig{}); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(have, encodePointG2(&want)) {
				t.Fatalf("scalar %x: have %x, want %x", scalar, have, encodePointG2(&want))
			}
		}
	}
}
