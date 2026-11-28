// Package tiemporeal implementa un servidor WebSocket (RFC 6455) con la
// biblioteca estándar y un Hub que difunde eventos JSON mediante canales.
package tiemporeal

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// guidWebSocket es la constante fija de RFC 6455, sección 1.3.
const guidWebSocket = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// Códigos de operación (opcodes) de RFC 6455, sección 5.2.
const (
	OpContinuacion byte = 0x0
	OpTexto        byte = 0x1
	OpBinario      byte = 0x2
	OpCierre       byte = 0x8
	OpPing         byte = 0x9
	OpPong         byte = 0xA
)

// Códigos de cierre de RFC 6455, sección 7.4.1.
const (
	CierreNormal       uint16 = 1000
	CierreProtocolo    uint16 = 1002
	CierreMuyGrande    uint16 = 1009
	CierrePolitica     uint16 = 1008
	CierreSinRespuesta uint16 = 1001
)

// TamanoMaximoCliente limita el tamaño de los frames que envía el cliente.
const TamanoMaximoCliente = 64 * 1024

var (
	ErrFrameSinMascara = errors.New("los frames del cliente deben ir enmascarados")
	ErrFrameMuyGrande  = errors.New("frame demasiado grande")
	ErrControlInvalido = errors.New("frame de control inválido")
)

// Frame es un frame WebSocket ya desenmascarado.
type Frame struct {
	Fin     bool
	Opcode  byte
	Payload []byte
}

// ClaveAceptacion calcula Sec-WebSocket-Accept a partir de Sec-WebSocket-Key.
func ClaveAceptacion(clave string) string {
	resumen := sha1.Sum([]byte(clave + guidWebSocket))
	return base64.StdEncoding.EncodeToString(resumen[:])
}

func contieneToken(cabecera, token string) bool {
	for _, parte := range strings.Split(cabecera, ",") {
		if strings.EqualFold(strings.TrimSpace(parte), token) {
			return true
		}
	}
	return false
}

// ValidarHandshake comprueba la solicitud de apertura (RFC 6455, 4.2.1).
func ValidarHandshake(r *http.Request) (string, error) {
	if r.Method != http.MethodGet {
		return "", fmt.Errorf("método no permitido")
	}
	if !contieneToken(r.Header.Get("Connection"), "upgrade") {
		return "", fmt.Errorf("falta Connection: Upgrade")
	}
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		return "", fmt.Errorf("falta Upgrade: websocket")
	}
	if r.Header.Get("Sec-WebSocket-Version") != "13" {
		return "", fmt.Errorf("versión de WebSocket no soportada")
	}

	clave := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	decodificada, err := base64.StdEncoding.DecodeString(clave)
	if err != nil || len(decodificada) != 16 {
		return "", fmt.Errorf("Sec-WebSocket-Key inválida")
	}

	return clave, nil
}

// Conexion es una conexión WebSocket del lado del servidor.
type Conexion struct {
	conn   net.Conn
	lector *bufio.Reader
}

// Aceptar valida el handshake, toma la conexión TCP y responde 101.
// Si la solicitud no es válida responde 400 y devuelve error.
func Aceptar(w http.ResponseWriter, r *http.Request) (*Conexion, error) {
	clave, err := ValidarHandshake(r)
	if err != nil {
		w.Header().Set("Sec-WebSocket-Version", "13")
		http.Error(w, err.Error(), http.StatusBadRequest)
		return nil, err
	}

	conn, rw, err := http.NewResponseController(w).Hijack()
	if err != nil {
		http.Error(w, "WebSocket no soportado", http.StatusInternalServerError)
		return nil, err
	}

	respuesta := "HTTP/1.1 101 Switching Protocols\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: " + ClaveAceptacion(clave) + "\r\n\r\n"

	_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if _, err := rw.WriteString(respuesta); err != nil {
		conn.Close()
		return nil, err
	}
	if err := rw.Flush(); err != nil {
		conn.Close()
		return nil, err
	}
	_ = conn.SetWriteDeadline(time.Time{})

	return &Conexion{conn: conn, lector: rw.Reader}, nil
}

// NuevaConexion envuelve una conexión ya establecida (útil en pruebas).
func NuevaConexion(conn net.Conn) *Conexion {
	return &Conexion{conn: conn, lector: bufio.NewReader(conn)}
}

// CodificarFrame genera un frame del servidor (sin máscara, FIN=1).
func CodificarFrame(opcode byte, payload []byte) []byte {
	n := len(payload)
	cabecera := make([]byte, 2, 10+n)
	cabecera[0] = 0x80 | opcode

	switch {
	case n <= 125:
		cabecera[1] = byte(n)
	case n <= 0xFFFF:
		cabecera[1] = 126
		cabecera = binary.BigEndian.AppendUint16(cabecera, uint16(n))
	default:
		cabecera[1] = 127
		cabecera = binary.BigEndian.AppendUint64(cabecera, uint64(n))
	}

	return append(cabecera, payload...)
}

// LeerFrame lee un frame del cliente: exige máscara, limita el tamaño y
// desenmascara el contenido (RFC 6455, 5.2 y 5.3).
func LeerFrame(r io.Reader, maximo int) (Frame, error) {
	var frame Frame
	var cabecera [2]byte

	if _, err := io.ReadFull(r, cabecera[:]); err != nil {
		return frame, err
	}

	frame.Fin = cabecera[0]&0x80 != 0
	if cabecera[0]&0x70 != 0 {
		return frame, fmt.Errorf("bits reservados activos")
	}
	frame.Opcode = cabecera[0] & 0x0F

	enmascarado := cabecera[1]&0x80 != 0
	longitud := uint64(cabecera[1] & 0x7F)

	switch longitud {
	case 126:
		var extendida [2]byte
		if _, err := io.ReadFull(r, extendida[:]); err != nil {
			return frame, err
		}
		longitud = uint64(binary.BigEndian.Uint16(extendida[:]))
	case 127:
		var extendida [8]byte
		if _, err := io.ReadFull(r, extendida[:]); err != nil {
			return frame, err
		}
		longitud = binary.BigEndian.Uint64(extendida[:])
	}

	if frame.Opcode >= OpCierre && (!frame.Fin || longitud > 125) {
		return frame, ErrControlInvalido
	}
	if !enmascarado {
		return frame, ErrFrameSinMascara
	}
	if longitud > uint64(maximo) {
		return frame, ErrFrameMuyGrande
	}

	var mascara [4]byte
	if _, err := io.ReadFull(r, mascara[:]); err != nil {
		return frame, err
	}

	frame.Payload = make([]byte, longitud)
	if _, err := io.ReadFull(r, frame.Payload); err != nil {
		return frame, err
	}

	for i := range frame.Payload {
		frame.Payload[i] ^= mascara[i%4]
	}

	return frame, nil
}

// PayloadCierre construye el contenido de un frame de cierre.
func PayloadCierre(codigo uint16, motivo string) []byte {
	payload := binary.BigEndian.AppendUint16(nil, codigo)
	if len(motivo) > 123 {
		motivo = motivo[:123]
	}
	return append(payload, motivo...)
}

// Escribir envía un frame con un plazo de escritura. Solo una goroutine
// debe escribir en la conexión.
func (c *Conexion) Escribir(opcode byte, payload []byte, plazo time.Duration) error {
	_ = c.conn.SetWriteDeadline(time.Now().Add(plazo))
	_, err := c.conn.Write(CodificarFrame(opcode, payload))
	return err
}

// Leer lee el siguiente frame con un plazo de lectura.
func (c *Conexion) Leer(plazo time.Duration) (Frame, error) {
	_ = c.conn.SetReadDeadline(time.Now().Add(plazo))
	return LeerFrame(c.lector, TamanoMaximoCliente)
}

// Cerrar cierra la conexión TCP.
func (c *Conexion) Cerrar() error {
	return c.conn.Close()
}
