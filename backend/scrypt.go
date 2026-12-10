package main

// scrypt (RFC 7914). golang.org/x/crypto 없이 표준 라이브러리만으로 구현한다.
// Node 의 crypto.scryptSync 와 같은 결과를 낸다 (기존 DB의 비밀번호 해시를 그대로 쓰기 위해).
import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"encoding/binary"
	"math/bits"
)

func salsa208(b *[16]uint32) {
	x := *b
	for i := 0; i < 8; i += 2 {
		x[4] ^= bits.RotateLeft32(x[0]+x[12], 7)
		x[8] ^= bits.RotateLeft32(x[4]+x[0], 9)
		x[12] ^= bits.RotateLeft32(x[8]+x[4], 13)
		x[0] ^= bits.RotateLeft32(x[12]+x[8], 18)
		x[9] ^= bits.RotateLeft32(x[5]+x[1], 7)
		x[13] ^= bits.RotateLeft32(x[9]+x[5], 9)
		x[1] ^= bits.RotateLeft32(x[13]+x[9], 13)
		x[5] ^= bits.RotateLeft32(x[1]+x[13], 18)
		x[14] ^= bits.RotateLeft32(x[10]+x[6], 7)
		x[2] ^= bits.RotateLeft32(x[14]+x[10], 9)
		x[6] ^= bits.RotateLeft32(x[2]+x[14], 13)
		x[10] ^= bits.RotateLeft32(x[6]+x[2], 18)
		x[3] ^= bits.RotateLeft32(x[15]+x[11], 7)
		x[7] ^= bits.RotateLeft32(x[3]+x[15], 9)
		x[11] ^= bits.RotateLeft32(x[7]+x[3], 13)
		x[15] ^= bits.RotateLeft32(x[11]+x[7], 18)
		x[1] ^= bits.RotateLeft32(x[0]+x[3], 7)
		x[2] ^= bits.RotateLeft32(x[1]+x[0], 9)
		x[3] ^= bits.RotateLeft32(x[2]+x[1], 13)
		x[0] ^= bits.RotateLeft32(x[3]+x[2], 18)
		x[6] ^= bits.RotateLeft32(x[5]+x[4], 7)
		x[7] ^= bits.RotateLeft32(x[6]+x[5], 9)
		x[4] ^= bits.RotateLeft32(x[7]+x[6], 13)
		x[5] ^= bits.RotateLeft32(x[4]+x[7], 18)
		x[11] ^= bits.RotateLeft32(x[10]+x[9], 7)
		x[8] ^= bits.RotateLeft32(x[11]+x[10], 9)
		x[9] ^= bits.RotateLeft32(x[8]+x[11], 13)
		x[10] ^= bits.RotateLeft32(x[9]+x[8], 18)
		x[12] ^= bits.RotateLeft32(x[15]+x[14], 7)
		x[13] ^= bits.RotateLeft32(x[12]+x[15], 9)
		x[14] ^= bits.RotateLeft32(x[13]+x[12], 13)
		x[15] ^= bits.RotateLeft32(x[14]+x[13], 18)
	}
	for i := range b {
		b[i] += x[i]
	}
}

// blockMix: B (2r 블록) → Y
func blockMix(b []uint32, y []uint32, r int) {
	var x [16]uint32
	copy(x[:], b[(2*r-1)*16:])
	for i := 0; i < 2*r; i++ {
		for j := 0; j < 16; j++ {
			x[j] ^= b[i*16+j]
		}
		salsa208(&x)
		// 짝수 블록은 앞쪽, 홀수 블록은 뒤쪽
		dst := (i/2)*16 + (i%2)*r*16
		copy(y[dst:dst+16], x[:])
	}
}

func scryptKey(password, salt []byte, N, r, p, keyLen int) []byte {
	blen := 128 * r
	B, _ := pbkdf2.Key(sha256.New, string(password), salt, 1, p*blen)
	words := 32 * r
	X := make([]uint32, words)
	Y := make([]uint32, words)
	V := make([]uint32, words*N)
	for i := 0; i < p; i++ {
		blk := B[i*blen : (i+1)*blen]
		for j := range X {
			X[j] = binary.LittleEndian.Uint32(blk[j*4:])
		}
		for n := 0; n < N; n++ {
			copy(V[n*words:], X)
			blockMix(X, Y, r)
			X, Y = Y, X
		}
		for n := 0; n < N; n++ {
			j := int(X[(2*r-1)*16] & uint32(N-1))
			for k := range X {
				X[k] ^= V[j*words+k]
			}
			blockMix(X, Y, r)
			X, Y = Y, X
		}
		for j := range X {
			binary.LittleEndian.PutUint32(blk[j*4:], X[j])
		}
	}
	out, _ := pbkdf2.Key(sha256.New, string(password), B, 1, keyLen)
	return out
}
