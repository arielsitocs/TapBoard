//go:build windows

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func setHub(t *testing.T, w, h float32) {
	t.Helper()
	cfg = defaultConfig()
	cfg.Theme = "hublight"
	page, scrollX = 0, 0
	applyPalette()
	layout(w, h)
}

// Nada se sale de la pantalla ni se encima, en varios tamaños de panel.
func TestHubLayout(t *testing.T) {
	ids := append([]int{tSpeaker, tMic, tHeadphones, tStats}, mainIDs...)
	inner := []int{tPrev, tPlay, tNext, tPlaylists, tVolume}
	inside := func(a, b RectF) bool {
		return a.X >= b.X-0.5 && a.Y >= b.Y-0.5 && a.X+a.W <= b.X+b.W+0.5 && a.Y+a.H <= b.Y+b.H+0.5
	}
	overlap := func(a, b RectF) bool {
		return a.X < b.X+b.W-0.5 && b.X < a.X+a.W-0.5 && a.Y < b.Y+b.H-0.5 && b.Y < a.Y+a.H-0.5
	}
	for _, sz := range [][2]float32{{1024, 600}, {800, 480}, {1280, 720}, {1280, 800}, {1920, 1080}, {1024, 768}} {
		setHub(t, sz[0], sz[1])
		screen := RectF{0, 0, sz[0], sz[1]}
		cards := []RectF{hubMusic}
		for _, id := range ids {
			cards = append(cards, tiles[id])
		}
		for i, a := range cards {
			if a.W <= 0 || a.H <= 0 || !inside(a, screen) || a.Y < hubBarH()-0.5 {
				t.Errorf("%v: tarjeta %d fuera de lugar: %+v", sz, i, a)
			}
			for j := i + 1; j < len(cards); j++ {
				if overlap(a, cards[j]) {
					t.Errorf("%v: tarjetas %d y %d encimadas", sz, i, j)
				}
			}
		}
		for i, id := range inner {
			if !inside(tiles[id], hubMusic) {
				t.Errorf("%v: control %d fuera de la tarjeta de música", sz, id)
			}
			for _, o := range inner[i+1:] {
				if overlap(tiles[id], tiles[o]) {
					t.Errorf("%v: controles %d y %d encimados", sz, id, o)
				}
			}
		}
	}
}

// Cada control responde en su centro, y tocar el título no mueve el volumen.
func TestHubHit(t *testing.T) {
	setHub(t, 1024, 600)
	tabRects = []RectF{{380, 12, 110, 44}, {490, 12, 48, 44}, {538, 12, 48, 44}, {586, 12, 48, 44}}
	mid := func(r RectF) (int32, int32) { return int32(r.X + r.W/2), int32(r.Y + r.H/2) }
	for _, id := range append([]int{tSpeaker, tMic, tHeadphones, tStats, tPrev, tPlay, tNext, tPlaylists, tVolume, tGear, tClock, tMode}, mainIDs...) {
		x, y := mid(tiles[id])
		if got := hitTest(x, y); got != id {
			t.Errorf("control %d: responde %d", id, got)
		}
	}
	if a, b := tiles[tMode], tiles[tClock]; a.X+a.W > b.X {
		t.Error("el botón claro/oscuro tapa la hora")
	}
	for p, r := range tabRects {
		x, y := mid(r)
		if got := hitTest(x, y); got != tabBase+p {
			t.Errorf("pestaña %d: responde %d", p, got)
		}
	}
	if got := hitTest(int32(hubMusic.X+hubMusic.W*0.6), int32(hubMusic.Y+hubMusic.H*0.25)); got != -1 {
		t.Errorf("el título de la canción responde como control %d", got)
	}
	page = 1
	for s := 0; s < 8; s++ {
		x, y := mid(slotRect(s))
		if got := hitTest(x, y); got != slotID(0, s) {
			t.Errorf("botón %d: responde %d", s, got)
		}
	}
	page = 0
}

// El .exe en la carpeta Inicio no necesita (ni debe tener) entrada en el registro.
func TestStartupFolder(t *testing.T) {
	st := filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", "Startup")
	if !inStartupFolder(filepath.Join(st, "TapBoard.exe")) {
		t.Error("no reconoce la carpeta Inicio")
	}
	if inStartupFolder(`C:\Users\x\TapBoard\TapBoard.exe`) {
		t.Error("confunde una carpeta cualquiera con Inicio")
	}
}

func TestTimer(t *testing.T) {
	timerEnd = time.Time{}
	if timerLeft() != 0 {
		t.Error("apagado debe dar 0")
	}
	timerEnd = time.Now().Add(90 * time.Second)
	if s := fmtLeft(timerLeft()); s != "1:30" {
		t.Errorf("falta %q, esperaba 1:30", s)
	}
	timerEnd = time.Time{}
}
