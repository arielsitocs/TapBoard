//go:build windows

package main

import (
	"os"
	"testing"
)

func TestUIFont(t *testing.T) {
	for _, s := range []string{"Configuración", "¿Año? Ñandú · 61° … 4.35 GHz ↑", "Micrófono “hola”"} {
		if !uiCovers(s) {
			t.Logf("usa Segoe: %q", s)
		}
	}
	if !uiCovers("Micrófono, Página 2 (ñ) 36 %") || uiCovers("音楽") {
		t.Fatal("cobertura de la fuente incorrecta")
	}
	gdiplusInit()
	loadUIFonts()
	if uiColl == 0 {
		t.Fatal("Windows no aceptó la fuente")
	}
	for _, n := range []string{uiFont, uiFontSemi, uiFontLight} {
		if (&Canvas{}).family(n) == 0 {
			t.Errorf("no se encuentra %q", n)
		}
	}
}

func TestVecIcons(t *testing.T) {
	for _, m := range []map[string]rune{hubActionIcon, hubGlyphs, glyphs} {
		for n, g := range m {
			if len(vecIcons[g]) == 0 {
				t.Errorf("%s (%X) no tiene dibujo", n, g)
			}
		}
	}
}

func TestTapSounds(t *testing.T) {
	if len(tapTakes) != len(tapKeys) || len(tapLabels) != len(tapKeys) {
		t.Fatal("faltan sonidos")
	}
	dir := os.Getenv("TAP_WAV_DIR")
	for i, takes := range tapTakes {
		for _, w := range takes {
			if len(w) < 1000 {
				t.Errorf("%s: sonido vacío", tapKeys[i])
			}
		}
		if dir != "" {
			// tres toques seguidos, para oírlo como en el panel
			var all []byte
			for j := 0; j < 4; j++ {
				w := takes[j%len(takes)][44:]
				all = append(all, w...)
				all = append(all, make([]byte, 2*44100*4/10-len(w))...)
			}
			os.WriteFile(dir+"/"+tapKeys[i]+".wav", wavFile(44100, all), 0o644)
		}
	}
}
