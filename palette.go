//go:build windows

package main

// Paletas de los temas planos: "Hub" (claro y oscuro, desde la 4.0) y
// "Grafito" (3.x). Los dos comparten el código de dibujo (funciones g…);
// cambian estos colores y, en Hub, la disposición de las pantallas (hub.go).

import "unsafe"

var (
	gBG, gSurface, gRaised, gTrack uint32 // fondo, tarjeta, elemento sobre la tarjeta, pista de barras
	gStage                         uint32 // zona de arriba de las tarjetas de Hub
	gLine, gFaint                  uint32 // borde fino, detalles apagados
	gText, gSoft, gMuted           uint32 // texto principal, secundario y tenue
	gAccent, gInk                  uint32 // acento y texto sobre fondos de color
	gPrimary, gOnPrimary           uint32 // botón principal y su texto
	gRed, gGreen, gWarn            uint32
	gNotifBG, gKeyboard            uint32
	gColCPU, gColGPU, gColRAM      uint32
	gColDisk, gColNet, gColSys     uint32
	sColBtn, sColBtn2, sColBtn3    uint32 // botones de la configuración y el editor
	sColField, sColField2          uint32
	sColSeg                        uint32 // fondo de las opciones en fila
	sColDangerBg, sColDangerTx     uint32
	hubLight                       bool // Hub en modo claro (ya resuelto si es automático)
	winLight                       bool // Windows está en modo claro
)

func isHub() bool {
	return cfg.Theme == "hub" || cfg.Theme == "hublight" || cfg.Theme == "hubdark"
}

// isGrafito: temas planos que se dibujan con las funciones g… (Hub y Grafito).
func isGrafito() bool { return cfg.Theme == "grafito" || isHub() }

// windowsLight lee el modo de color de las apps de Windows.
func windowsLight() bool {
	var v, size uint32 = 0, 4
	r, _, _ := pRegGetValueW.Call(HKEY_CURRENT_USER,
		wstrPtr(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`), wstrPtr("AppsUseLightTheme"),
		0x10, 0, uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Pointer(&size))) // RRF_RT_REG_DWORD
	return r == 0 && v == 1
}

// checkWindowsTheme: con el tema en automático, sigue a Windows cuando cambia
// entre claro y oscuro.
func checkWindowsTheme() {
	if cfg.Theme != "hub" {
		return
	}
	if l := windowsLight(); l != winLight {
		applyIconSet()
		invalidateAll()
	}
}

func applyPalette() {
	winLight = windowsLight()
	hubLight = cfg.Theme == "hublight" || cfg.Theme == "hub" && winLight

	// Grafito (también sirve de base para los temas antiguos)
	gBG, gSurface, gRaised, gTrack = 0xFF0B0C0F, 0xFF21252F, 0xFF2D3240, 0xFF383E4C
	gLine, gFaint = 0xFF3A3F48, 0xFF4A4F59
	gStage = 0xFF14171D
	gText, gSoft, gMuted = 0xFFEDEEF1, 0xFFA3A9B6, 0xFF8B909A
	gAccent, gInk = 0xFF9FAEFF, 0xFF0B0C0F
	gPrimary, gOnPrimary = gAccent, gInk
	gRed, gGreen, gWarn = 0xFFFF7B7B, 0xFF4FE38E, 0xFFFFAA4D
	gNotifBG, gKeyboard = 0xFF2A2E35, 0xFF16181C
	gColCPU, gColGPU, gColRAM = 0xFF8FA6FF, 0xFF5FE3A1, 0xFFC39BFF
	gColDisk, gColNet, gColSys = 0xFFFFC266, 0xFF5CCFF0, 0xFFB9BFCC
	sColBtn, sColBtn2, sColBtn3 = 0xFF34373C, 0xFF2A2C31, 0xFF4A4E55
	sColField, sColField2 = 0xFF26282C, 0xFF2C2F34
	sColDangerBg, sColDangerTx = 0xFF4A2C30, 0xFFFFB4B4
	sColSeg = 0xFF2B2D31

	if isHub() && hubLight {
		gBG, gSurface, gRaised, gTrack = 0xFFEDEEF3, 0xFFFFFFFF, 0xFFF0F1F5, 0xFFD6D8E0
		gStage = 0xFFF7F8FB
		gLine, gFaint = 0xFFDDDFE7, 0xFFB4B8C4
		gText, gSoft, gMuted = 0xFF0E0E10, 0xFF46484F, 0xFF676A74
		gAccent, gInk = 0xFFFF6A1A, 0xFFFFFFFF
		gPrimary, gOnPrimary = 0xFF000000, 0xFFFFFFFF
		gRed, gGreen, gWarn = 0xFFDC2F36, 0xFF0F9D5C, 0xFFDC2F36
		gNotifBG, gKeyboard = 0xFFFFFFFF, 0xFFDFE1E9
		gColCPU, gColGPU, gColRAM = 0xFFFF6A1A, 0xFF0F9D5C, 0xFF6A55E0
		gColDisk, gColNet, gColSys = 0xFFC98500, 0xFF0B86C9, 0xFF7A7F8C
		sColBtn, sColBtn2, sColBtn3 = 0xFFE3E5EC, 0xFFFFFFFF, 0xFFC9CCD6
		sColField, sColField2, sColSeg = 0xFFFFFFFF, 0xFFF6F7FA, 0xFFECEDF2
		sColDangerBg, sColDangerTx = 0xFFFBE0E1, 0xFFB4232A
	} else if isHub() {
		gBG, gSurface, gRaised, gTrack = 0xFF0F0F0F, 0xFF212121, 0xFF303030, 0xFF444446
		gStage = 0xFF141414
		gLine, gFaint = 0xFF343434, 0xFF5E5E60
		gText, gSoft, gMuted = 0xFFF2F2F2, 0xFFBEBEC0, 0xFF9C9CA0
		gAccent, gInk = 0xFFFF7A2F, 0xFF0C0C0E
		gPrimary, gOnPrimary = 0xFFFFFFFF, 0xFF111111
		gRed, gGreen, gWarn = 0xFFFF6B6B, 0xFF3DDC8B, 0xFFFF6B6B
		gNotifBG, gKeyboard = 0xFF2A2A2C, 0xFF191919
		gColCPU, gColGPU, gColRAM = 0xFFFF7A2F, 0xFF3DDC8B, 0xFFA393FF
		gColDisk, gColNet, gColSys = 0xFFFFC24D, 0xFF4FC3F7, 0xFF9A9DA7
		sColBtn, sColBtn2, sColBtn3 = 0xFF38383A, 0xFF232324, 0xFF4C4C4F
		sColField, sColField2, sColSeg = 0xFF232324, 0xFF323234, 0xFF323234
	}
}

// inkOn: texto legible (casi negro o blanco) sobre un color.
func inkOn(col uint32) uint32 {
	l := 0.2126*float32((col>>16)&0xFF) + 0.7152*float32((col>>8)&0xFF) + 0.0722*float32(col&0xFF)
	if l > 165 {
		return 0xFF14151A
	}
	return 0xFFFFFFFF
}

// gPress: color de algo presionado. En claro se oscurece; en oscuro se aclara.
func gPress(c uint32, amt float32) uint32 {
	if isHub() && hubLight && inkOn(c) != 0xFFFFFFFF {
		return darken(c, amt*0.55)
	}
	return lighten(c, amt)
}

// wnText: texto de la tarjeta de Novedades, con transparencia.
func wnText(alpha uint32) uint32 {
	if isGrafito() {
		return alpha<<24 | gText&0xFFFFFF
	}
	return alpha<<24 | 0xFFFFFF
}

// gOverlay: fondo de las listas que tapan el panel. En Hub es liso; en Grafito
// se transparenta apenas.
func gOverlay(alpha uint32) uint32 {
	if isHub() {
		return gBG
	}
	return alpha<<24 | gBG&0xFFFFFF
}

func gRadius(r RectF) float32 {
	if isHub() {
		return min32(panelH*0.029, min32(r.W, r.H)*0.2)
	}
	return min32(r.W, r.H) * 0.075
}

// gBottom: espacio bajo el contenido (los puntitos de página, que Hub no usa).
func gBottom() float32 {
	if isHub() {
		return pad
	}
	return pad*1.2 + 10
}

// gPanel: tarjeta plana; en Hub lleva un borde fino.
func gPanel(c *Canvas, r RectF, rad float32, bg uint32) {
	c.RoundRect(r.X, r.Y, r.W, r.H, rad, bg)
	if isHub() {
		c.RoundRectStroke(r.X+0.5, r.Y+0.5, r.W-1, r.H-1, rad, 1, gLine)
	}
}
