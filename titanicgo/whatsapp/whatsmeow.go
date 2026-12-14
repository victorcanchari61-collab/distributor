package whatsapp

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
	_ "modernc.org/sqlite"
)

// sesion es la conexión real, con whatsmeow. Las credenciales van en un SQLite propio (whatsmeow solo guarda en
// SQLite o Postgres, no en MySQL), con el driver en Go puro para no depender de cgo al compilar.
type sesion struct {
	contenedor *sqlstore.Container

	mu      sync.Mutex
	cliente *whatsmeow.Client
}

var versionAlDia sync.Once

// AbrirSesion abre (o crea) la sesión guardada en dir. No se conecta a nada.
func AbrirSesion(dir string) (Conexion, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	ruta := filepath.ToSlash(filepath.Join(dir, "sesion.db"))
	dsn := "file:" + ruta + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)"

	ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelar()
	contenedor, err := sqlstore.New(ctx, "sqlite", dsn, waLog.Noop)
	if err != nil {
		return nil, fmt.Errorf("abrir %s: %w", ruta, err)
	}
	store.DeviceProps.Os = proto.String("Titanic D")

	s := &sesion{contenedor: contenedor}
	if s.cliente, err = s.nuevoCliente(ctx); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *sesion) nuevoCliente(ctx context.Context) (*whatsmeow.Client, error) {
	dispositivo, err := s.contenedor.GetFirstDevice(ctx)
	if err != nil {
		return nil, err
	}
	return whatsmeow.NewClient(dispositivo, waLog.Stdout("WhatsApp", "WARN", false)), nil
}

func (s *sesion) actual() *whatsmeow.Client {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cliente
}

func (s *sesion) Vinculada() bool { return s.actual().Store.ID != nil }

func (s *sesion) Conectar(o Oyente) error {
	c := s.actual()
	c.RemoveEventHandlers()
	c.AddEventHandler(func(evento any) {
		switch evento.(type) {
		case *events.Connected:
			o.Conectado()
		case *events.Disconnected:
			o.Desconectado()
		case *events.LoggedOut:
			o.SesionInvalida()
		case *events.StreamReplaced, *events.ConnectFailure, *events.ClientOutdated, *events.TemporaryBan:
			o.Caida()
		}
	})

	// WhatsApp rechaza las versiones viejas de WhatsApp Web: se pide la vigente; si no se puede, va la de whatsmeow.
	versionAlDia.Do(func() {
		ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelar()
		if v, err := whatsmeow.GetLatestVersion(ctx, http.DefaultClient); err == nil && v != nil {
			store.SetWAVersion(*v)
		} else if err != nil {
			slog.Warn("WhatsApp: no se pudo consultar la versión de WhatsApp Web", "error", err)
		}
	})

	if c.Store.ID == nil {
		codigos, err := c.GetQRChannel(context.Background())
		if err != nil {
			return err
		}
		go func() {
			for item := range codigos {
				switch item.Event {
				case whatsmeow.QRChannelEventCode:
					o.QR(item.Code)
				case whatsmeow.QRChannelSuccess.Event:
					// Lo siguiente es Connected.
				default:
					o.Caida()
				}
			}
		}()
	}
	return c.Connect()
}

func (s *sesion) ExisteEnWhatsApp(ctx context.Context, numero string) (string, bool, error) {
	r, err := s.actual().IsOnWhatsApp(ctx, []string{"+" + numero})
	if err != nil || len(r) == 0 {
		return "", false, err
	}
	return r[0].JID.String(), r[0].IsIn, nil
}

func (s *sesion) Enviar(ctx context.Context, jid, texto string) error {
	destino, err := types.ParseJID(jid)
	if err != nil {
		return err
	}
	_, err = s.actual().SendMessage(ctx, destino, &waE2E.Message{Conversation: proto.String(texto)})
	return err
}

func (s *sesion) Desvincular(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.cliente
	c.RemoveEventHandlers()
	if c.IsLoggedIn() {
		// Si falla (ya estaba caída), igual se borran las credenciales.
		_ = c.Logout(ctx)
	}
	c.Disconnect()
	if c.Store.ID != nil {
		if err := c.Store.Delete(ctx); err != nil {
			return err
		}
	}
	nuevo, err := s.nuevoCliente(ctx)
	if err != nil {
		return err
	}
	s.cliente = nuevo
	return nil
}

func (s *sesion) Desconectar() {
	c := s.actual()
	c.RemoveEventHandlers()
	c.Disconnect()
}
