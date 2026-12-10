// SPDX-License-Identifier: MIT

package lote

// javaRandom é o java.util.Random (gerador congruente linear de 48 bits), para que o lote seja o mesmo do Java
// nota a nota.
type javaRandom struct{ semente int64 }

const (
	multiplicador = 0x5DEECE66D
	mascara48     = (int64(1) << 48) - 1
)

func novoJavaRandom(semente int64) *javaRandom {
	return &javaRandom{semente: (semente ^ multiplicador) & mascara48}
}

func (r *javaRandom) next(bits uint) int32 {
	r.semente = (r.semente*multiplicador + 0xB) & mascara48
	return int32(r.semente >> (48 - bits))
}

// nextInt é o Random.nextInt(bound) do Java, com a rejeição que evita o viés do resto.
func (r *javaRandom) nextInt(limite int32) int32 {
	x := r.next(31)
	m := limite - 1
	if limite&m == 0 {
		return int32((int64(limite) * int64(x)) >> 31)
	}
	for u := x; ; u = r.next(31) {
		x = u % limite
		if u-x+m >= 0 { // no Java o estouro de int deixa a soma negativa
			return x
		}
	}
}

func (r *javaRandom) nextBoolean() bool { return r.next(1) != 0 }

func (r *javaRandom) nextDouble() float64 {
	return float64(int64(r.next(26))<<27+int64(r.next(27))) * (1.0 / (1 << 53))
}
