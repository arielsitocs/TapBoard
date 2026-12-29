//go:build windows

package main

// Tema Hub (4.0): barra superior con pestañas y tarjetas de dos zonas: arriba
// un "escenario" con el ícono, la carátula o el dato; una línea fina; y abajo
// un panel con el título en negrita y su estado. Botones en píldora blanca (o
// negra en claro) y un acento naranja solo en lo que está vivo.

import (
	"fmt"
	"math"
	"strings"
	"time"
)

const tabBase = 3000 // tabBase+p = pestaña de la página p

var (
	hubMusic RectF // tarjeta de música completa (tiles[tVolume] es solo la barra)
	tabRects []RectF
)

// ---------------------------------------------------------------- medidas

func hubBarH() float32 { return panelH * 0.112 }

func hubLayout(w, h float32) {
	pad = min32(h*0.02, w*0.012)
	if pad < 4 {
		pad = 4
	}
	top := hubBarH()
	avail := h - top - pad
	botH := (avail - pad) * 0.3
	upH := avail - pad - botH
	cw := (w - pad*6) / 5
	col := func(i int) float32 { return pad + float32(i)*(cw+pad) }

	// fila de abajo: los cinco botones configurables
	for i, id := range mainIDs {
		tiles[id] = RectF{col(i), top + upH + pad, cw, botH}
	}
	// derecha: 2×2 con sonido, micrófono, salida y PC
	th := (upH - pad) / 2
	tiles[tSpeaker] = RectF{col(3), top, cw, th}
	tiles[tMic] = RectF{col(4), top, cw, th}
	tiles[tHeadphones] = RectF{col(3), top + th + pad, cw, th}
	tiles[tStats] = RectF{col(4), top + th + pad, cw, th}

	// izquierda: tarjeta de música con sus controles adentro
	hubMusic = RectF{pad, top, cw*3 + pad*2, upH}
	m := hubMusic
	cx, cy := m.X+m.W/2, m.Y+m.H*0.752
	p := hubPad()
	bh, gap := m.H*0.135, pad*0.8
	full := m.W - 2*p
	pw := full * 0.42 // reproducir es el más ancho; los otros se reparten el resto
	sw := (full - pw - 2*gap) / 2
	tiles[tPlay] = RectF{cx - pw/2, cy - bh/2, pw, bh}
	tiles[tPrev] = RectF{m.X + p, cy - bh/2, sw, bh}
	tiles[tNext] = RectF{m.X + m.W - p - sw, cy - bh/2, sw, bh}
	tiles[tVolume] = RectF{m.X + p, m.Y + m.H*0.84, m.W - 2*p, m.H * 0.13}
	pb := m.H * 0.115
	tiles[tPlaylists] = RectF{m.X + m.W - p - pb, m.Y + p, pb, pb}

	// barra superior
	gb := top * 0.64
	tiles[tGear] = RectF{w - pad - gb, (top - gb) / 2, gb, gb}
	cwk := top * 1.9
	tiles[tClock] = RectF{w - pad - gb - pad*0.6 - cwk, (top - gb) / 2, cwk, gb}
	tiles[tMode] = RectF{tiles[tClock].X - pad*0.6 - gb, (top - gb) / 2, gb, gb}
}

func hubPad() float32 { return hubMusic.H * 0.05 }

const hubMusicSplit = 0.53 // dónde termina el escenario de la tarjeta de música

// hubProg: barra de la canción, con los tiempos a los lados.
func hubProg() (x0, x1, y, th, ts float32) {
	m, p := hubMusic, hubPad()
	ts = m.H * 0.038
	return m.X + p + ts*3.2, m.X + m.W - p - ts*3.2, m.Y + m.H*0.612, m.H * 0.019, ts
}

func hubVolTrack() (x0, x1, y float32) {
	x0, x1, _, _, _ = hubProg()
	r := tiles[tVolume]
	return x0, x1, r.Y + r.H/2
}

// ---------------------------------------------------------------- barra superior

func pageLabel(p int) (rune, string) {
	switch p {
	case 0:
		return 0xE80F, "Inicio"
	case 1:
		return 0xE8A9, "Botones"
	case pageMonitor:
		return 0xE9D9, "Monitor"
	case pageMixer:
		return 0xE9E9, "Mezclador"
	}
	return 0, "Página " + itoa(p+1)
}

func paintHubBar(c *Canvas) {
	tag := gRaised // etiqueta de la pestaña activa y píldora de la hora
	if hubLight {
		tag = gSurface
	}
	top := hubBarH()
	h := top * 0.64
	y := (top - h) / 2
	fs := h * 0.38

	// marca: cuatro teclas, una encendida
	k := h * 0.27
	g := k * 0.28
	mx, my := pad*1.5, top/2-k-g/2
	for i := 0; i < 4; i++ {
		col := gText
		if i == 1 {
			col = gAccent
		}
		c.RoundRect(mx+float32(i%2)*(k+g), my+float32(i/2)*(k+g), k, k, k*0.28, col)
	}
	c.Text("TapBoard", textFont, fs*1.15, FontStyleBold, gText, RectF{mx + 2*k + g + h*0.2, y, panelW * 0.2, h}, AlignNear, AlignCenter)

	// pestañas junto a la marca: la activa es una etiqueta con su nombre
	n := numPages()
	pos := scrollX / panelW
	iw := h * 1.1
	full := make([]float32, n)
	near := func(p int) float32 {
		return float32(math.Max(0, 1-math.Abs(float64(pos-float32(p)))))
	}
	for p := range full {
		_, label := pageLabel(p)
		full[p] = iw + textWidth(c, label, semiFont, fs, semiStyle) + h*0.42
	}
	x := mx + 2*k + g + h*0.2 + textWidth(c, "TapBoard", textFont, fs*1.15, FontStyleBold) + h*0.75
	tabRects = tabRects[:0]
	for p := 0; p < n; p++ {
		a := near(p)
		w := iw + (full[p]-iw)*a
		r := RectF{x, y, w, h}
		tabRects = append(tabRects, r)
		if a > 0.01 {
			c.RoundRect(r.X, r.Y, r.W, r.H, h*0.22, uint32(255*a)<<24|tag&0xFFFFFF)
		} else if pressed == tabBase+p {
			c.RoundRect(r.X, r.Y, r.W, r.H, gRadius(r), gStage)
		}
		glyph, label := pageLabel(p)
		col := mix(gMuted, gText, a)
		if glyph != 0 {
			is := h * 0.4
			gIcon(c, nil, glyph, r.X+(iw-is)/2, r.Y+(h-is)/2, is, col)
		} else {
			c.Text(itoa(p+1), semiFont, fs, semiStyle, col, RectF{r.X, r.Y, iw, h}, AlignCenter, AlignCenter)
		}
		if a > 0.5 {
			t := uint32(255 * (a - 0.5) * 2)
			c.Text(label, semiFont, fs, semiStyle, t<<24|gText&0xFFFFFF, RectF{r.X + iw*0.84, r.Y, r.W - iw*0.84, h}, AlignNear, AlignCenter)
		}
		x += w
	}

	// hora (tocar = temporizador); con uno en marcha, muestra lo que falta
	ck := tiles[tClock]
	if left := timerLeft(); left > 0 {
		c.RoundRect(ck.X, ck.Y, ck.W, ck.H, ck.H/2, gAccent)
		is := ck.H * 0.4
		gIcon(c, nil, 0xE916, ck.X+ck.H*0.22, ck.Y+(ck.H-is)/2, is, 0xFFFFFFFF)
		c.Text(fmtLeft(left), semiFont, fs*1.1, semiStyle, 0xFFFFFFFF, RectF{ck.X + ck.H*0.62, ck.Y, ck.W - ck.H*0.72, ck.H}, AlignCenter, AlignCenter)
	} else {
		// píldora con la hora; el cronómetro invita a tocarla
		bg := tag
		if pressed == tClock {
			bg = gPress(bg, 0.15)
		}
		c.RoundRect(ck.X, ck.Y, ck.W, ck.H, ck.H/2, bg)
		is := ck.H * 0.38
		gIcon(c, nil, 0xE916, ck.X+ck.H*0.34, ck.Y+(ck.H-is)/2, is, gText)
		c.Text(time.Now().Format("15:04"), textFont, fs*1.12, FontStyleBold, gText, RectF{ck.X + ck.H*0.7, ck.Y, ck.W - ck.H*0.85, ck.H}, AlignCenter, AlignCenter)
	}

	// claro / oscuro: muestra el modo al que se cambia
	md := tiles[tMode]
	bg := tag
	if pressed == tMode {
		bg = gPress(bg, 0.15)
	}
	c.RoundRect(md.X, md.Y, md.W, md.H, md.H/2, bg)
	mg := rune(glyphSun)
	if hubLight {
		mg = glyphs["crescent_moon"]
	}
	ms := md.H * 0.44
	gIcon(c, nil, mg, md.X+(md.W-ms)/2, md.Y+(md.H-ms)/2, ms, gText)

	gr := tiles[tGear]
	if pressed == tGear {
		c.RoundRect(gr.X, gr.Y, gr.W, gr.H, gRadius(gr), gPress(gBG, 0.12))
	}
	is := gr.H * 0.5
	gIcon(c, nil, 0xE713, gr.X+(gr.W-is)/2, gr.Y+(gr.H-is)/2, is, gText)
}

const glyphSun = 0xE706

// el sol: un círculo y ocho rayos
func init() {
	var disc []PointF
	for i := 0; i <= 32; i++ {
		a := float64(i) * math.Pi / 16
		disc = append(disc, PointF{12 + 4*float32(math.Cos(a)), 12 + 4*float32(math.Sin(a))})
	}
	sun := [][]PointF{disc}
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		x, y := float32(math.Cos(a)), float32(math.Sin(a))
		sun = append(sun, []PointF{{12 + 7.6*x, 12 + 7.6*y}, {12 + 10*x, 12 + 10*y}})
	}
	vecIcons[glyphSun] = sun
}

// toggleHubMode cambia entre claro y oscuro. Si estaba en automático, queda fijo
// en el modo elegido (se vuelve a automático en Configuración → Pantalla).
func toggleHubMode() {
	cfg.Theme = "hublight"
	if hubLight {
		cfg.Theme = "hubdark"
	}
	applyIconSet()
	afterSettingChange()
}

// ---------------------------------------------------------------- tarjetas

// hubCard dibuja una tarjeta de dos zonas; el panel de abajo empieza en split.
func hubCard(c *Canvas, r RectF, split, press float32) {
	rad := gRadius(r)
	stage, surf := gPress(gStage, 0.12*press), gPress(gSurface, 0.12*press)
	c.RoundRect(r.X, r.Y, r.W, r.H, rad, stage)
	hubCardPanel(c, r, split, surf)
}

// hubCardPanel: el panel de abajo, la línea y el borde (va después del escenario).
func hubCardPanel(c *Canvas, r RectF, split float32, surf uint32) {
	rad := gRadius(r)
	y := r.Y + split
	c.RoundRect(r.X, y, r.W, r.H-split, rad, surf)
	c.RoundRect(r.X, y, r.W, rad*1.3, 0, surf) // esquinas de arriba rectas
	c.Line(r.X, y, r.X+r.W, y, 1, gLine)
	c.RoundRectStroke(r.X+0.5, r.Y+0.5, r.W-1, r.H-1, rad, 1, gLine)
}

// hubPadX: margen interior común; ícono y texto arrancan en la misma línea.
func hubPadX() float32 { return panelH * 0.03 }

// hubTile: tarjeta tocable de una sola superficie; devuelve su rectángulo animado.
func hubTile(c *Canvas, id int) RectF {
	r := visualRect(id)
	gPanel(c, r, gRadius(r), gPress(gSurface, 0.12*pressAnim[id]))
	drawRipples(c, id, r, gRadius(r))
	return r
}

// hubIcon: ícono arriba a la izquierda, a ras del texto.
func hubIcon(c *Canvas, r RectF, is float32, img *Image, g rune, col uint32) {
	p := hubPadX()
	x, y := r.X+p, r.Y+p
	if _, ok := glyphOf(img); ok || g != 0 {
		x -= is * 2 / 24 // el dibujo trae 2/24 de aire a cada lado
		y -= is * 2 / 24
	}
	gIcon(c, img, g, x, y, is, col)
}

// hubTitleK: alto del título respecto del ícono de la misma tarjeta.
const hubTitleK = 0.54

// hubInfo: título y estado tenue abajo a la izquierda.
func hubInfo(c *Canvas, r RectF, title, sub string, is, fs float32, col uint32) {
	p := hubPadX()
	ss := fs * 0.72
	fs = is * hubTitleK // el título va con su ícono; el estado conserva su tamaño
	y := r.Y + r.H - p*0.85 - fs*1.3
	if sub != "" {
		y -= ss * 1.4
	}
	// GDI+ deja 1/6 de em antes de la primera letra: se descuenta
	c.Text(title, semiFont, fs, semiStyle, col, RectF{r.X + p - fs/6, y, r.W - 2*p + fs/3, fs * 1.3}, AlignNear, AlignCenter)
	if sub != "" {
		c.Text(sub, textFont, ss, FontStyleRegular, gMuted, RectF{r.X + p - ss/6, y + fs*1.3, r.W - 2*p + ss/3, ss * 1.4}, AlignNear, AlignCenter)
	}
}

// ---------------------------------------------------------------- inicio

func paintHubHome(c *Canvas) {
	paintHubMusic(c)

	// sonido y micrófono con interruptor: encendido = suena / te escuchan
	vol := itoa(int(aud.Volume*100+0.5)) + " %"
	g := glyphs["speaker_high_volume"]
	if aud.Muted {
		vol, g = "Silenciado", glyphs["muted_speaker"]
	}
	hubSwitchTile(c, tSpeaker, g, "Sonido", vol, !aud.Muted)
	mic, mg := "Activo", glyphs["studio_microphone"]
	if aud.MicMuted {
		mic, mg = "Silenciado", rune(glyphMicOff)
	}
	hubSwitchTile(c, tMic, mg, "Micrófono", mic, !aud.MicMuted)

	// salida de audio
	r := hubTile(c, tHeadphones)
	hubIcon(c, r, panelH*0.048, nil, glyphs["headphone"], gText)
	name := gDeviceName(aud.DeviceName)
	if t := flashText(tHeadphones); t != "" {
		name = t
	}
	hubInfo(c, r, name, "Salida", panelH*0.048, panelH*0.036, gText)
	is := panelH * 0.034
	gIcon(c, nil, 0xE8AB, r.X+r.W-hubPadX()-is, r.Y+hubPadX()+panelH*0.025-is/2, is, gMuted) // cambiar

	paintHubStats(c)
	for i := range mainIDs {
		drawSlot(c, -1, i)
	}
}

func hubSwitchTile(c *Canvas, id int, g rune, label, value string, on bool) {
	r := hubTile(c, id)
	col := gText
	if !on {
		col = gRed
	}
	hubIcon(c, r, panelH*0.048, nil, g, col)
	hubInfo(c, r, value, label, panelH*0.048, panelH*0.036, col)
	// interruptor, a la altura del ícono
	th := panelH * 0.04
	tw := th * 1.75
	x, y := r.X+r.W-hubPadX()-tw, r.Y+hubPadX()+panelH*0.025-th/2
	track, kx, knob := gTrack, x+th/2, uint32(0xFFFFFFFF)
	if on {
		track, kx, knob = gPrimary, x+tw-th/2, gOnPrimary
	}
	c.RoundRect(x, y, tw, th, th/2, track)
	c.Circle(kx, y+th/2, th*0.34, knob)
}

// paintHubStats: resumen del PC; tocar abre el monitor completo.
func paintHubStats(c *Canvas) {
	r := hubTile(c, tStats)
	s := getPC()
	p, ls := hubPadX(), panelH*0.025
	head := "Leyendo…"
	if s.OK {
		head = "Tu PC"
	}
	deg := func(name string, t float64) string {
		if t < 0 {
			return name
		}
		return fmt.Sprintf("%s  %.0f°", name, t)
	}
	hh := ls * 1.3
	c.Text(head, textFont, ls, FontStyleRegular, gMuted, RectF{r.X + p - ls/6, r.Y + p*0.75, r.W - 2*p, hh}, AlignNear, AlignCenter)
	is := panelH * 0.032
	gIcon(c, nil, 0xE76C, r.X+r.W-p-is*0.65, r.Y+p*0.75+(hh-is)/2, is, gMuted)
	if !s.OK {
		return
	}
	ram := 0.0
	if s.RAMTotal > 0 {
		ram = s.RAMUsed / s.RAMTotal * 100
	}
	y := r.Y + p*0.75 + hh*1.25
	step := (r.Y + r.H - p*0.6 - y) / 3
	for _, st := range []struct {
		name string
		v    float64
		col  uint32
	}{{deg("CPU", s.CPUTemp), s.CPU, gColCPU}, {deg("GPU", s.GPUTemp), s.GPU, gColGPU}, {"RAM", ram, gColRAM}} {
		val, col := "—", st.col
		if st.v >= 0 {
			val = fmt.Sprintf("%.0f %%", st.v)
		}
		if st.v >= 85 {
			col = gWarn
		}
		row := RectF{r.X + p - ls/6, y, r.W - 2*p + ls/3, step * 0.68}
		c.Text(st.name, textFont, ls, FontStyleRegular, gSoft, row, AlignNear, AlignCenter)
		c.Text(val, semiFont, ls*1.05, semiStyle, gText, row, AlignFar, AlignCenter)
		bh := panelH * 0.0085
		bx, by, bw := r.X+p, y+step*0.74, r.W-2*p
		c.RoundRect(bx, by, bw, bh, bh/2, gTrack)
		if f := float32(math.Min(math.Max(st.v, 0), 100) / 100); f > 0.01 {
			c.RoundRect(bx, by, bw*f, bh, bh/2, col)
		}
		y += step
	}
}

// ---------------------------------------------------------------- música

// hubNowPlaying: qué mostrar en la tarjeta (GSMTC, o el título de Spotify).
func hubNowPlaying() (label, title, artist string, playing bool) {
	if mediaShowing() {
		app := strings.TrimSuffix(strings.TrimSuffix(media.App, ".exe"), ".EXE")
		if i := strings.LastIndexAny(app, `\/!`); i >= 0 {
			app = app[i+1:]
		}
		if app == "" {
			app = "Música"
		}
		return app, sinEmojis(media.Title), sinEmojis(media.Artist), media.Status == mediaPlaying
	}
	if cfg.MostrarSpotify && spot.Running && spotSong != "" {
		return "Spotify", spotSong, spotArtist, spot.Playing
	}
	return "", "Nada sonando", "Elige una playlist para empezar", false
}

func paintHubMusic(c *Canvas) {
	m, p := hubMusic, hubPad()
	split := m.H * hubMusicSplit
	c.RoundRect(m.X, m.Y, m.W, m.H, gRadius(m), gStage)
	if mediaShowing() && mediaThumb != nil && mediaAmbient != nil {
		// el escenario toma el color de la carátula, muy difuminada
		c.ClipRoundRect(m.X, m.Y, m.W, split+gRadius(m), gRadius(m))
		c.drawImageHQ(mediaAmbient, m.X-m.W*0.1, m.Y-split*0.6, m.W*1.2, split*2.2)
		veil := uint32(0x59)
		if hubLight {
			veil = 0xD0
		}
		c.RoundRect(m.X, m.Y, m.W, split+2, 0, veil<<24|gStage&0xFFFFFF)
		c.ResetClip()
	}
	hubCardPanel(c, m, split, gSurface)

	// carátula
	art := split - 2*p
	ax, ay := m.X+p, m.Y+p
	rad := art * 0.07
	showing := mediaShowing()
	c.RoundRect(ax, ay, art, art, rad, gRaised)
	if showing && mediaThumb != nil {
		c.ClipRoundRect(ax, ay, art, art, rad)
		c.DrawImage(mediaThumb, ax, ay, art, art)
		c.ResetClip()
	} else {
		is := art * 0.28
		gIcon(c, nil, glyphs["musical_note"], ax+(art-is)/2, ay+(art-is)/2, is, gFaint)
	}

	// estado, título y artista
	app, title, artist, playing := hubNowPlaying()
	pl := tiles[tPlaylists]
	tx := ax + art + p*0.9
	ls := m.H * 0.036
	if app != "" {
		state, col := "Sonando", gAccent
		if !playing {
			state, col = "En pausa", gMuted
		}
		c.Circle(tx+ls*0.42, pl.Y+pl.H/2, ls*0.3, col)
		c.Text(app+" · "+state, semiFont, ls, semiStyle, gSoft, RectF{tx + ls*1.0, pl.Y, pl.X - tx - ls*2, pl.H}, AlignNear, AlignCenter)
	}
	fs := m.H * 0.065
	ty := pl.Y + pl.H + m.H*0.025
	tw := m.X + m.W - p - tx
	lines := float32(1)
	if textWidth(c, title, textFont, fs, FontStyleBold) > tw*0.94 {
		lines = 2
	}
	c.TextWrap(title, textFont, fs, FontStyleBold, gText, RectF{tx, ty, tw, fs * 1.38 * lines}, AlignNear, AlignNear)
	as := m.H * 0.046
	c.Text(artist, textFont, as, FontStyleRegular, gSoft, RectF{tx, ty + fs*1.38*lines, tw, as * 1.6}, AlignNear, AlignCenter)

	// botón de playlists
	bg := gRaised
	if pressed == tPlaylists {
		bg = gPress(bg, 0.14)
	}
	c.RoundRect(pl.X, pl.Y, pl.W, pl.H, pl.H/2, bg)
	is := pl.H * 0.46
	gIcon(c, nil, 0xE90B, pl.X+(pl.W-is)/2, pl.Y+(pl.H-is)/2, is, gText)

	// progreso
	x0, x1, y, th, ts := hubProg()
	seekBar = RectF{}
	c.RoundRect(x0, y-th/2, x1-x0, th, th/2, gTrack)
	left, right := "0:00", "0:00"
	if showing && media.End > 0 {
		pos := media.Pos
		if media.Status == mediaPlaying && media.Updated > 0 {
			pos += nowFiletime() - media.Updated
		}
		pos = min(max(pos, 0), media.End)
		seekBarX0, seekBarX1 = x0, x1
		seekBar = RectF{x0 - ts, y - m.H*0.05, x1 - x0 + 2*ts, m.H * 0.1}
		frac := float32(pos) / float32(media.End)
		kr := th * 0.95
		if seeking {
			frac, kr = seekFrac, th*1.5
			pos = int64(float64(seekFrac) * float64(media.End))
		}
		c.RoundRect(x0, y-th/2, (x1-x0)*frac, th, th/2, gText)
		c.Circle(x0+(x1-x0)*frac, y, kr, gText)
		left, right = fmtTime(pos), fmtTime(media.End)
	}
	c.Text(left, semiFont, ts, semiStyle, gMuted, RectF{m.X + p*0.9, y - ts, ts * 4, ts * 2}, AlignNear, AlignCenter)
	c.Text(right, semiFont, ts, semiStyle, gMuted, RectF{x1, y - ts, ts*3.2 + p*0.1, ts * 2}, AlignFar, AlignCenter)

	// controles: reproducir es el único botón lleno
	round := func(id, shape int, bg, col uint32, k float32) {
		r := visualRect(id)
		if pa := pressAnim[id]; pa > 0.01 {
			bg = gPress(bg, 0.2*pa)
		}
		c.RoundRect(r.X, r.Y, r.W, r.H, r.H/2, bg) // píldora
		gShape(c, shape, r.X+r.W/2, r.Y+r.H/2, r.H*k, col)
	}
	round(tPrev, shapePrev, gRaised, gText, 0.36)
	shape := shapePause
	if playPaused {
		shape = shapePlay
	}
	round(tPlay, shape, gPrimary, gOnPrimary, 0.4)
	round(tNext, shapeNext, gRaised, gText, 0.36)

	// volumen
	vx0, vx1, vy := hubVolTrack()
	vh := m.H * 0.03
	vs := m.H * 0.052
	vg, fill, pct := glyphs["speaker_high_volume"], gAccent, itoa(int(aud.Volume*100+0.5))+" %"
	if aud.Muted {
		vg, fill, pct = glyphs["muted_speaker"], gFaint, "Mudo"
	}
	gIcon(c, nil, vg, m.X+p, vy-vs/2, vs, gText)
	c.RoundRect(vx0, vy-vh/2, vx1-vx0, vh, vh/2, gTrack)
	fx := vx0 + (vx1-vx0)*aud.Volume
	if fx-vx0 > 1 {
		c.RoundRect(vx0, vy-vh/2, fx-vx0, vh, min32(vh/2, (fx-vx0)/2), fill)
	}
	kr := m.H * 0.034
	if pressed == tVolume {
		kr *= 1.25
		c.Circle(fx, vy, kr*1.6, 0x33000000|gAccent&0xFFFFFF)
	}
	c.Circle(fx, vy+kr*0.08, kr*1.06, 0x30000000)
	c.Circle(fx, vy, kr, 0xFFFFFFFF)
	c.Circle(fx, vy, kr*0.38, fill)
	c.Text(pct, semiFont, ts*1.12, semiStyle, gText, RectF{vx1, vy - ts, ts*3.2 + p*0.1, ts * 2}, AlignFar, AlignCenter)
}

// ---------------------------------------------------------------- botones

// hubSlot: botón configurable, igual en el inicio, en las páginas y en el editor.
func hubSlot(c *Canvas, r RectF, press float32, b BotonP2, img *Image, title, sub string, is, fs float32, col uint32) {
	gPanel(c, r, gRadius(r), gPress(gSurface, 0.12*press))
	ink := gText
	switch {
	case b.Color != "":
		ink = gPastel(col) // color elegido por el usuario
	case b.Tipo == "action" && b.Accion == "shutdown":
		ink = gRed
	}
	g := rune(0)
	if b.Icon == "" && b.Tipo == "action" {
		g = hubActionIcon[b.Accion]
	}
	hubIcon(c, r, is, img, g, ink)
	hubInfo(c, r, title, sub, is, fs, gText)
	if h := b.Hold; h != nil && h.Tipo != "" {
		p := hubPadX()
		c.Circle(r.X+r.W-p, r.Y+p*1.1, panelH*0.0055, gAccent) // tiene segunda acción
	}
}

// hubActionIcon: íconos más claros que el emoji equivalente para algunas acciones.
var hubActionIcon = map[string]rune{
	"folder": 0xF107, // carpeta con flecha: descargas
}

func hubSlotTile(c *Canvas, id int, b BotonP2, img *Image, title string, col uint32) {
	r := visualRect(id)
	if b.Tipo == "action" && b.Accion == "empty" && b.Nombre == "" {
		gPanel(c, r, gRadius(r), gPress(gStage, 0.12*pressAnim[id]))
		is := panelH * 0.04
		gIcon(c, nil, glyphAdd, r.X+(r.W-is)/2, r.Y+(r.H-is)/2, is, gFaint)
		return
	}
	press := pressAnim[id]
	if reorderID >= 0 && hitTest(lastPX, lastPY) == id {
		press = 1
	}
	if id < 1000 {
		hubSlot(c, r, press, b, img, title, "", panelH*0.05, panelH*0.034, col)
	} else {
		sub := kindOf(b)
		if b.Tipo == "hotkey" && b.Nombre != "" {
			sub = b.Keys
		}
		hubSlot(c, r, press, b, img, title, sub, panelH*0.058, panelH*0.04, col)
	}
	drawRipples(c, id, r, gRadius(r))
}
