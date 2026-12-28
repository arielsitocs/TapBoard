//go:build windows

package main

// Temporizador: se abre tocando la hora o con un botón. Usa la misma capa que
// la lista de playlists (plOpen) con otro contenido.

import (
	"fmt"
	"time"
	"unsafe"
)

const (
	overlayPlaylists = iota
	overlayTimer
)

var (
	overlayKind = overlayPlaylists
	timerEnd    time.Time // cero = apagado
	timerTotal  time.Duration
	timerMins   = []int{1, 3, 5, 10, 15, 25, 45, 60}

	// campanita del final: un tono limpio que se apaga despacio
	alarmWav = tapSound{clickHz: 3000, clickQ: 1, clickTau: 0.001, clickAmt: 0.02,
		f0: 880, f1: 880, pitchTau: 0.01, bodyTau: 0.18,
		partial: 2, partialTau: 0.09, partialAmt: 0.3, dur: 0.6, gain: 0.4, drive: 1}.render()
)

func timerLeft() time.Duration {
	if timerEnd.IsZero() {
		return 0
	}
	if d := time.Until(timerEnd); d > 0 {
		return d
	}
	return 0
}

func fmtLeft(d time.Duration) string {
	s := int((d + 999*time.Millisecond) / time.Second)
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

func startTimer(d time.Duration) {
	timerTotal, timerEnd = d, time.Now().Add(d)
	toast("Temporizador: " + timerName(d))
}

func timerName(d time.Duration) string {
	if m := int(d.Minutes()); m != 1 {
		return itoa(m) + " minutos"
	}
	return "1 minuto"
}

func openTimer() {
	openOverlay(overlayTimer)
}

func openOverlay(kind int) {
	overlayKind = kind
	plScroll, plPressed = 0, -1
	plOpen = true
	pageSound()
	startAnim()
}

// checkTimer corre en cada tick: refresca la cuenta y avisa al terminar.
func checkTimer() {
	if timerEnd.IsZero() {
		return
	}
	if time.Now().Before(timerEnd) {
		if tickCount%5 == 0 {
			invalidate(hwnd)
		}
		return
	}
	timerEnd = time.Time{}
	idle, lastTouch = false, time.Now() // que se vea aunque estuviera en reposo
	toast("Terminó el temporizador de " + timerName(timerTotal))
	toastUntil = time.Now().Add(10 * time.Second)
	go func() { // suena aunque el sonido al tocar esté apagado
		for i := 0; i < 4; i++ {
			pPlaySoundW.Call(uintptr(unsafe.Pointer(&alarmWav[0])), 0, 0x4|0x1|0x2)
			time.Sleep(800 * time.Millisecond)
		}
	}()
}

func paintTimer(c *Canvas, s, y float32, hit func(RectF, func()) bool) {
	px := pad * 1.6
	left := timerLeft()

	// cuenta grande con su avance
	h := 150 * s
	r := RectF{px, y, panelW - 2*px, h}
	gPanel(c, r, gRadius(r), gSurface)
	txt, col := "0:00", gFaint
	if left > 0 {
		txt, col = fmtLeft(left), gText
	}
	c.Text(txt, semiFont, 72*s, semiStyle, col, RectF{r.X, r.Y + 6*s, r.W, 100 * s}, AlignCenter, AlignCenter)
	bw, bh := r.W*0.6, 6*s
	bx, by := r.X+(r.W-bw)/2, r.Y+116*s
	c.RoundRect(bx, by, bw, bh, bh/2, gTrack)
	if left > 0 && timerTotal > 0 {
		c.RoundRect(bx, by, bw*float32(left)/float32(timerTotal), bh, bh/2, gAccent)
	}
	y += h + 14*s

	// tiempos
	cols := 4
	gap := 10 * s
	cw := (panelW - 2*px - gap*float32(cols-1)) / float32(cols)
	ch := 66 * s
	for i, m := range timerMins {
		m := m
		b := RectF{px + float32(i%cols)*(cw+gap), y + float32(i/cols)*(ch+gap), cw, ch}
		bg := gSurface
		if hit(b, func() { startTimer(time.Duration(m) * time.Minute); closePlaylists() }) {
			bg = gPress(bg, 0.12)
		}
		gPanel(c, b, gRadius(b), bg)
		c.Text(itoa(m)+" min", semiFont, 19*s, semiStyle, gText, b, AlignCenter, AlignCenter)
	}
	y += 2*(ch+gap) + 4*s
	if left > 0 {
		b := RectF{px, y, panelW - 2*px, 46 * s}
		bg := sColDangerBg
		if hit(b, func() { timerEnd = time.Time{}; toast("Temporizador cancelado"); closePlaylists() }) {
			bg = gPress(bg, 0.12)
		}
		c.RoundRect(b.X, b.Y, b.W, b.H, gRadius(b), bg)
		c.Text("Cancelar temporizador", semiFont, 15*s, semiStyle, sColDangerTx, b, AlignCenter, AlignCenter)
	}
	plContent = panelH
}
