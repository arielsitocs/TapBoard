//go:build windows

package main

// Sonidos de toque para elegir: cortos, limpios y sin rebote.

import (
	"encoding/binary"
	"math"
)

type tapMode struct{ hz, amt, tau float64 }

type tapVoice struct {
	modes               []tapMode // tonos del golpe
	bend, bendTau       float64   // el tono arranca desviado (−0.5 = a la mitad) y llega a su nota
	attack              float64   // segundos hasta el máximo: más largo = más redondo
	noise, noiseTau, lp float64   // roce inicial, pasado por un filtro grave
	dur, gain           float64
}

var (
	tapKeys   = []string{"tecla", "tic", "madera", "grave"}
	tapLabels = []string{"Tecla", "Tic", "Madera", "Grave"}
	clickTake int

	// tecla: click de teclado mecánico silencioso. Manda el roce del contacto, corto
	// y amortiguado; debajo, un cuerpo leve de tonos que no son múltiplos entre sí
	teclaVoice = tapVoice{
		modes:  []tapMode{{327, 0.35, 0.007}, {873, 0.55, 0.0034}, {1640, 0.3, 0.0018}, {2870, 0.1, 0.0009}},
		attack: 0.0005, noise: 1.7, noiseTau: 0.0024, lp: 3300,
		dur: 0.045, gain: 0.25}
	// cambio de página: el mismo click, más grave y un poco más largo
	paginaVoice = tapVoice{
		modes:  []tapMode{{214, 0.5, 0.012}, {561, 0.45, 0.006}, {1130, 0.15, 0.0025}},
		attack: 0.001, noise: 1.2, noiseTau: 0.004, lp: 1900,
		dur: 0.07, gain: 0.23}
	pageWav = paginaVoice.takes()[0]
	// tic: toque seco y discreto, como el teclado de un celular
	ticVoice = tapVoice{
		modes:  []tapMode{{1250, 1, 0.0032}, {2100, 0.35, 0.0018}, {520, 0.45, 0.005}},
		attack: 0.0004, noise: 0.35, noiseTau: 0.0011, lp: 4200,
		dur: 0.03, gain: 0.24}
	// madera: golpecito cálido de marimba apagada
	maderaVoice = tapVoice{
		modes:  []tapMode{{523, 1, 0.02}, {2062, 0.12, 0.004}, {1046, 0.08, 0.009}},
		attack: 0.0012, noise: 0.08, noiseTau: 0.001, lp: 2000,
		dur: 0.1, gain: 0.26}

	tapTakes = [][][]byte{teclaVoice.takes(), ticVoice.takes(), maderaVoice.takes(), {clickWav}}
)

func tapIndex() int { return max(0, indexOf(tapKeys, cfg.Toque)) }

func (v tapVoice) takes() [][]byte {
	var out [][]byte
	for i, k := range []float64{1, 0.988, 1.01, 0.995} {
		out = append(out, wavFile(44100, v.render(k, uint32(i))))
	}
	return out
}

func (v tapVoice) render(pitch float64, take uint32) []byte {
	const rate = 44100
	n := int(rate * v.dur)
	mix := make([]float64, n)
	seed := 97531 + take*7919
	a := 1 - math.Exp(-2*math.Pi*v.lp/rate)
	var l1, l2 float64
	for i := range mix {
		t := float64(i) / rate
		seed = seed*1664525 + 1013904223
		l1 += a * (float64(seed>>16)/32768 - 1 - l1)
		l2 += a * (l1 - l2)
		x := 0.0
		if v.noise > 0 {
			x = l2 * v.noise * math.Exp(-t/v.noiseTau)
		}
		tt := t
		if v.bend != 0 {
			tt += v.bend * v.bendTau * (1 - math.Exp(-t/v.bendTau))
		}
		for _, m := range v.modes {
			x += m.amt * math.Sin(2*math.Pi*m.hz*pitch*tt) * math.Exp(-t/m.tau)
		}
		// subida suave (medio coseno): sin chasquido al empezar
		if t < v.attack {
			x *= 0.5 - 0.5*math.Cos(math.Pi*t/v.attack)
		}
		mix[i] = x
	}
	peak := 0.0
	for _, x := range mix {
		peak = math.Max(peak, math.Abs(x))
	}
	out := make([]byte, n*2)
	fade := rate * 8 / 1000
	for i, x := range mix {
		x *= v.gain / peak
		if j := n - i; j < fade {
			x *= float64(j) / float64(fade)
		}
		binary.LittleEndian.PutUint16(out[i*2:], uint16(int16(x*32767)))
	}
	return out
}
