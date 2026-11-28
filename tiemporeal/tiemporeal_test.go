package tiemporeal

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestClaveAceptacionRFC6455(t *testing.T) {
	// Ejemplo de RFC 6455, sección 1.3.
	if got := ClaveAceptacion("dGhlIHNhbXBsZSBub25jZQ=="); got != "s3pPLMBiTxaQ9kYGzzhZRbK+xOo=" {
		t.Fatalf("Sec-WebSocket-Accept incorrecto: %s", got)
	}
}

func TestValidarHandshake(t *testing.T) {
	valida := func() *http.Request {
		r := httptest.NewRequest(http.MethodGet, "/ws", nil)
		r.Header.Set("Connection", "keep-alive, Upgrade")
		r.Header.Set("Upgrade", "websocket")
		r.Header.Set("Sec-WebSocket-Version", "13")
		r.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
		return r
	}

	if _, err := ValidarHandshake(valida()); err != nil {
		t.Fatalf("handshake válido rechazado: %v", err)
	}

	casos := map[string]func(*http.Request){
		"sin upgrade":    func(r *http.Request) { r.Header.Del("Upgrade") },
		"sin connection": func(r *http.Request) { r.Header.Set("Connection", "keep-alive") },
		"versión 8":      func(r *http.Request) { r.Header.Set("Sec-WebSocket-Version", "8") },
		"clave corta":    func(r *http.Request) { r.Header.Set("Sec-WebSocket-Key", "YWJj") },
		"método POST":    func(r *http.Request) { r.Method = http.MethodPost },
	}

	for nombre, modificar := range casos {
		r := valida()
		modificar(r)
		if _, err := ValidarHandshake(r); err == nil {
			t.Errorf("%s: se esperaba error", nombre)
		}
	}
}

// frameCliente construye un frame enmascarado, como lo envía un navegador.
func frameCliente(opcode byte, payload []byte, enmascarar bool) []byte {
	var b bytes.Buffer
	b.WriteByte(0x80 | opcode)

	bitMascara := byte(0)
	if enmascarar {
		bitMascara = 0x80
	}

	n := len(payload)
	switch {
	case n <= 125:
		b.WriteByte(bitMascara | byte(n))
	case n <= 0xFFFF:
		b.WriteByte(bitMascara | 126)
		binary.Write(&b, binary.BigEndian, uint16(n))
	default:
		b.WriteByte(bitMascara | 127)
		binary.Write(&b, binary.BigEndian, uint64(n))
	}

	if !enmascarar {
		b.Write(payload)
		return b.Bytes()
	}

	mascara := []byte{0x37, 0xfa, 0x21, 0x3d}
	b.Write(mascara)
	for i, c := range payload {
		b.WriteByte(c ^ mascara[i%4])
	}
	return b.Bytes()
}

func TestLeerFrameDesenmascara(t *testing.T) {
	for _, n := range []int{0, 5, 125, 126, 300, 70000} {
		payload := bytes.Repeat([]byte("x"), n)
		frame, err := LeerFrame(bytes.NewReader(frameCliente(OpTexto, payload, true)), 1<<20)
		if err != nil {
			t.Fatalf("n=%d: %v", n, err)
		}
		if !frame.Fin || frame.Opcode != OpTexto || !bytes.Equal(frame.Payload, payload) {
			t.Fatalf("n=%d: frame incorrecto", n)
		}
	}

	// Ejemplo de RFC 6455, 5.7: "Hello" enmascarado.
	ejemplo := []byte{0x81, 0x85, 0x37, 0xfa, 0x21, 0x3d, 0x7f, 0x9f, 0x4d, 0x51, 0x58}
	frame, err := LeerFrame(bytes.NewReader(ejemplo), 1024)
	if err != nil || string(frame.Payload) != "Hello" {
		t.Fatalf("ejemplo RFC: %q %v", frame.Payload, err)
	}
}

func TestLeerFrameRechazos(t *testing.T) {
	if _, err := LeerFrame(bytes.NewReader(frameCliente(OpTexto, []byte("hola"), false)), 1024); !errors.Is(err, ErrFrameSinMascara) {
		t.Fatalf("frame sin máscara: %v", err)
	}
	if _, err := LeerFrame(bytes.NewReader(frameCliente(OpTexto, make([]byte, 2000), true)), 1024); !errors.Is(err, ErrFrameMuyGrande) {
		t.Fatalf("frame grande: %v", err)
	}
	if _, err := LeerFrame(bytes.NewReader(frameCliente(OpPing, make([]byte, 126), true)), 1024); !errors.Is(err, ErrControlInvalido) {
		t.Fatalf("control > 125: %v", err)
	}
}

func TestCodificarFrameServidor(t *testing.T) {
	for _, caso := range []struct {
		n        int
		cabecera int
	}{{5, 2}, {200, 4}, {70000, 10}} {
		frame := CodificarFrame(OpTexto, bytes.Repeat([]byte("a"), caso.n))
		if frame[0] != 0x81 {
			t.Fatalf("primer byte incorrecto: %x", frame[0])
		}
		if frame[1]&0x80 != 0 {
			t.Fatal("el servidor no debe enmascarar")
		}
		if len(frame) != caso.cabecera+caso.n {
			t.Fatalf("n=%d: longitud %d", caso.n, len(frame))
		}
	}
}

func TestHubDifundePorRolYDescartaLentos(t *testing.T) {
	ctx, cancelar := context.WithCancel(context.Background())
	defer cancelar()

	hub := NuevoHub()
	go hub.Ejecutar(ctx)

	admin := NuevoCliente("admin", 8)
	analista := NuevoCliente("analista", 8)
	lento := NuevoCliente("admin", 1)

	for _, c := range []*Cliente{admin, analista, lento} {
		hub.Registrar(ctx, c)
	}

	hub.Difundir("metricas", map[string]int{"n": 1}, "admin")
	hub.Difundir("prediccion", map[string]string{"id": "x"}, "")

	recibir := func(c *Cliente) Mensaje {
		t.Helper()
		select {
		case datos, ok := <-c.Recibir():
			if !ok {
				t.Fatal("canal cerrado")
			}
			var m Mensaje
			if err := json.Unmarshal(datos, &m); err != nil {
				t.Fatal(err)
			}
			return m
		case <-time.After(2 * time.Second):
			t.Fatal("no llegó el mensaje")
		}
		return Mensaje{}
	}

	if m := recibir(admin); m.Tipo != "metricas" {
		t.Fatalf("admin debía recibir metricas primero: %s", m.Tipo)
	}
	if m := recibir(admin); m.Tipo != "prediccion" {
		t.Fatalf("admin debía recibir prediccion: %s", m.Tipo)
	}
	if m := recibir(analista); m.Tipo != "prediccion" {
		t.Fatalf("analista no debe recibir metricas: %s", m.Tipo)
	}

	// El cliente lento tenía búfer 1: el segundo mensaje lo desconecta.
	if m := recibir(lento); m.Tipo != "metricas" {
		t.Fatalf("lento: %s", m.Tipo)
	}
	select {
	case _, ok := <-lento.Recibir():
		if ok {
			t.Fatal("el cliente lento debía quedar cerrado")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("el cliente lento no se cerró")
	}

	esperar(t, func() bool { return hub.Conectados() == 2 && hub.Descartados() == 1 })

	hub.Desregistrar(ctx, analista)
	esperar(t, func() bool { return hub.Conectados() == 1 })
}

func esperar(t *testing.T, condicion func() bool) {
	t.Helper()
	limite := time.Now().Add(2 * time.Second)
	for time.Now().Before(limite) {
		if condicion() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("la condición no se cumplió a tiempo")
}

// clienteWS abre una conexión WebSocket real contra el servidor de prueba.
func clienteWS(t *testing.T, url string) (net.Conn, *bufio.Reader) {
	t.Helper()

	direccion := strings.TrimPrefix(url, "http://")
	conn, err := net.Dial("tcp", direccion)
	if err != nil {
		t.Fatal(err)
	}

	claveBytes := make([]byte, 16)
	rand.Read(claveBytes)
	clave := base64.StdEncoding.EncodeToString(claveBytes)

	solicitud := "GET /ws HTTP/1.1\r\nHost: " + direccion +
		"\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n" +
		"Sec-WebSocket-Version: 13\r\nSec-WebSocket-Key: " + clave + "\r\n\r\n"
	if _, err := conn.Write([]byte(solicitud)); err != nil {
		t.Fatal(err)
	}

	lector := bufio.NewReader(conn)
	respuesta, err := http.ReadResponse(lector, nil)
	if err != nil {
		t.Fatal(err)
	}
	if respuesta.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("estado %d", respuesta.StatusCode)
	}
	if respuesta.Header.Get("Sec-WebSocket-Accept") != ClaveAceptacion(clave) {
		t.Fatal("Sec-WebSocket-Accept incorrecto")
	}

	return conn, lector
}

// leerFrameServidor lee un frame sin máscara enviado por el servidor.
func leerFrameServidor(t *testing.T, conn net.Conn, r *bufio.Reader) (byte, []byte) {
	t.Helper()
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))

	var cabecera [2]byte
	if _, err := r.Read(cabecera[:1]); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Read(cabecera[1:]); err != nil {
		t.Fatal(err)
	}

	n := int(cabecera[1] & 0x7F)
	if n == 126 {
		var ext [2]byte
		r.Read(ext[:1])
		r.Read(ext[1:])
		n = int(binary.BigEndian.Uint16(ext[:]))
	}

	payload := make([]byte, n)
	for leidos := 0; leidos < n; {
		k, err := r.Read(payload[leidos:])
		if err != nil {
			t.Fatal(err)
		}
		leidos += k
	}
	return cabecera[0] & 0x0F, payload
}

func TestAtenderExtremoAExtremo(t *testing.T) {
	ctx, cancelar := context.WithCancel(context.Background())
	defer cancelar()

	hub := NuevoHub()
	go hub.Ejecutar(ctx)

	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := Aceptar(w, r)
		if err != nil {
			return
		}
		hub.Atender(ctx, conn, "analista")
	}))
	defer servidor.Close()

	conn, lector := clienteWS(t, servidor.URL)
	defer conn.Close()

	esperar(t, func() bool { return hub.Conectados() == 1 })

	hub.Difundir("prediccion", map[string]string{"id": "abc"}, "")
	hub.Difundir("metricas", map[string]string{"x": "y"}, "admin")
	hub.Difundir("log", map[string]string{"m": "z"}, "")

	opcode, payload := leerFrameServidor(t, conn, lector)
	var m Mensaje
	if opcode != OpTexto || json.Unmarshal(payload, &m) != nil || m.Tipo != "prediccion" {
		t.Fatalf("primer mensaje incorrecto: %d %s", opcode, payload)
	}

	// El mensaje "metricas" es solo para admin; el siguiente debe ser "log".
	_, payload = leerFrameServidor(t, conn, lector)
	if json.Unmarshal(payload, &m) != nil || m.Tipo != "log" {
		t.Fatalf("el filtro por rol falló: %s", payload)
	}

	// Ping del cliente: el servidor responde pong con el mismo contenido.
	conn.Write(frameCliente(OpPing, []byte("hola"), true))
	opcode, payload = leerFrameServidor(t, conn, lector)
	if opcode != OpPong || string(payload) != "hola" {
		t.Fatalf("pong incorrecto: %d %q", opcode, payload)
	}

	// Cierre del cliente: el servidor responde con el mismo código y quita
	// al cliente del Hub.
	conn.Write(frameCliente(OpCierre, PayloadCierre(CierreNormal, "adios"), true))
	opcode, payload = leerFrameServidor(t, conn, lector)
	if opcode != OpCierre || binary.BigEndian.Uint16(payload) != CierreNormal {
		t.Fatalf("cierre incorrecto: %d %v", opcode, payload)
	}

	esperar(t, func() bool { return hub.Conectados() == 0 })
}

func TestAtenderRechazaFrameSinMascara(t *testing.T) {
	ctx, cancelar := context.WithCancel(context.Background())
	defer cancelar()

	hub := NuevoHub()
	go hub.Ejecutar(ctx)

	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if conn, err := Aceptar(w, r); err == nil {
			hub.Atender(ctx, conn, "admin")
		}
	}))
	defer servidor.Close()

	conn, lector := clienteWS(t, servidor.URL)
	defer conn.Close()

	conn.Write(frameCliente(OpTexto, []byte("x"), false))
	opcode, payload := leerFrameServidor(t, conn, lector)
	if opcode != OpCierre || binary.BigEndian.Uint16(payload) != CierreProtocolo {
		t.Fatalf("se esperaba cierre 1002: %d %v", opcode, payload)
	}

	esperar(t, func() bool { return hub.Conectados() == 0 })
}

func TestAceptarRechazaSolicitudNormal(t *testing.T) {
	w := httptest.NewRecorder()
	if _, err := Aceptar(w, httptest.NewRequest(http.MethodGet, "/ws", nil)); err == nil {
		t.Fatal("se esperaba error")
	}
	if w.Code != http.StatusBadRequest {
		t.Fatalf("estado %d", w.Code)
	}
}

func TestAtenderHastaCierraAlVencerElToken(t *testing.T) {
	ctx, cancelar := context.WithCancel(context.Background())
	defer cancelar()

	hub := NuevoHub()
	go hub.Ejecutar(ctx)

	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := Aceptar(w, r)
		if err != nil {
			return
		}
		hub.AtenderHasta(ctx, conn, "admin", time.Now().Add(150*time.Millisecond))
	}))
	defer servidor.Close()

	conn, lector := clienteWS(t, servidor.URL)
	defer conn.Close()

	for {
		opcode, payload := leerFrameServidor(t, conn, lector)
		if opcode != OpCierre {
			continue
		}
		if len(payload) < 2 || int(payload[0])<<8|int(payload[1]) != int(CierrePolitica) {
			t.Fatalf("se esperaba cierre 1008 por token vencido: %v", payload)
		}
		break
	}
	esperar(t, func() bool { return hub.Conectados() == 0 })
}
