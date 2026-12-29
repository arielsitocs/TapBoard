//go:build windows

package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// Un config.json con un error de sintaxis se rescata en vez de perderse.
func TestBrokenConfigKept(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	c := defaultConfig()
	c.Botones[0] = BotonP2{Tipo: "url", Ruta: "https://ejemplo.cl", Nombre: "MIO"}
	saveConfig(c)
	good, _ := os.ReadFile(configPath())
	os.WriteFile(configPath(), bytes.Replace(good, []byte(`"monitor": 0,`), []byte(`"monitor": 0`), 1), 0o644)
	saveConfig(loadConfig()) // como al arrancar
	if !configBroken {
		t.Error("no avisó del error")
	}
	if b, _ := os.ReadFile(brokenConfigPath()); !strings.Contains(string(b), "MIO") {
		t.Error("se perdieron los botones del usuario")
	}
	// con marca BOM se lee normal
	os.WriteFile(configPath(), append([]byte("\xEF\xBB\xBF"), good...), 0o644)
	if c := loadConfig(); configBroken || c.Botones[0].Nombre != "MIO" {
		t.Error("no leyó un archivo con BOM")
	}
}

func TestToggleMode(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	cfg = defaultConfig()
	for _, want := range []string{"hublight", "hubdark"} {
		applyPalette()
		toggleHubMode()
		if cfg.Theme != want || loadConfig().Theme != want {
			t.Errorf("quedó en %s, esperaba %s", cfg.Theme, want)
		}
	}
}

// La página automática también se aplica con el panel en reposo.
func TestAutoPageWhileIdle(t *testing.T) {
	lastFg, _, _ = user32.NewProc("GetShellWindow").Call()
	exe := fgExe()
	if exe == "" || exe == "-" {
		t.Skip("sin escritorio")
	}
	cfg = defaultConfig()
	cfg.AppPages = []AppPage{{Exe: exe, Page: 2}}
	page, autoLastExe, autoActive = 0, "", false
	defer func() { page, autoLastExe, autoActive, idle, plOpen, lastFg = 0, "", false, false, false, 0 }()
	plOpen = true
	checkAutoPage()
	if page != 0 {
		t.Error("interrumpió al usuario")
	}
	plOpen, idle = false, true
	checkAutoPage()
	if page != 1 {
		t.Errorf("quedó en la página %d", page)
	}
}

// Una base a medio escribir devuelve error, no cierra la app.
func TestTornNotificationDB(t *testing.T) {
	p := make([]byte, 4096)
	copy(p, "SQLite format 3\x00")
	p[16], p[17] = 0x10, 0x00
	p[100] = 0x0D
	p[104] = 1                                                                                // una fila...
	p[108], p[109] = 0x0F, 0x00                                                               // ...en 0x0F00
	copy(p[0x0F00:], []byte{20, 1, 10, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}) // largo absurdo
	f := t.TempDir() + "/w.db"
	os.WriteFile(f, p, 0o644)
	if _, last, err := readWhatsApp(f, 7); err == nil || last != 7 {
		t.Errorf("esperaba error y last=7: %v %d", err, last)
	}
}
