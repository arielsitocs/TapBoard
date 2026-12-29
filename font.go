//go:build windows

package main

// Letra del tema Hub, incluida en el .exe: Plus Jakarta Sans, y Geist Light para el reloj de
// reposo (ambas SIL OFL 1.1, ver fonts/OFL.txt), y dibujo de los íconos de línea (Lucide, ver icons_vec.go).

import (
	_ "embed"
	"strings"
	"unsafe"
)

const (
	uiFont      = "Plus Jakarta Sans"
	uiFontSemi  = "Plus Jakarta Sans SemiBold"
	uiFontLight = "TB Sans Light" // Geist
)

// isUIFont: ¿es una de las letras incluidas en el .exe?
func isUIFont(name string) bool {
	return strings.HasPrefix(name, uiFont) || name == uiFontLight
}

// uiNudge corrige la altura para que las mayúsculas queden centradas a la vista:
// Plus Jakarta Sans ya viene más abajo en su línea que Geist.
func uiNudge(name string) float32 {
	if name == uiFontLight {
		return 0.045
	}
	return -0.012
}

//go:embed fonts/ui-light.ttf
var ttfLight []byte

//go:embed fonts/ui-regular.ttf
var ttfRegular []byte

//go:embed fonts/ui-semi.ttf
var ttfSemi []byte

var (
	gNewPrivateFonts  = gdiplus.NewProc("GdipNewPrivateFontCollection")
	gPrivateAddMemory = gdiplus.NewProc("GdipPrivateAddMemoryFont")
	gStartPathFigure  = gdiplus.NewProc("GdipStartPathFigure")
	gAddPathLine2     = gdiplus.NewProc("GdipAddPathLine2")

	uiColl uintptr // 0 = no se pudo cargar: se usa Segoe UI
)

func loadUIFonts() {
	if uiColl != 0 {
		return
	}
	var coll uintptr
	if r, _, _ := gNewPrivateFonts.Call(uintptr(unsafe.Pointer(&coll))); r != 0 || coll == 0 {
		return
	}
	for _, b := range [][]byte{ttfLight, ttfRegular, ttfSemi} {
		if r, _, _ := gPrivateAddMemory.Call(coll, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b))); r != 0 {
			return
		}
	}
	uiColl = coll
}

// resolveFont cambia Segoe UI por Plus Jakarta Sans en el tema Hub. Si el texto trae letras
// que no tiene (japonés, cirílico, emojis…) se queda con la de Windows.
func resolveFont(s, family string, style int) (string, int) {
	if uiColl == 0 || !isHub() || !strings.HasPrefix(family, "Segoe UI") || !uiCovers(s) {
		return family, style
	}
	switch {
	case strings.Contains(family, "Semil") || strings.HasSuffix(family, "Light"):
		return uiFontLight, FontStyleRegular
	case style == FontStyleBold || strings.Contains(family, "Semib"):
		return uiFontSemi, FontStyleRegular
	}
	return uiFont, style
}

func uiCovers(s string) bool {
next:
	for _, r := range s {
		if r == '\n' {
			continue
		}
		for _, g := range uiRanges {
			if r >= g[0] && r <= g[1] {
				continue next
			}
		}
		return false
	}
	return true
}

var gCloneStringFormat = gdiplus.NewProc("GdipCloneStringFormat")

// tightFormat: como cachedFormat, pero sin el aire extra que GDI+ mete entre
// letras y a los lados del texto. text() repone el margen de los lados.
func tightFormat(flags uintptr, h, v int) uintptr {
	k := 1<<40 | uint64(flags)<<8 | uint64(h)<<4 | uint64(v)
	if f, ok := fmtCache[k]; ok {
		return f
	}
	var f uintptr
	gCloneStringFormat.Call(typographicFormat(), uintptr(unsafe.Pointer(&f)))
	if f == 0 {
		return cachedFormat(flags, h, v)
	}
	gSetStringFormatFlags.Call(f, flags|0x4) // NoFitBlackBox
	gSetStringFormatAlign.Call(f, uintptr(h))
	gSetStringFormatLineAlign.Call(f, uintptr(v))
	gSetStringFormatTrimming.Call(f, 3) // EllipsisCharacter
	fmtCache[k] = f
	return f
}

// vecIcon dibuja un ícono de 24×24 con trazo redondeado del tamaño pedido.
func (c *Canvas) vecIcon(lines [][]PointF, x, y, s float32, col uint32) {
	k := s / 24
	var path uintptr
	gCreatePath.Call(0, uintptr(unsafe.Pointer(&path)))
	if path == 0 {
		return
	}
	defer gDeletePath.Call(path)
	pts := make([]PointF, 0, 64)
	for _, l := range lines {
		pts = pts[:0]
		for _, p := range l {
			pts = append(pts, PointF{x + p.X*k, y + p.Y*k})
		}
		gStartPathFigure.Call(path)
		gAddPathLine2.Call(path, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)))
	}
	pen := newPen(col, max(1.3, 1.75*k))
	if pen == 0 {
		return
	}
	gSetPenStartCap.Call(pen, 2)
	gSetPenEndCap.Call(pen, 2)
	gSetPenLineJoin.Call(pen, 2)
	gDrawPath.Call(c.g, pen, path)
	gDeletePen.Call(pen)
}
