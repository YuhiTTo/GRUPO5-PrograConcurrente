package monitoreo

import (
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ticksPorSegundo es USER_HZ en Linux (100 en todas las arquitecturas
// comunes). La biblioteca estándar no expone sysconf sin cgo.
const ticksPorSegundo = 100

// MuestreadorCPU calcula el uso de CPU del proceso entre dos lecturas de
// /proc/self/stat. En otros sistemas devuelve 0.
type MuestreadorCPU struct {
	mu          sync.Mutex
	leer        func() (float64, bool)
	ahora       func() time.Time
	ultimaCPU   float64
	ultimaHora  time.Time
	ultimoValor float64
}

// NuevoMuestreadorCPU crea un muestreador para el proceso actual.
func NuevoMuestreadorCPU() *MuestreadorCPU {
	m := &MuestreadorCPU{leer: segundosCPUProceso, ahora: time.Now}
	m.ultimaCPU, _ = m.leer()
	m.ultimaHora = m.ahora()
	return m
}

// Porcentaje devuelve el uso de CPU desde la lectura anterior, normalizado
// a la capacidad total de la máquina (0-100).
func (m *MuestreadorCPU) Porcentaje() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()

	cpu, ok := m.leer()
	if !ok {
		return 0
	}

	ahora := m.ahora()
	transcurrido := ahora.Sub(m.ultimaHora).Seconds()

	// Lecturas muy seguidas reutilizan el último valor calculado.
	if transcurrido < 0.2 {
		return m.ultimoValor
	}

	uso := (cpu - m.ultimaCPU) / transcurrido / float64(runtime.NumCPU()) * 100
	if uso < 0 {
		uso = 0
	}

	m.ultimaCPU = cpu
	m.ultimaHora = ahora
	m.ultimoValor = math.Round(uso*10) / 10

	return m.ultimoValor
}

// segundosCPUProceso lee utime + stime de /proc/self/stat.
func segundosCPUProceso() (float64, bool) {
	contenido, err := os.ReadFile("/proc/self/stat")
	if err != nil {
		return 0, false
	}
	return interpretarStat(string(contenido))
}

func interpretarStat(contenido string) (float64, bool) {
	// El nombre del proceso va entre paréntesis y puede contener espacios.
	cierre := strings.LastIndexByte(contenido, ')')
	if cierre < 0 {
		return 0, false
	}

	// Tras ")" vienen los campos 3 en adelante; utime y stime son 14 y 15.
	campos := strings.Fields(contenido[cierre+1:])
	if len(campos) < 13 {
		return 0, false
	}

	utime, err1 := strconv.ParseFloat(campos[11], 64)
	stime, err2 := strconv.ParseFloat(campos[12], 64)
	if err1 != nil || err2 != nil {
		return 0, false
	}

	return (utime + stime) / ticksPorSegundo, true
}

// MemoriaMB devuelve la memoria obtenida del sistema por el runtime de Go.
func MemoriaMB() float64 {
	var estadisticas runtime.MemStats
	runtime.ReadMemStats(&estadisticas)
	return math.Round(float64(estadisticas.Sys)/1024/1024*10) / 10
}

// Goroutines devuelve la cantidad actual de goroutines.
func Goroutines() int {
	return runtime.NumGoroutine()
}
