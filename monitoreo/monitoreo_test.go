package monitoreo

import (
	"fmt"
	"io"
	"log"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestPercentilesRangoMasCercano(t *testing.T) {
	r := NuevoRegistradorLatencia(1000)

	// 1..100 ms en orden inverso.
	for i := 100; i >= 1; i-- {
		r.Registrar(time.Duration(i) * time.Millisecond)
	}

	p := r.Percentiles()
	if p.P50 != 50 || p.P95 != 95 || p.P99 != 99 {
		t.Fatalf("percentiles incorrectos: %+v", p)
	}
	if r.Solicitudes() != 100 {
		t.Fatalf("solicitudes = %d", r.Solicitudes())
	}
}

func TestPercentilesBuferCircular(t *testing.T) {
	r := NuevoRegistradorLatencia(10)

	for i := 0; i < 10; i++ {
		r.Registrar(500 * time.Millisecond)
	}
	// Las 10 muestras nuevas sustituyen a las anteriores.
	for i := 0; i < 10; i++ {
		r.Registrar(2 * time.Millisecond)
	}

	if p := r.Percentiles(); p.P99 != 2 {
		t.Fatalf("la ventana debe contener solo las últimas muestras: %+v", p)
	}
	if r.Solicitudes() != 20 {
		t.Fatalf("el contador total debe incluir todas: %d", r.Solicitudes())
	}
}

func TestPercentilesVacio(t *testing.T) {
	if p := NuevoRegistradorLatencia(5).Percentiles(); p != (Percentiles{}) {
		t.Fatalf("sin muestras debe devolver ceros: %+v", p)
	}
}

func TestRegistradorConcurrente(t *testing.T) {
	r := NuevoRegistradorLatencia(64)
	var c ContadoresCache
	var wg sync.WaitGroup

	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				r.Registrar(time.Millisecond)
				c.Registrar(j%2 == 0)
				_ = r.Percentiles()
			}
		}(i)
	}
	wg.Wait()

	if r.Solicitudes() != 5000 {
		t.Fatalf("solicitudes = %d", r.Solicitudes())
	}
	if e := c.Estado(); e.Aciertos != 2500 || e.Fallos != 2500 {
		t.Fatalf("contadores = %+v", e)
	}
}

func TestInterpretarStat(t *testing.T) {
	// pid (nombre con espacios) estado ... utime=250 stime=50
	linea := "123 (mi proceso) S 1 1 1 0 -1 4194560 100 0 0 0 250 50 0 0 20 0 8 0 1 1 1"
	segundos, ok := interpretarStat(linea)
	if !ok || segundos != 3 {
		t.Fatalf("se esperaban 3 s de CPU, se obtuvo %v %v", segundos, ok)
	}

	if _, ok := interpretarStat("basura"); ok {
		t.Fatal("una línea inválida no debe interpretarse")
	}
}

func TestMuestreadorCPU(t *testing.T) {
	ahora := time.Unix(0, 0)
	cpu := 10.0

	m := &MuestreadorCPU{
		leer:       func() (float64, bool) { return cpu, true },
		ahora:      func() time.Time { return ahora },
		ultimaCPU:  10,
		ultimaHora: ahora,
	}

	ahora = ahora.Add(2 * time.Second)
	cpu = 10.0 + 2*float64(runtime.NumCPU())*0.5 // la mitad de la máquina

	if uso := m.Porcentaje(); uso != 50 {
		t.Fatalf("uso de CPU = %v, esperado 50", uso)
	}

	sinProc := &MuestreadorCPU{leer: func() (float64, bool) { return 0, false }, ahora: time.Now}
	if uso := sinProc.Porcentaje(); uso != 0 {
		t.Fatalf("sin /proc debe degradar a 0: %v", uso)
	}
}

func TestRegistroLogsConLogEstandar(t *testing.T) {
	registro := NuevoRegistroLogs("api", 3)

	var recibidas []EntradaLog
	registro.AlEscribir(func(e EntradaLog) { recibidas = append(recibidas, e) })

	logger := log.New(io.MultiWriter(io.Discard, registro), "", log.LstdFlags)

	logger.Println("Conexión establecida")
	logger.Printf("Error guardando predicción: %v", fmt.Errorf("x"))
	logger.Println("Redis no disponible")
	logger.Println("cuarta")

	ultimas := registro.Ultimas(10)
	if len(ultimas) != 3 {
		t.Fatalf("el búfer debe guardar 3 entradas, tiene %d", len(ultimas))
	}

	if ultimas[0].Nivel != "error" || ultimas[0].Mensaje != "Error guardando predicción: x" {
		t.Fatalf("entrada más antigua incorrecta: %+v", ultimas[0])
	}
	if ultimas[1].Nivel != "advertencia" || ultimas[2].Mensaje != "cuarta" {
		t.Fatalf("orden o nivel incorrecto: %+v", ultimas)
	}
	if ultimas[2].Origen != "api" {
		t.Fatalf("origen incorrecto: %+v", ultimas[2])
	}
	if len(recibidas) != 4 {
		t.Fatalf("la notificación debe recibir cada línea: %d", len(recibidas))
	}

	if dos := registro.Ultimas(2); len(dos) != 2 || dos[1].Mensaje != "cuarta" {
		t.Fatalf("Ultimas(2) incorrecto: %+v", dos)
	}
}
