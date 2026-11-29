package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"grupo5-prograconcurrente/datos"
	"grupo5-prograconcurrente/distribucion"
	"grupo5-prograconcurrente/modelocontrolado"
	"grupo5-prograconcurrente/monitoreo"
)

// Parámetros del modo servicio.
const (
	intervaloLatido    = 30 * time.Second
	timeoutLatido      = 5 * time.Second
	maximoHistorial    = 20
	capacidadLogs      = 200
	logsEnEstado       = 50
	tamanoMaximoCuerpo = 4 * 1024
)

// workerServicio es un worker registrado de forma permanente.
type workerServicio struct {
	conexionWorker

	direccion string
	desde     time.Time
	lotes     int
	ultimoMs  int64
	totalMs   int64
}

// servicio mantiene el clúster entre trabajos. Todo su estado se protege
// con mu; las conexiones se escriben con el candado propio de cada worker.
type servicio struct {
	mu sync.Mutex

	config     *modelocontrolado.Modelo
	rutaSalida string
	logs       *monitoreo.RegistroLogs
	latido     time.Duration

	workers   map[string]*workerServicio
	ocupado   bool
	secuencia int
	trabajo   *distribucion.EstadoTrabajo
	historial []distribucion.ResumenTrabajo

	// alIniciarTrabajo se usa en pruebas para pausar un trabajo.
	alIniciarTrabajo func(id string)
	terminados       sync.WaitGroup
}

func nuevoServicio(
	config *modelocontrolado.Modelo,
	rutaSalida string,
	logs *monitoreo.RegistroLogs,
) *servicio {
	return &servicio{
		config:     config,
		rutaSalida: rutaSalida,
		logs:       logs,
		latido:     intervaloLatido,
		workers:    make(map[string]*workerServicio),
	}
}

// ejecutarServicio inicia el modo servicio y bloquea hasta recibir una
// señal de terminación.
func ejecutarServicio(
	direccionTCP string,
	direccionHTTP string,
	rutaModelo string,
	rutaSalida string,
) error {
	config, err := modelocontrolado.CargarModelo(rutaModelo)
	if err != nil {
		return err
	}

	if config.RegistrosEntrenamiento <= 0 {
		return fmt.Errorf("cantidad de registros de entrenamiento inválida")
	}

	logs := monitoreo.NuevoRegistroLogs("coordinador", capacidadLogs)
	log.SetOutput(io.MultiWriter(os.Stderr, logs))

	ctx, cancelar := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancelar()

	listener, err := distribucion.EscucharTCP(direccionTCP)
	if err != nil {
		return err
	}

	s := nuevoServicio(config, rutaSalida, logs)

	servidor := &http.Server{
		Addr:              direccionHTTP,
		Handler:           s.rutas(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errHTTP := make(chan error, 1)
	go func() {
		errHTTP <- servidor.ListenAndServe()
	}()

	log.Printf("Coordinador en modo servicio: TCP %s, HTTP %s", direccionTCP, direccionHTTP)

	go s.latidos(ctx)
	go s.aceptar(ctx, listener)

	select {
	case <-ctx.Done():
	case err := <-errHTTP:
		if !errors.Is(err, http.ErrServerClosed) {
			cancelar()
			listener.Close()
			s.cerrarWorkers()
			return fmt.Errorf("servidor HTTP: %w", err)
		}
	}

	log.Println("Deteniendo coordinador")
	listener.Close()

	ctxApagado, cancelarApagado := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelarApagado()
	_ = servidor.Shutdown(ctxApagado)

	s.cerrarWorkers()
	return nil
}

// aceptar registra workers de forma continua.
func (s *servicio) aceptar(ctx context.Context, listener net.Listener) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return
			}
			log.Printf("Error aceptando worker: %v", err)
			time.Sleep(100 * time.Millisecond)
			continue
		}

		go s.registrar(conn)
	}
}

// registrar valida un worker con las mismas reglas del modo por lotes.
func (s *servicio) registrar(conn net.Conn) {
	mensaje, err := distribucion.RecibirMensajeTCP(conn, distribucion.TimeoutMensaje)
	if err != nil {
		log.Printf("Error recibiendo registro: %v", err)
		conn.Close()
		return
	}

	// Reservar el identificador bajo el candado evita duplicados entre
	// registros simultáneos.
	s.mu.Lock()
	_, duplicado := s.workers[mensaje.WorkerID]
	motivo := motivoRechazo(mensaje, duplicado, s.config.RegistrosEntrenamiento)

	var w *workerServicio
	if motivo == "" {
		w = &workerServicio{
			conexionWorker: conexionWorker{
				ID:        mensaje.WorkerID,
				Conn:      conn,
				escritura: &sync.Mutex{},
			},
			direccion: conn.RemoteAddr().String(),
			desde:     time.Now().UTC(),
		}
		s.workers[w.ID] = w
	}
	s.mu.Unlock()

	if motivo != "" {
		rechazarRegistro(conn, mensaje.WorkerID, motivo)
		return
	}

	if err := w.enviar(distribucion.Mensaje{
		Version:  distribucion.VersionProtocolo,
		Tipo:     distribucion.TipoRegistroOK,
		WorkerID: w.ID,
		Aceptado: true,
	}); err != nil {
		log.Printf("Error confirmando registro de %s: %v", w.ID, err)
		s.quitarWorker(w.ID, "")
		return
	}

	log.Printf("Worker registrado: %s desde %s", w.ID, w.direccion)
}

// quitarWorker cierra y elimina un worker. motivo vacío no registra log.
func (s *servicio) quitarWorker(id string, motivo string) {
	s.mu.Lock()
	w, ok := s.workers[id]
	delete(s.workers, id)
	s.mu.Unlock()

	if ok {
		_ = w.Conn.Close()
		if motivo != "" {
			log.Printf("Worker %s retirado: %s", id, motivo)
		}
	}
}

func (s *servicio) cerrarWorkers() {
	s.mu.Lock()
	ids := make([]string, 0, len(s.workers))
	for id := range s.workers {
		ids = append(ids, id)
	}
	s.mu.Unlock()

	for _, id := range ids {
		s.quitarWorker(id, "")
	}
}

// latidos mantiene vivas las conexiones mientras no hay trabajos y
// detecta workers desconectados.
func (s *servicio) latidos(ctx context.Context) {
	ticker := time.NewTicker(s.latido)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}

		s.mu.Lock()
		if s.ocupado {
			s.mu.Unlock()
			continue
		}
		destino := make([]conexionWorker, 0, len(s.workers))
		for _, w := range s.workers {
			destino = append(destino, w.conexionWorker)
		}
		s.mu.Unlock()

		for _, w := range destino {
			w.escritura.Lock()
			err := distribucion.EnviarMensajeTCP(
				w.Conn,
				distribucion.Mensaje{
					Version: distribucion.VersionProtocolo,
					Tipo:    distribucion.TipoLatido,
				},
				timeoutLatido,
			)
			w.escritura.Unlock()

			if err != nil {
				s.quitarWorker(w.ID, "sin respuesta al latido")
			}
		}
	}
}

// errorSolicitud asocia un estado HTTP a un rechazo de trabajo.
type errorSolicitud struct {
	estado  int
	mensaje string
}

func (e *errorSolicitud) Error() string { return e.mensaje }

// lanzar inicia un trabajo en segundo plano si el clúster está libre.
func (s *servicio) lanzar(solicitud distribucion.SolicitudTrabajo) (string, error) {
	if err := solicitud.Validar(); err != nil {
		return "", &errorSolicitud{http.StatusBadRequest, err.Error()}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.ocupado {
		return "", &errorSolicitud{http.StatusConflict, "Ya hay un entrenamiento en curso"}
	}

	if len(s.workers) == 0 {
		return "", &errorSolicitud{http.StatusServiceUnavailable, "No hay workers registrados"}
	}

	if solicitud.Lote < len(s.workers) {
		return "", &errorSolicitud{http.StatusBadRequest, "El mini-lote debe ser mayor o igual al número de workers"}
	}

	conexiones := make([]conexionWorker, 0, len(s.workers))
	for _, w := range s.workers {
		conexiones = append(conexiones, w.conexionWorker)
	}
	sort.Slice(conexiones, func(i, j int) bool {
		return conexiones[i].ID < conexiones[j].ID
	})

	s.secuencia++
	id := fmt.Sprintf("trabajo-%d", s.secuencia)
	totalLotes := (s.config.RegistrosEntrenamiento + solicitud.Lote - 1) / solicitud.Lote

	s.ocupado = true
	s.trabajo = &distribucion.EstadoTrabajo{
		ID:         id,
		Estado:     distribucion.TrabajoEnCurso,
		Workers:    len(conexiones),
		Epocas:     solicitud.Epocas,
		Lote:       solicitud.Lote,
		Epoca:      1,
		TotalLotes: totalLotes,
		Inicio:     time.Now().UTC(),
	}

	s.terminados.Add(1)
	go s.ejecutarTrabajo(id, conexiones, solicitud)

	return id, nil
}

// ejecutarTrabajo entrena con los workers indicados y actualiza el estado.
func (s *servicio) ejecutarTrabajo(
	id string,
	conexiones []conexionWorker,
	solicitud distribucion.SolicitudTrabajo,
) {
	defer s.terminados.Done()

	if s.alIniciarTrabajo != nil {
		s.alIniciarTrabajo(id)
	}

	log.Printf(
		"Inicio de %s: %d workers, %d épocas, mini-lote %d",
		id, len(conexiones), solicitud.Epocas, solicitud.Lote,
	)

	duracion, salida, err := s.entrenar(id, conexiones, solicitud)

	if err != nil {
		var fallo *errorWorker
		if errors.As(err, &fallo) {
			s.recuperar(conexiones, fallo)
		}
		log.Printf("Error en %s: %v", id, err)
	} else {
		log.Printf("Fin de %s en %v; modelo guardado en %s", id, duracion, salida)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	t := s.trabajo
	t.DuracionMs = time.Since(t.Inicio).Milliseconds()
	if err != nil {
		t.Estado = distribucion.TrabajoFallido
		t.Error = err.Error()
	} else {
		t.Estado = distribucion.TrabajoCompletado
		t.Progreso = 100
		t.Salida = salida
	}

	s.historial = append(s.historial, distribucion.ResumenTrabajo{
		ID:         t.ID,
		Estado:     t.Estado,
		Workers:    t.Workers,
		Epocas:     t.Epocas,
		Lote:       t.Lote,
		DuracionMs: t.DuracionMs,
		Fin:        time.Now().UTC(),
		Error:      t.Error,
	})
	if len(s.historial) > maximoHistorial {
		s.historial = s.historial[len(s.historial)-maximoHistorial:]
	}

	s.ocupado = false
}

// entrenar ejecuta el entrenamiento distribuido y guarda el resultado.
func (s *servicio) entrenar(
	id string,
	conexiones []conexionWorker,
	solicitud distribucion.SolicitudTrabajo,
) (time.Duration, string, error) {
	config := s.config

	modelo := &modelocontrolado.Modelo{
		PesoPositivo:           config.PesoPositivo,
		TasaAdam:               config.TasaAdam,
		UsaDescripcion:         config.UsaDescripcion,
		RegistrosEntrenamiento: config.RegistrosEntrenamiento,
		Pesos:                  make([]float64, modelocontrolado.DimensionModelo),
	}

	optimizador, err := modelocontrolado.NuevoOptimizadorAdamW(config.TasaAdam)
	if err != nil {
		return 0, "", err
	}

	// Cada worker reinicia su barajado para reproducir la secuencia de PC3.
	for i, w := range conexiones {
		if err := w.enviar(distribucion.Mensaje{
			Version: distribucion.VersionProtocolo,
			Tipo:    distribucion.TipoInicioTrabajo,
			JobID:   id,
		}); err != nil {
			return 0, "", &errorWorker{
				Indice: i,
				Err:    fmt.Errorf("error iniciando trabajo en %s: %w", w.ID, err),
			}
		}
	}

	duracion, err := ejecutarEntrenamiento(
		conexiones,
		modelo,
		optimizador,
		solicitud.Epocas,
		solicitud.Lote,
		func(a avanceLote) { s.registrarAvance(conexiones, a) },
	)
	if err != nil {
		return 0, "", err
	}

	salida := rutaTrabajo(s.rutaSalida, id)

	resultado := resultadoPC4{
		Descripcion: "Modelo PC4 entrenado mediante distribución TCP (modo servicio). El umbral debe calibrarse con validación antes de utilizarlo como clasificador.",

		AnioInicioEntrenamiento: config.AnioInicioEntrenamiento,
		AnioFinEntrenamiento:    config.AnioFinEntrenamiento,
		AnioValidacion:          config.AnioValidacion,

		Workers:             len(conexiones),
		EpocasEntrenadas:    solicitud.Epocas,
		EpocasReferenciaPC3: config.MejorEpoca,
		TamanoLote:          solicitud.Lote,
		Semilla:             datos.SemillaEntrenamiento,
		PesoPositivo:        config.PesoPositivo,
		TasaAdam:            config.TasaAdam,

		UsaDescripcion:         config.UsaDescripcion,
		RegistrosEntrenamiento: config.RegistrosEntrenamiento,
		RegistrosValidacion:    config.RegistrosValidacion,
		DuracionEntrenamiento:  duracion.String(),

		Pesos: modelo.Pesos,
	}

	if err := guardarResultado(salida, resultado); err != nil {
		return 0, "", fmt.Errorf("error guardando modelo: %w", err)
	}

	return duracion, salida, nil
}

// rutaTrabajo agrega el identificador del trabajo al nombre de salida.
func rutaTrabajo(rutaSalida, id string) string {
	extension := filepath.Ext(rutaSalida)
	base := strings.TrimSuffix(rutaSalida, extension)
	if extension == "" {
		extension = ".json"
	}
	return base + "_" + id + extension
}

func (s *servicio) registrarAvance(conexiones []conexionWorker, a avanceLote) {
	s.mu.Lock()
	defer s.mu.Unlock()

	t := s.trabajo
	t.Epoca = a.Epoca
	t.LoteActual = a.Lote
	t.TotalLotes = a.TotalLotes
	t.DuracionMs = time.Since(t.Inicio).Milliseconds()

	completados := (a.Epoca-1)*a.TotalLotes + a.Lote
	t.Progreso = float64(int(float64(completados)/float64(t.Epocas*a.TotalLotes)*1000)) / 10

	for i, c := range conexiones {
		if w, ok := s.workers[c.ID]; ok && i < len(a.TiemposMs) {
			w.lotes++
			w.ultimoMs = a.TiemposMs[i]
			w.totalMs += a.TiemposMs[i]
		}
	}
}

// recuperar retira al worker que falló y lee las respuestas pendientes de
// los demás para que el protocolo quede sincronizado para el próximo
// trabajo. Un worker que no responde también se retira.
func (s *servicio) recuperar(conexiones []conexionWorker, fallo *errorWorker) {
	if fallo.Indice >= 0 && fallo.Indice < len(conexiones) {
		s.quitarWorker(conexiones[fallo.Indice].ID, fallo.Err.Error())
	}

	for _, i := range fallo.Pendientes {
		if i < 0 || i >= len(conexiones) || i == fallo.Indice {
			continue
		}

		w := conexiones[i]
		respuesta, err := distribucion.RecibirMensajeTCP(w.Conn, distribucion.TimeoutMensaje)
		if err != nil || respuesta.Tipo != distribucion.TipoGradiente {
			s.quitarWorker(w.ID, "respuesta pendiente inválida tras un fallo")
		}
	}
}

// estado devuelve una copia del estado actual.
func (s *servicio) estado() distribucion.EstadoServicio {
	s.mu.Lock()
	defer s.mu.Unlock()

	resultado := distribucion.EstadoServicio{
		Workers:   make([]distribucion.EstadoWorker, 0, len(s.workers)),
		Historial: append([]distribucion.ResumenTrabajo{}, s.historial...),
	}

	for _, w := range s.workers {
		promedio := 0.0
		if w.lotes > 0 {
			promedio = float64(int(float64(w.totalMs)/float64(w.lotes)*10)) / 10
		}
		resultado.Workers = append(resultado.Workers, distribucion.EstadoWorker{
			ID:             w.ID,
			Direccion:      w.direccion,
			ConectadoDesde: w.desde,
			Lotes:          w.lotes,
			UltimoMs:       w.ultimoMs,
			PromedioMs:     promedio,
		})
	}
	sort.Slice(resultado.Workers, func(i, j int) bool {
		return resultado.Workers[i].ID < resultado.Workers[j].ID
	})

	if s.trabajo != nil {
		copia := *s.trabajo
		if copia.Estado == distribucion.TrabajoEnCurso {
			copia.DuracionMs = time.Since(copia.Inicio).Milliseconds()
		}
		resultado.Trabajo = &copia
	}

	switch {
	case s.ocupado:
		resultado.Estado = distribucion.EstadoEntrenando
	case s.trabajo != nil && s.trabajo.Estado == distribucion.TrabajoFallido:
		resultado.Estado = distribucion.EstadoError
	case len(s.workers) == 0:
		resultado.Estado = distribucion.EstadoEsperando
	default:
		resultado.Estado = distribucion.EstadoListo
	}

	if s.logs != nil {
		resultado.Logs = s.logs.Ultimas(logsEnEstado)
	}

	return resultado
}

func responderJSON(w http.ResponseWriter, estado int, datos any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(estado)
	_ = json.NewEncoder(w).Encode(datos)
}

// rutas expone el control HTTP del coordinador.
func (s *servicio) rutas() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /estado", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, http.StatusOK, s.estado())
	})

	mux.HandleFunc("POST /trabajos", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, tamanoMaximoCuerpo)

		var solicitud distribucion.SolicitudTrabajo
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&solicitud); err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]string{
				"error": "JSON de entrada inválido",
			})
			return
		}

		id, err := s.lanzar(solicitud)
		if err != nil {
			estado := http.StatusInternalServerError
			var rechazo *errorSolicitud
			if errors.As(err, &rechazo) {
				estado = rechazo.estado
			}
			responderJSON(w, estado, map[string]string{"error": err.Error()})
			return
		}

		responderJSON(w, http.StatusAccepted, distribucion.RespuestaTrabajo{TrabajoID: id})
	})

	return mux
}
