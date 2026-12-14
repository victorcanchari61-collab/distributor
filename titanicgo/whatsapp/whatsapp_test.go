package whatsapp

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// conexionFalsa hace de whatsmeow: nada sale a WhatsApp.
type conexionFalsa struct {
	mu          sync.Mutex
	vinculada   bool
	oyente      Oyente
	conexiones  int
	enviados    []string
	sinWhatsApp map[string]bool
	desvinculos int
}

func (f *conexionFalsa) Vinculada() bool { f.mu.Lock(); defer f.mu.Unlock(); return f.vinculada }

func (f *conexionFalsa) Conectar(o Oyente) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.oyente = o
	f.conexiones++
	return nil
}

func (f *conexionFalsa) ExisteEnWhatsApp(_ context.Context, numero string) (string, bool, error) {
	return numero + "@s.whatsapp.net", !f.sinWhatsApp[numero], nil
}

func (f *conexionFalsa) Enviar(_ context.Context, jid, texto string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.enviados = append(f.enviados, jid+"|"+texto)
	return nil
}

func (f *conexionFalsa) Desvincular(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.vinculada = false
	f.desvinculos++
	return nil
}

func (f *conexionFalsa) Desconectar() {}

func (f *conexionFalsa) ultimo() Oyente { f.mu.Lock(); defer f.mu.Unlock(); return f.oyente }

func (f *conexionFalsa) mensajes() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.enviados...)
}

func nuevoConFalsa(f *conexionFalsa) *Servicio {
	return Nuevo(func() (Conexion, error) { return f, nil }, 0, 200*time.Millisecond)
}

func esperar(t *testing.T, cond func() bool) {
	t.Helper()
	for limite := time.Now().Add(2 * time.Second); time.Now().Before(limite); time.Sleep(5 * time.Millisecond) {
		if cond() {
			return
		}
	}
	t.Fatal("no pasó a tiempo")
}

func TestNumeroNormalizaTelefonosPeruanos(t *testing.T) {
	casos := map[string]string{
		"987654321":       "51987654321",
		"51987654321":     "51987654321",
		"+51 987-654-321": "51987654321",
		"014567890":       "",
		"12345":           "",
		"":                "",
	}
	for entrada, esperado := range casos {
		got, ok := Numero(entrada)
		if got != esperado || ok != (esperado != "") {
			t.Errorf("Numero(%q) = %q, %v; quería %q", entrada, got, ok, esperado)
		}
	}
}

func TestSinVincularElPanelPideQRYSePuedeVincular(t *testing.T) {
	f := &conexionFalsa{}
	s := nuevoConFalsa(f)

	if e := s.Estado(); e.Estado != Desconectado || f.conexiones != 1 {
		t.Fatalf("estado %+v, conexiones %d", e, f.conexiones)
	}
	f.ultimo().QR("2@codigo")
	if e := s.Estado(); e.Estado != EsperandoQR || e.QR != "2@codigo" {
		t.Fatalf("estado %+v", e)
	}
	if f.conexiones != 1 {
		t.Fatalf("volvió a conectar mientras esperaba el QR: %d", f.conexiones)
	}

	f.mu.Lock()
	f.vinculada = true
	f.mu.Unlock()
	f.ultimo().Conectado()
	if e := s.Estado(); e.Estado != Conectado || e.QR != "" {
		t.Fatalf("estado %+v", e)
	}
}

func TestSinVincularNoSeConectaPorSuCuentaNiEncola(t *testing.T) {
	f := &conexionFalsa{}
	s := nuevoConFalsa(f)

	s.Mantener()
	if f.conexiones != 0 {
		t.Fatal("pidió un QR sin que nadie lo mire")
	}
	if err := s.Encolar("987654321", "hola"); !errors.Is(err, ErrSinVincular) {
		t.Fatalf("err = %v", err)
	}
	if err := s.Encolar("12", "hola"); !errors.Is(err, ErrTelefono) {
		t.Fatalf("err = %v", err)
	}
}

func TestLaColaMandaEnOrdenYSaltaLosQueNoTienenWhatsApp(t *testing.T) {
	f := &conexionFalsa{vinculada: true, sinWhatsApp: map[string]bool{"51911111111": true}}
	s := nuevoConFalsa(f)

	s.Mantener()
	f.ultimo().Conectado()
	for _, tel := range []string{"987654321", "911111111", "+51 922 222 222"} {
		if err := s.Encolar(tel, "hola "+tel); err != nil {
			t.Fatal(err)
		}
	}
	esperar(t, func() bool { return len(f.mensajes()) == 2 && s.Estado().EnCola == 0 })
	m := f.mensajes()
	if m[0] != "51987654321@s.whatsapp.net|hola 987654321" || m[1] != "51922222222@s.whatsapp.net|hola +51 922 222 222" {
		t.Fatalf("enviados %q", m)
	}
}

func TestUnMensajeEsperaQueVuelvaLaConexion(t *testing.T) {
	f := &conexionFalsa{vinculada: true}
	s := nuevoConFalsa(f)

	if err := s.Encolar("987654321", "hola"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
	if len(f.mensajes()) != 0 {
		t.Fatal("mandó sin conexión")
	}
	f.ultimo().Conectado()
	esperar(t, func() bool { return len(f.mensajes()) == 1 })
}

func TestDesvincularBorraLaSesionYPideOtroQR(t *testing.T) {
	f := &conexionFalsa{vinculada: true}
	s := nuevoConFalsa(f)
	s.Mantener()
	viejo := f.ultimo()
	viejo.Conectado()

	if err := s.Desvincular(context.Background()); err != nil {
		t.Fatal(err)
	}
	if f.desvinculos != 1 || f.conexiones != 2 {
		t.Fatalf("desvínculos %d, conexiones %d", f.desvinculos, f.conexiones)
	}
	// Un aviso tardío de la conexión anterior no cambia nada.
	viejo.Conectado()
	if e := s.Estado(); e.Estado != Desconectado {
		t.Fatalf("estado %+v", e)
	}
	f.ultimo().QR("2@nuevo")
	if e := s.Estado(); e.Estado != EsperandoQR {
		t.Fatalf("estado %+v", e)
	}
}

func TestSesionCerradaDesdeElTelefonoSeBorra(t *testing.T) {
	f := &conexionFalsa{vinculada: true}
	s := nuevoConFalsa(f)
	s.Mantener()
	f.ultimo().Conectado()

	f.ultimo().SesionInvalida()
	esperar(t, func() bool { return !f.Vinculada() })
	if e := s.Estado(); e.Estado != Desconectado || f.conexiones != 2 {
		t.Fatalf("estado %+v, conexiones %d", e, f.conexiones)
	}
}

func TestSiNoAbreLaSesionDiceSinServicioYEsperaAntesDeReintentar(t *testing.T) {
	intentos := 0
	s := Nuevo(func() (Conexion, error) { intentos++; return nil, errors.New("disco lleno") }, 0, time.Millisecond)

	e := s.Estado()
	if e.Estado != SinServicio || e.Error != "disco lleno" {
		t.Fatalf("estado %+v", e)
	}
	s.Estado()
	if intentos != 1 {
		t.Fatalf("reintentó sin esperar: %d", intentos)
	}
	if err := s.Encolar("987654321", "hola"); err == nil {
		t.Fatal("encoló sin sesión")
	}
	if err := s.Desvincular(context.Background()); err == nil {
		t.Fatal("desvinculó sin sesión")
	}
}

func TestLaFabricaRealNoConectaEnPruebas(t *testing.T) {
	if _, err := fabricaReal(); err == nil {
		t.Fatal("la sesión real se abrió en una prueba")
	}
}
