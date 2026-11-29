package monitoreo

import (
	"bytes"
	"strings"
	"sync"
	"time"
)

// EntradaLog es una línea de log estructurada.
type EntradaLog struct {
	Hora    time.Time `json:"hora"`
	Nivel   string    `json:"nivel"`
	Origen  string    `json:"origen"`
	Mensaje string    `json:"mensaje"`
}

// RegistroLogs guarda las últimas N líneas de log. Implementa io.Writer
// para usarse con log.SetOutput(io.MultiWriter(os.Stderr, registro)).
type RegistroLogs struct {
	mu         sync.Mutex
	origen     string
	entradas   []EntradaLog
	posicion   int
	lleno      bool
	pendiente  []byte
	ahora      func() time.Time
	alEscribir func(EntradaLog)
}

// NuevoRegistroLogs crea un registro con capacidad para n entradas.
func NuevoRegistroLogs(origen string, n int) *RegistroLogs {
	if n < 1 {
		n = 1
	}
	return &RegistroLogs{
		origen:   origen,
		entradas: make([]EntradaLog, n),
		ahora:    time.Now,
	}
}

// AlEscribir define una función que recibe cada entrada nueva. La función
// se ejecuta fuera del candado y no debe bloquear.
func (r *RegistroLogs) AlEscribir(f func(EntradaLog)) {
	r.mu.Lock()
	r.alEscribir = f
	r.mu.Unlock()
}

// Write separa el texto en líneas y guarda cada una como entrada.
func (r *RegistroLogs) Write(p []byte) (int, error) {
	r.mu.Lock()
	r.pendiente = append(r.pendiente, p...)

	var nuevas []EntradaLog
	for {
		fin := bytes.IndexByte(r.pendiente, '\n')
		if fin < 0 {
			break
		}

		linea := strings.TrimSpace(string(r.pendiente[:fin]))
		r.pendiente = r.pendiente[fin+1:]

		if linea == "" {
			continue
		}

		entrada := EntradaLog{
			Hora:    r.ahora().UTC(),
			Nivel:   nivelDe(linea),
			Origen:  r.origen,
			Mensaje: quitarFecha(linea),
		}

		r.agregar(entrada)
		nuevas = append(nuevas, entrada)
	}

	// Evitar crecimiento sin límite si nunca llega un salto de línea.
	if len(r.pendiente) > 64*1024 {
		r.pendiente = r.pendiente[:0]
	}

	notificar := r.alEscribir
	r.mu.Unlock()

	if notificar != nil {
		for _, entrada := range nuevas {
			notificar(entrada)
		}
	}

	return len(p), nil
}

func (r *RegistroLogs) agregar(e EntradaLog) {
	r.entradas[r.posicion] = e
	r.posicion = (r.posicion + 1) % len(r.entradas)
	if r.posicion == 0 {
		r.lleno = true
	}
}

// Ultimas devuelve hasta n entradas, de la más antigua a la más reciente.
func (r *RegistroLogs) Ultimas(n int) []EntradaLog {
	r.mu.Lock()
	defer r.mu.Unlock()

	total := r.posicion
	if r.lleno {
		total = len(r.entradas)
	}
	if n <= 0 || n > total {
		n = total
	}

	resultado := make([]EntradaLog, 0, n)
	inicio := r.posicion - n
	for i := 0; i < n; i++ {
		indice := (inicio + i + len(r.entradas)) % len(r.entradas)
		resultado = append(resultado, r.entradas[indice])
	}

	return resultado
}

// quitarFecha elimina el prefijo "2006/01/02 15:04:05 " del paquete log.
func quitarFecha(linea string) string {
	const formato = "2006/01/02 15:04:05 "
	if len(linea) > len(formato) {
		if _, err := time.Parse(formato[:19], linea[:19]); err == nil {
			return strings.TrimSpace(linea[19:])
		}
	}
	return linea
}

func nivelDe(linea string) string {
	minusculas := strings.ToLower(linea)
	switch {
	case strings.Contains(minusculas, "error") ||
		strings.Contains(minusculas, "fallo") ||
		strings.Contains(minusculas, "falló"):
		return "error"
	case strings.Contains(minusculas, "no disponible") ||
		strings.Contains(minusculas, "rechaz") ||
		strings.Contains(minusculas, "advertencia"):
		return "advertencia"
	default:
		return "info"
	}
}
