package tiemporeal

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"time"
)

// Mensaje es el sobre JSON de todos los eventos del servidor.
type Mensaje struct {
	Tipo  string    `json:"tipo"`
	Hora  time.Time `json:"hora"`
	Datos any       `json:"datos"`
}

// Parámetros de las conexiones.
const (
	TamanoBufferCliente = 32
	PlazoEscritura      = 5 * time.Second
	IntervaloPing       = 25 * time.Second
	PlazoLectura        = 60 * time.Second
)

// Cliente es una suscripción al Hub. El Hub es el único que cierra enviar.
type Cliente struct {
	Rol     string
	enviar  chan []byte
	control chan Frame
	cerrado chan struct{}
}

// NuevoCliente crea un cliente con su canal de envío con búfer.
func NuevoCliente(rol string, buffer int) *Cliente {
	return &Cliente{
		Rol:     rol,
		enviar:  make(chan []byte, buffer),
		control: make(chan Frame, 4),
		cerrado: make(chan struct{}),
	}
}

// Recibir devuelve el canal por el que llegan los mensajes serializados.
func (c *Cliente) Recibir() <-chan []byte {
	return c.enviar
}

type difusion struct {
	datos   []byte
	soloRol string
}

// Hub mantiene los clientes y difunde mensajes. Todo su estado lo maneja
// una única goroutine (Ejecutar), que se comunica por canales.
type Hub struct {
	registrar    chan *Cliente
	desregistrar chan *Cliente
	difundir     chan difusion
	clientes     map[*Cliente]bool
	conectados   atomic.Int64
	descartados  atomic.Int64
	ahora        func() time.Time
}

// NuevoHub crea un Hub; debe iniciarse con Ejecutar.
func NuevoHub() *Hub {
	return &Hub{
		registrar:    make(chan *Cliente),
		desregistrar: make(chan *Cliente),
		difundir:     make(chan difusion, 256),
		clientes:     make(map[*Cliente]bool),
		ahora:        time.Now,
	}
}

// Ejecutar procesa registros, bajas y difusiones hasta que ctx termina.
func (h *Hub) Ejecutar(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			for c := range h.clientes {
				h.eliminar(c)
			}
			return

		case c := <-h.registrar:
			h.clientes[c] = true
			h.conectados.Store(int64(len(h.clientes)))

		case c := <-h.desregistrar:
			if h.clientes[c] {
				h.eliminar(c)
			}

		case d := <-h.difundir:
			for c := range h.clientes {
				if d.soloRol != "" && c.Rol != d.soloRol {
					continue
				}

				select {
				case c.enviar <- d.datos:
				default:
					// Cliente lento: se descarta para no frenar al resto.
					h.descartados.Add(1)
					h.eliminar(c)
				}
			}
		}
	}
}

func (h *Hub) eliminar(c *Cliente) {
	delete(h.clientes, c)
	close(c.enviar)
	h.conectados.Store(int64(len(h.clientes)))
}

// Registrar agrega un cliente. Devuelve false si el Hub ya terminó.
func (h *Hub) Registrar(ctx context.Context, c *Cliente) bool {
	select {
	case h.registrar <- c:
		return true
	case <-ctx.Done():
		return false
	}
}

// Desregistrar elimina un cliente (idempotente).
func (h *Hub) Desregistrar(ctx context.Context, c *Cliente) {
	select {
	case h.desregistrar <- c:
	case <-ctx.Done():
	}
}

// Difundir serializa y encola un mensaje. Si soloRol no está vacío, solo lo
// reciben los clientes de ese rol. Nunca bloquea: si la cola está llena el
// mensaje se descarta y devuelve false.
func (h *Hub) Difundir(tipo string, datos any, soloRol string) bool {
	contenido, err := json.Marshal(Mensaje{Tipo: tipo, Hora: h.ahora().UTC(), Datos: datos})
	if err != nil {
		return false
	}

	select {
	case h.difundir <- difusion{datos: contenido, soloRol: soloRol}:
		return true
	default:
		return false
	}
}

// Conectados devuelve la cantidad de clientes registrados.
func (h *Hub) Conectados() int {
	return int(h.conectados.Load())
}

// Descartados devuelve cuántos clientes lentos se han desconectado.
func (h *Hub) Descartados() int {
	return int(h.descartados.Load())
}

// Atender registra la conexión y bloquea hasta que se cierra. Usa una
// goroutine de escritura (única dueña de las escrituras) y lee en la
// goroutine actual los frames del cliente (ping, pong, cierre).
func (h *Hub) Atender(ctx context.Context, conn *Conexion, rol string) {
	h.AtenderHasta(ctx, conn, rol, time.Time{})
}

// AtenderHasta es Atender con vencimiento: al llegar a vence (la expiración
// del token) el servidor cierra la conexión con el código 1008. Un vence cero
// no impone límite.
func (h *Hub) AtenderHasta(ctx context.Context, conn *Conexion, rol string, vence time.Time) {
	cliente := NuevoCliente(rol, TamanoBufferCliente)
	if !h.Registrar(ctx, cliente) {
		_ = conn.Escribir(OpCierre, PayloadCierre(CierreSinRespuesta, "servidor detenido"), PlazoEscritura)
		conn.Cerrar()
		return
	}

	terminoEscritura := make(chan struct{})
	go func() {
		defer close(terminoEscritura)
		escribir(conn, cliente)
	}()

	if !vence.IsZero() {
		// El escritor envía el cierre y cierra el socket, lo que termina leer().
		vencimiento := time.AfterFunc(time.Until(vence), func() {
			enviarControl(cliente, Frame{Opcode: OpCierre, Payload: PayloadCierre(CierrePolitica, "token vencido")})
		})
		defer vencimiento.Stop()
	}

	leer(conn, cliente)

	// La lectura terminó: avisar al escritor y quitar el cliente del Hub.
	close(cliente.cerrado)
	h.Desregistrar(ctx, cliente)
	<-terminoEscritura
}

func escribir(conn *Conexion, c *Cliente) {
	defer conn.Cerrar()

	ping := time.NewTicker(IntervaloPing)
	defer ping.Stop()

	for {
		select {
		case datos, ok := <-c.enviar:
			if !ok {
				// El Hub cerró el canal (cliente lento o apagado). Si la
				// lectura ya encoló un cierre propio, se envía ese.
				if !escribirControlPendiente(conn, c) {
					_ = conn.Escribir(OpCierre, PayloadCierre(CierreSinRespuesta, "cliente desconectado"), PlazoEscritura)
				}
				return
			}
			if conn.Escribir(OpTexto, datos, PlazoEscritura) != nil {
				return
			}

		case frame := <-c.control:
			if conn.Escribir(frame.Opcode, frame.Payload, PlazoEscritura) != nil {
				return
			}
			if frame.Opcode == OpCierre {
				return
			}

		case <-ping.C:
			if conn.Escribir(OpPing, nil, PlazoEscritura) != nil {
				return
			}

		case <-c.cerrado:
			// Enviar una respuesta de cierre pendiente antes de salir.
			escribirControlPendiente(conn, c)
			return
		}
	}
}

// escribirControlPendiente envía el frame de control encolado, si existe.
func escribirControlPendiente(conn *Conexion, c *Cliente) bool {
	select {
	case frame := <-c.control:
		_ = conn.Escribir(frame.Opcode, frame.Payload, PlazoEscritura)
		return true
	default:
		return false
	}
}

func leer(conn *Conexion, c *Cliente) {
	for {
		frame, err := conn.Leer(PlazoLectura)
		if err != nil {
			codigo := CierreProtocolo
			if err == ErrFrameMuyGrande {
				codigo = CierreMuyGrande
			}
			if err == ErrFrameSinMascara || err == ErrFrameMuyGrande || err == ErrControlInvalido {
				enviarControl(c, Frame{Opcode: OpCierre, Payload: PayloadCierre(codigo, err.Error())})
			}
			return
		}

		switch frame.Opcode {
		case OpPing:
			enviarControl(c, Frame{Opcode: OpPong, Payload: frame.Payload})
		case OpCierre:
			// Responder el cierre con el mismo código (RFC 6455, 5.5.1).
			respuesta := PayloadCierre(CierreNormal, "")
			if len(frame.Payload) >= 2 {
				respuesta = frame.Payload[:2]
			}
			enviarControl(c, Frame{Opcode: OpCierre, Payload: respuesta})
			return
		default:
			// Pong, texto y binario no requieren acción: el servidor solo
			// difunde eventos.
		}
	}
}

func enviarControl(c *Cliente, f Frame) {
	select {
	case c.control <- f:
	default:
	}
}
