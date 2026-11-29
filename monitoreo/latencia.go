// Package monitoreo reúne métricas del proceso (latencia, solicitudes,
// caché, CPU, memoria, goroutines) y un registro circular de logs.
package monitoreo

import (
	"math"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// Percentiles de latencia en milisegundos.
type Percentiles struct {
	P50 float64 `json:"p50"`
	P95 float64 `json:"p95"`
	P99 float64 `json:"p99"`
}

// RegistradorLatencia guarda las últimas N latencias en un búfer circular.
type RegistradorLatencia struct {
	mu        sync.Mutex
	muestras  []float64
	posicion  int
	lleno     bool
	solicitud atomic.Uint64
}

// NuevoRegistradorLatencia crea un búfer con capacidad para n muestras.
func NuevoRegistradorLatencia(n int) *RegistradorLatencia {
	if n < 1 {
		n = 1
	}
	return &RegistradorLatencia{muestras: make([]float64, n)}
}

// Registrar agrega una latencia y cuenta la solicitud.
func (r *RegistradorLatencia) Registrar(d time.Duration) {
	r.solicitud.Add(1)

	r.mu.Lock()
	r.muestras[r.posicion] = float64(d.Microseconds()) / 1000
	r.posicion = (r.posicion + 1) % len(r.muestras)
	if r.posicion == 0 {
		r.lleno = true
	}
	r.mu.Unlock()
}

// Solicitudes devuelve el total de solicitudes registradas.
func (r *RegistradorLatencia) Solicitudes() uint64 {
	return r.solicitud.Load()
}

// Percentiles calcula p50, p95 y p99 (rango más cercano) de la ventana.
func (r *RegistradorLatencia) Percentiles() Percentiles {
	r.mu.Lock()
	n := r.posicion
	if r.lleno {
		n = len(r.muestras)
	}
	copia := make([]float64, n)
	copy(copia, r.muestras[:n])
	r.mu.Unlock()

	if n == 0 {
		return Percentiles{}
	}

	sort.Float64s(copia)

	return Percentiles{
		P50: redondear(percentil(copia, 50)),
		P95: redondear(percentil(copia, 95)),
		P99: redondear(percentil(copia, 99)),
	}
}

func percentil(ordenadas []float64, p float64) float64 {
	rango := int(math.Ceil(p / 100 * float64(len(ordenadas))))
	if rango < 1 {
		rango = 1
	}
	return ordenadas[rango-1]
}

func redondear(v float64) float64 {
	return math.Round(v*1000) / 1000
}

// ContadoresCache cuenta aciertos y fallos de la caché.
type ContadoresCache struct {
	aciertos atomic.Uint64
	fallos   atomic.Uint64
}

// EstadoCache es la vista serializable de los contadores.
type EstadoCache struct {
	Aciertos uint64 `json:"aciertos"`
	Fallos   uint64 `json:"fallos"`
}

// Registrar cuenta un acierto o un fallo.
func (c *ContadoresCache) Registrar(acierto bool) {
	if acierto {
		c.aciertos.Add(1)
	} else {
		c.fallos.Add(1)
	}
}

// Estado devuelve los valores actuales.
func (c *ContadoresCache) Estado() EstadoCache {
	return EstadoCache{Aciertos: c.aciertos.Load(), Fallos: c.fallos.Load()}
}
