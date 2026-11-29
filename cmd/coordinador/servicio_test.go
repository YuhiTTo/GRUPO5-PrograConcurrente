package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"grupo5-prograconcurrente/distribucion"
	"grupo5-prograconcurrente/modelocontrolado"
	"grupo5-prograconcurrente/worker"
)

const registrosPrueba = 16

func datosPrueba() []modelocontrolado.Ejemplo {
	datos := make([]modelocontrolado.Ejemplo, registrosPrueba)
	for i := range datos {
		datos[i] = modelocontrolado.Ejemplo{
			Metodo:    uint16(i + 1),
			Categoria: uint16(i % 4),
			Mes:       uint8(i % 12),
			Clase:     uint8(i % 2),
		}
	}
	return datos
}

type entornoServicio struct {
	s        *servicio
	http     *httptest.Server
	tcp      net.Listener
	cancelar context.CancelFunc
	salida   string
}

func nuevoEntorno(t *testing.T) *entornoServicio {
	t.Helper()

	config := &modelocontrolado.Modelo{
		PesoPositivo:           1,
		TasaAdam:               0.03,
		UsaDescripcion:         true,
		RegistrosEntrenamiento: registrosPrueba,
		MejorEpoca:             2,
	}

	salida := filepath.Join(t.TempDir(), "modelo.json")
	s := nuevoServicio(config, salida, nil)
	s.latido = 20 * time.Millisecond

	listener, err := distribucion.EscucharTCP("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancelar := context.WithCancel(context.Background())
	go s.aceptar(ctx, listener)
	go s.latidos(ctx)

	e := &entornoServicio{
		s:        s,
		http:     httptest.NewServer(s.rutas()),
		tcp:      listener,
		cancelar: cancelar,
		salida:   salida,
	}

	t.Cleanup(func() {
		cancelar()
		listener.Close()
		s.terminados.Wait()
		s.cerrarWorkers()
		e.http.Close()
	})

	return e
}

func (e *entornoServicio) iniciarWorker(t *testing.T, id string) chan error {
	t.Helper()

	procesador, err := worker.NuevoProcesador(id, datosPrueba())
	if err != nil {
		t.Fatal(err)
	}

	fin := make(chan error, 1)
	go func() { fin <- worker.EjecutarTCP(e.tcp.Addr().String(), procesador) }()
	return fin
}

func (e *entornoServicio) estado(t *testing.T) distribucion.EstadoServicio {
	t.Helper()

	respuesta, err := http.Get(e.http.URL + "/estado")
	if err != nil {
		t.Fatal(err)
	}
	defer respuesta.Body.Close()

	var estado distribucion.EstadoServicio
	if err := json.NewDecoder(respuesta.Body).Decode(&estado); err != nil {
		t.Fatal(err)
	}
	return estado
}

func (e *entornoServicio) lanzar(t *testing.T, cuerpo string) (int, map[string]string) {
	t.Helper()

	respuesta, err := http.Post(e.http.URL+"/trabajos", "application/json", bytes.NewBufferString(cuerpo))
	if err != nil {
		t.Fatal(err)
	}
	defer respuesta.Body.Close()

	datos := map[string]string{}
	_ = json.NewDecoder(respuesta.Body).Decode(&datos)
	return respuesta.StatusCode, datos
}

func esperarHasta(t *testing.T, descripcion string, condicion func() bool) {
	t.Helper()
	limite := time.Now().Add(5 * time.Second)
	for time.Now().Before(limite) {
		if condicion() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("tiempo agotado esperando: %s", descripcion)
}

func TestServicioSinWorkers(t *testing.T) {
	e := nuevoEntorno(t)

	if estado := e.estado(t); estado.Estado != distribucion.EstadoEsperando || len(estado.Workers) != 0 {
		t.Fatalf("estado inicial incorrecto: %+v", estado)
	}

	if codigo, _ := e.lanzar(t, `{"epocas":1,"lote":256}`); codigo != http.StatusServiceUnavailable {
		t.Fatalf("sin workers se esperaba 503, se obtuvo %d", codigo)
	}

	for _, cuerpo := range []string{`{"epocas":0,"lote":256}`, `{"epocas":6,"lote":256}`, `{"epocas":1,"lote":10}`, `{"epocas":1,"lote":70000}`, `no-json`, `{"epocas":1,"lote":256,"x":1}`} {
		if codigo, datos := e.lanzar(t, cuerpo); codigo != http.StatusBadRequest || datos["error"] == "" {
			t.Errorf("%s: se esperaba 400 con error, se obtuvo %d %v", cuerpo, codigo, datos)
		}
	}
}

func TestServicioEntrenaVariosTrabajosConLosMismosWorkers(t *testing.T) {
	e := nuevoEntorno(t)

	pausa := make(chan struct{})
	e.s.alIniciarTrabajo = func(id string) {
		if id == "trabajo-1" {
			<-pausa
		}
	}

	finA := e.iniciarWorker(t, "worker-a")
	finB := e.iniciarWorker(t, "worker-b")

	esperarHasta(t, "dos workers listos", func() bool {
		estado := e.estado(t)
		return estado.Estado == distribucion.EstadoListo && len(estado.Workers) == 2
	})

	// Varios latidos sin trabajo no deben desconectar a los workers.
	time.Sleep(100 * time.Millisecond)

	codigo, datos := e.lanzar(t, `{"epocas":2,"lote":256}`)
	if codigo != http.StatusAccepted || datos["trabajo_id"] != "trabajo-1" {
		t.Fatalf("lanzamiento: %d %v", codigo, datos)
	}

	if estado := e.estado(t); estado.Estado != distribucion.EstadoEntrenando || estado.Trabajo == nil || estado.Trabajo.Estado != distribucion.TrabajoEnCurso {
		t.Fatalf("se esperaba estado entrenando: %+v", estado)
	}

	if codigo, _ := e.lanzar(t, `{"epocas":1,"lote":256}`); codigo != http.StatusConflict {
		t.Fatalf("con un trabajo en curso se esperaba 409, se obtuvo %d", codigo)
	}

	close(pausa)

	esperarHasta(t, "fin del primer trabajo", func() bool {
		estado := e.estado(t)
		return estado.Estado == distribucion.EstadoListo && len(estado.Historial) == 1
	})

	estado := e.estado(t)
	trabajo := estado.Trabajo
	if trabajo.Estado != distribucion.TrabajoCompletado || trabajo.Progreso != 100 ||
		trabajo.Epoca != 2 || trabajo.LoteActual != 1 || trabajo.TotalLotes != 1 || trabajo.Workers != 2 {
		t.Fatalf("trabajo final incorrecto: %+v", trabajo)
	}
	for _, w := range estado.Workers {
		if w.Lotes != 2 {
			t.Fatalf("cada worker debía procesar 2 lotes: %+v", w)
		}
	}

	if _, err := os.Stat(rutaTrabajo(e.salida, "trabajo-1")); err != nil {
		t.Fatalf("no se guardó el modelo del trabajo: %v", err)
	}

	// Los workers siguen conectados y aceptan un segundo trabajo.
	if codigo, datos := e.lanzar(t, `{"epocas":1,"lote":512}`); codigo != http.StatusAccepted || datos["trabajo_id"] != "trabajo-2" {
		t.Fatalf("segundo lanzamiento: %d %v", codigo, datos)
	}

	esperarHasta(t, "fin del segundo trabajo", func() bool {
		estado := e.estado(t)
		return len(estado.Historial) == 2 && estado.Estado == distribucion.EstadoListo
	})

	if h := e.estado(t).Historial; h[1].Estado != distribucion.TrabajoCompletado || h[1].Lote != 512 {
		t.Fatalf("historial incorrecto: %+v", h)
	}

	select {
	case err := <-finA:
		t.Fatalf("worker-a terminó antes de tiempo: %v", err)
	case err := <-finB:
		t.Fatalf("worker-b terminó antes de tiempo: %v", err)
	default:
	}
}

// workerDefectuoso se registra y cierra la conexión al recibir un TRAIN.
func workerDefectuoso(t *testing.T, direccion, id string) {
	t.Helper()

	conn, err := distribucion.ConectarTCP(direccion, time.Second)
	if err != nil {
		t.Fatal(err)
	}

	go func() {
		defer conn.Close()
		_ = distribucion.EnviarMensajeTCP(conn, distribucion.Mensaje{
			Version:              distribucion.VersionProtocolo,
			Tipo:                 distribucion.TipoRegistro,
			WorkerID:             id,
			RegistrosDisponibles: registrosPrueba,
		}, time.Second)

		for {
			mensaje, err := distribucion.RecibirMensajeTCP(conn, 10*time.Second)
			if err != nil || mensaje.Tipo == distribucion.TipoEntrenar {
				return
			}
		}
	}()
}

func TestServicioFalloDeWorkerMarcaErrorYRetiraAlWorker(t *testing.T) {
	e := nuevoEntorno(t)

	e.iniciarWorker(t, "worker-a")
	workerDefectuoso(t, e.tcp.Addr().String(), "worker-z")

	esperarHasta(t, "dos workers", func() bool { return len(e.estado(t).Workers) == 2 })

	if codigo, _ := e.lanzar(t, `{"epocas":1,"lote":256}`); codigo != http.StatusAccepted {
		t.Fatalf("lanzamiento: %d", codigo)
	}

	esperarHasta(t, "trabajo con error", func() bool {
		estado := e.estado(t)
		return len(estado.Historial) == 1
	})

	estado := e.estado(t)
	if estado.Estado != distribucion.EstadoError || estado.Trabajo.Estado != distribucion.TrabajoFallido || estado.Trabajo.Error == "" {
		t.Fatalf("se esperaba trabajo con error: %+v", estado)
	}
	if len(estado.Workers) != 1 || estado.Workers[0].ID != "worker-a" {
		t.Fatalf("solo debía quedar worker-a: %+v", estado.Workers)
	}

	// El worker sano quedó sincronizado y completa un trabajo nuevo.
	if codigo, _ := e.lanzar(t, `{"epocas":1,"lote":256}`); codigo != http.StatusAccepted {
		t.Fatalf("relanzamiento: %d", codigo)
	}
	esperarHasta(t, "trabajo recuperado", func() bool {
		estado := e.estado(t)
		return len(estado.Historial) == 2 && estado.Estado == distribucion.EstadoListo
	})
	if h := e.estado(t).Historial; h[1].Estado != distribucion.TrabajoCompletado {
		t.Fatalf("el trabajo tras el fallo debía completarse: %+v", h)
	}
}

func TestServicioRechazaRegistrosInvalidos(t *testing.T) {
	e := nuevoEntorno(t)

	e.iniciarWorker(t, "worker-a")
	esperarHasta(t, "un worker", func() bool { return len(e.estado(t).Workers) == 1 })

	// Identificador duplicado.
	duplicado := e.iniciarWorker(t, "worker-a")
	select {
	case err := <-duplicado:
		if err == nil {
			t.Fatal("el duplicado debía rechazarse")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("el duplicado no recibió respuesta")
	}

	// Dataset incompatible.
	procesador, _ := worker.NuevoProcesador("worker-x", datosPrueba()[:5])
	if err := worker.EjecutarTCP(e.tcp.Addr().String(), procesador); err == nil {
		t.Fatal("un dataset incompatible debía rechazarse")
	}

	if n := len(e.estado(t).Workers); n != 1 {
		t.Fatalf("debía quedar un worker, hay %d", n)
	}
}

func TestRutaTrabajo(t *testing.T) {
	if got := rutaTrabajo("modelos/modelo_pc4.json", "trabajo-3"); got != "modelos/modelo_pc4_trabajo-3.json" {
		t.Fatalf("ruta incorrecta: %s", got)
	}
}
