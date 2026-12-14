// Package whatsapp es el WhatsApp de la empresa, dentro del mismo servidor (antes era whatsapp-service/, en Node con
// Baileys): el celular vinculado por QR, la sesión guardada, la reconexión y una cola que manda un mensaje a la vez,
// con pausa entre uno y otro. Nunca bloquea ni tumba una petición: si no está vinculado, lo dice y sigue.
package whatsapp

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	laravel "go.laravel.com"
)

// Los estados que muestra el panel (WhatsAppEmpresa.tsx).
const (
	Conectado    = "conectado"
	EsperandoQR  = "esperando-qr"
	Desconectado = "desconectado"
	SinServicio  = "sin-servicio"
)

var (
	ErrTelefono    = errors.New("El teléfono no es válido para WhatsApp")
	ErrSinVincular = errors.New("WhatsApp no está vinculado: escanea el QR en Configuración > Empresa")
)

// Oyente recibe lo que pasa con la conexión. La conexión lo llama desde sus propias goroutines.
type Oyente interface {
	QR(codigo string)
	Conectado()
	Desconectado()
	// Caida: la conexión se cerró y no se reintenta sola (QR vencido, sesión abierta en otro lado, versión vieja).
	Caida()
	// SesionInvalida: la cerraron desde el teléfono; las credenciales guardadas ya no sirven.
	SesionInvalida()
}

// Conexion es lo que se usa de whatsmeow. En las pruebas se cambia por una falsa: nada sale a WhatsApp.
type Conexion interface {
	Vinculada() bool
	// Conectar no espera a que conecte: lo que pase después llega al oyente.
	Conectar(o Oyente) error
	// ExisteEnWhatsApp devuelve el JID con el que se le escribe al número.
	ExisteEnWhatsApp(ctx context.Context, numero string) (jid string, existe bool, err error)
	Enviar(ctx context.Context, jid, texto string) error
	// Desvincular cierra la sesión en el teléfono si se puede y borra las credenciales: lo siguiente es un QR nuevo.
	Desvincular(ctx context.Context) error
	Desconectar()
}

// Fabrica abre la sesión guardada (o una vacía). Se llama una sola vez, la primera vez que hace falta.
type Fabrica func() (Conexion, error)

// Estado es cómo está el WhatsApp de la empresa.
type Estado struct {
	Estado string
	EnCola int
	QR     string
	Error  string
}

type mensaje struct {
	numero, texto string
}

// Servicio es la sesión de WhatsApp del proceso con su cola de envío.
type Servicio struct {
	fabrica Fabrica
	// pausa entre mensajes: enviar en ráfaga es lo que dispara los baneos.
	pausa time.Duration
	// espera es cuánto aguarda un mensaje a que vuelva la conexión antes de darse por perdido.
	espera time.Duration
	log    *slog.Logger

	mu         sync.Mutex
	conexion   Conexion
	activa     bool // se llamó a Conectar y la conexión no se cayó del todo
	generacion int  // descarta avisos de una conexión anterior
	estado     string
	qr         string
	falla      string
	intentos   int
	reintento  time.Time
	cola       []mensaje
	trabajando bool
}

func Nuevo(fabrica Fabrica, pausa, espera time.Duration) *Servicio {
	return &Servicio{fabrica: fabrica, pausa: pausa, espera: espera, estado: Desconectado, log: slog.Default()}
}

var (
	porDefecto *Servicio
	unaVez     sync.Once
	cambio     sync.Mutex
)

// Default es la sesión del proceso. Recién se abre cuando alguien la usa (el panel, un envío o Tick).
func Default() *Servicio {
	cambio.Lock()
	defer cambio.Unlock()
	unaVez.Do(func() {
		if porDefecto == nil {
			porDefecto = Nuevo(fabricaReal, pausaConfigurada(), 2*time.Minute)
		}
	})
	return porDefecto
}

// Usar cambia la sesión del proceso (en las pruebas, por una con conexión falsa). Devuelve cómo volver a la anterior.
func Usar(s *Servicio) (restaurar func()) {
	cambio.Lock()
	defer cambio.Unlock()
	unaVez.Do(func() {})
	anterior := porDefecto
	porDefecto = s
	return func() {
		cambio.Lock()
		defer cambio.Unlock()
		porDefecto = anterior
	}
}

// Tick mantiene viva la sesión vinculada desde que arranca el servidor: si se cayó, vuelve a conectar. Sin
// vincular no hace nada (el QR se pide recién cuando alguien abre el panel).
var Tick = laravel.Tick{
	Name:        "whatsapp",
	Every:       time.Minute,
	Immediately: true,
	When:        func(h laravel.Host) bool { return h.IsServer() },
	Run: func(context.Context) error {
		Default().Mantener()
		return nil
	},
}

func fabricaReal() (Conexion, error) {
	if testing.Testing() {
		return nil, errors.New("WhatsApp está apagado en las pruebas")
	}
	dir := os.Getenv("WHATSAPP_DIR")
	if dir == "" {
		dir = "storage/whatsapp"
	}
	return AbrirSesion(dir)
}

func pausaConfigurada() time.Duration {
	if ms, err := strconv.Atoi(os.Getenv("WHATSAPP_DELAY_MS")); err == nil && ms >= 0 {
		return time.Duration(ms) * time.Millisecond
	}
	return 4 * time.Second
}

var noDigitos = regexp.MustCompile(`\D`)

// Numero normaliza un teléfono peruano a como lo espera WhatsApp: "987654321", "51987654321" y "+51 987-654-321"
// quedan en "51987654321". Rechaza fijos y basura.
func Numero(telefono string) (string, bool) {
	n := noDigitos.ReplaceAllString(telefono, "")
	if len(n) == 9 && strings.HasPrefix(n, "9") {
		n = "51" + n
	}
	if len(n) < 11 || len(n) > 15 {
		return "", false
	}
	return n, true
}

// Estado es lo que ve el panel. Si nadie está conectado, mirarlo arranca la conexión (y con ella el QR).
func (s *Servicio) Estado() Estado {
	s.asegurar(true)
	s.mu.Lock()
	defer s.mu.Unlock()
	return Estado{Estado: s.estado, EnCola: len(s.cola), QR: s.qr, Error: s.falla}
}

// Mantener reconecta una sesión vinculada que se cayó. No pide QR.
func (s *Servicio) Mantener() { s.asegurar(false) }

// Encolar deja el mensaje en la cola, que lo manda en su turno. Solo falla si el teléfono no sirve o no hay sesión.
func (s *Servicio) Encolar(telefono, texto string) error {
	numero, ok := Numero(telefono)
	if !ok {
		return ErrTelefono
	}
	s.asegurar(false)

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.conexion == nil {
		return errors.New("No se pudo abrir la sesión de WhatsApp en el servidor")
	}
	if !s.conexion.Vinculada() {
		return ErrSinVincular
	}
	s.cola = append(s.cola, mensaje{numero: numero, texto: texto})
	if !s.trabajando {
		s.trabajando = true
		go s.procesar()
	}
	return nil
}

// Desvincular cierra la sesión y borra las credenciales; enseguida aparece un QR nuevo. Lo pendiente se descarta.
func (s *Servicio) Desvincular(ctx context.Context) error {
	s.asegurar(false)
	s.mu.Lock()
	c := s.conexion
	if c == nil {
		s.mu.Unlock()
		return errors.New(s.falla)
	}
	s.cola = nil
	s.generacion++
	s.activa = false
	s.estado = Desconectado
	s.qr = ""
	s.intentos = 0
	s.reintento = time.Time{}
	s.mu.Unlock()

	c.Desconectar()
	if err := c.Desvincular(ctx); err != nil {
		return err
	}
	s.asegurar(true)
	return nil
}

func (s *Servicio) asegurar(conQR bool) {
	s.mu.Lock()
	if time.Now().Before(s.reintento) {
		s.mu.Unlock()
		return
	}
	if s.conexion == nil {
		c, err := s.fabrica()
		if err != nil {
			s.estado = SinServicio
			s.falla = err.Error()
			s.programarReintento()
			s.mu.Unlock()
			s.log.Warn("WhatsApp: no se pudo abrir la sesión", "error", err)
			return
		}
		s.conexion = c
		s.estado = Desconectado
		s.falla = ""
	}
	if s.activa || (!conQR && !s.conexion.Vinculada()) {
		s.mu.Unlock()
		return
	}
	s.activa = true
	s.generacion++
	o := &oyente{s: s, generacion: s.generacion}
	c := s.conexion
	s.mu.Unlock()

	if err := c.Conectar(o); err != nil {
		s.log.Warn("WhatsApp: no se pudo conectar", "error", err)
		o.Caida()
	}
}

// programarReintento espera 2 s, 4 s, 8 s… hasta 1 minuto entre intentos fallidos, para no martillar a WhatsApp.
func (s *Servicio) programarReintento() {
	espera := min(time.Minute, 2*time.Second<<min(s.intentos, 5))
	s.intentos++
	s.reintento = time.Now().Add(espera)
}

func (s *Servicio) procesar() {
	defer func() {
		if p := recover(); p != nil {
			s.log.Error("WhatsApp: la cola se detuvo", "panic", p)
			s.mu.Lock()
			s.trabajando = false
			s.mu.Unlock()
		}
	}()
	for {
		s.mu.Lock()
		if len(s.cola) == 0 {
			s.trabajando = false
			s.mu.Unlock()
			return
		}
		m := s.cola[0]
		s.cola = s.cola[1:]
		s.mu.Unlock()

		if err := s.enviar(m); err != nil {
			s.log.Warn("WhatsApp: no se envió", "numero", m.numero, "error", err)
		}
		time.Sleep(s.pausa)
	}
}

func (s *Servicio) enviar(m mensaje) error {
	c, err := s.esperarConexion()
	if err != nil {
		return err
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelar()
	jid, existe, err := c.ExisteEnWhatsApp(ctx, m.numero)
	if err != nil {
		return err
	}
	if !existe {
		return errors.New("El número no tiene WhatsApp")
	}
	return c.Enviar(ctx, jid, m.texto)
}

func (s *Servicio) esperarConexion() (Conexion, error) {
	limite := time.Now().Add(s.espera)
	for {
		s.mu.Lock()
		c, estado := s.conexion, s.estado
		s.mu.Unlock()
		if estado == Conectado && c != nil {
			return c, nil
		}
		if !time.Now().Before(limite) {
			return nil, errors.New("WhatsApp no está conectado")
		}
		s.Mantener()
		time.Sleep(min(500*time.Millisecond, s.espera))
	}
}

// oyente pasa al servicio los avisos de una conexión, mientras siga siendo la vigente.
type oyente struct {
	s          *Servicio
	generacion int
}

func (o *oyente) con(f func(s *Servicio)) {
	o.s.mu.Lock()
	defer o.s.mu.Unlock()
	if o.generacion == o.s.generacion {
		f(o.s)
	}
}

func (o *oyente) QR(codigo string) {
	o.con(func(s *Servicio) {
		s.estado, s.qr, s.intentos = EsperandoQR, codigo, 0
	})
}

func (o *oyente) Conectado() {
	o.con(func(s *Servicio) {
		s.estado, s.qr, s.intentos, s.reintento = Conectado, "", 0, time.Time{}
	})
}

func (o *oyente) Desconectado() {
	o.con(func(s *Servicio) { s.estado = Desconectado })
}

func (o *oyente) Caida() {
	o.con(func(s *Servicio) {
		s.estado, s.qr, s.activa = Desconectado, "", false
		s.programarReintento()
	})
}

func (o *oyente) SesionInvalida() {
	var c Conexion
	o.con(func(s *Servicio) {
		s.generacion++
		s.estado, s.qr, s.activa, s.intentos = Desconectado, "", false, 0
		c = s.conexion
	})
	if c == nil {
		return
	}
	// Se borra la sesión vencida; en el panel aparece el QR para escanear otra vez.
	go func() {
		ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancelar()
		c.Desconectar()
		if err := c.Desvincular(ctx); err != nil {
			o.s.log.Warn("WhatsApp: no se pudo borrar la sesión vencida", "error", err)
		}
	}()
}
