// SPDX-License-Identifier: MIT

package decimal

// javaRandom é o java.util.Random (LCG de 48 bits), para que os testes com semente fixa do Java sorteiem os
// mesmos números no Go.
type javaRandom struct{ seed int64 }

const (
	jrMult = 0x5DEECE66D
	jrAdd  = 0xB
	jrMask = (1 << 48) - 1
)

func novoJavaRandom(semente int64) *javaRandom { return &javaRandom{seed: (semente ^ jrMult) & jrMask} }

func (r *javaRandom) next(bits uint) int32 {
	r.seed = (r.seed*jrMult + jrAdd) & jrMask
	return int32(r.seed >> (48 - bits))
}

func (r *javaRandom) nextInt(limite int32) int32 {
	if limite&(-limite) == limite {
		return int32((int64(limite) * int64(r.next(31))) >> 31)
	}
	for {
		bits := r.next(31)
		val := bits % limite
		if bits-val+(limite-1) >= 0 {
			return val
		}
	}
}

func (r *javaRandom) nextLong() int64 {
	return int64(r.next(32))<<32 + int64(r.next(32))
}
