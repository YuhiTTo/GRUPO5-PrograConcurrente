package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"grupo5-prograconcurrente/distribucion"
	"grupo5-prograconcurrente/modelocontrolado"
	"grupo5-prograconcurrente/monitoreo"
	"grupo5-prograconcurrente/persistencia"
	"grupo5-prograconcurrente/seguridad"
	"grupo5-prograconcurrente/tiemporeal"
)

// Almacen es la persistencia que usa la API (MongoDB en producción).
type Almacen interface {
	Guardar(ctx context.Context, documento persistencia.DocumentoPrediccion) (string, error)
	BuscarPorID(ctx context.Context, id string) (*persistencia.DocumentoPrediccion, error)
	Listar(ctx context.Context, limite int) ([]persistencia.ResumenPrediccion, error)
	Estadisticas(ctx context.Context, desde time.Time) (*persistencia.Estadisticas, error)
	Ping(ctx context.Context) error
}

// Cache es la caché opcional (Redis). Sus métodos nunca deben fallar.
type Cache interface {
	Obtener(ctx context.Context, clave string) ([]byte, bool)
	Guardar(ctx context.Context, clave string, valor []byte, ttl time.Duration)
	Ping(ctx context.Context) bool
}

// Predictor calcula la probabilidad de riesgo de un registro.
type Predictor interface {
	Predecir(registro modelocontrolado.Registro) (modelocontrolado.Prediccion, error)
}

// ClienteCoordinador consulta y controla el coordinador TCP.
type ClienteCoordinador interface {
	Estado(ctx context.Context) (*distribucion.EstadoServicio, error)
	Lanzar(ctx context.Context, solicitud distribucion.SolicitudTrabajo) (int, map[string]string, error)
}

// Dependencias agrupa lo necesario para construir el servidor.
type Dependencias struct {
	Almacen      Almacen
	Cache        Cache
	Modelo       Predictor
	InfoModelo   InfoModelo
	Coordinador  ClienteCoordinador
	Firmador     *seguridad.Firmador
	Credenciales *seguridad.Credenciales
	CORS         *seguridad.PoliticaCORS
	Proxy        *seguridad.ProxyConfiable
	Logs         *monitoreo.RegistroLogs
}

// Servidor contiene el estado de la API y sus manejadores HTTP.
type Servidor struct {
	Dependencias

	hub       *tiemporeal.Hub
	limitador *seguridad.Limitador
	latencia  *monitoreo.RegistradorLatencia
	cache     monitoreo.ContadoresCache
	cpu       *monitoreo.MuestreadorCPU
	inicio    time.Time
	ctx       context.Context

	intervaloSondeo   time.Duration
	intervaloMetricas time.Duration

	mu                 sync.RWMutex
	estadoCoordinador  *distribucion.EstadoServicio
	ultimaClaveTrabajo string
}

// NuevoServidor crea el servidor. ctx limita la vida de las conexiones
// WebSocket y de las goroutines de difusión.
func NuevoServidor(ctx context.Context, d Dependencias) *Servidor {
	if d.Logs == nil {
		d.Logs = monitoreo.NuevoRegistroLogs("api", 200)
	}

	return &Servidor{
		Dependencias:      d,
		hub:               tiemporeal.NuevoHub(),
		limitador:         seguridad.NuevoLimitador(5, time.Minute),
		latencia:          monitoreo.NuevoRegistradorLatencia(2048),
		cpu:               monitoreo.NuevoMuestreadorCPU(),
		inicio:            time.Now().UTC(),
		ctx:               ctx,
		intervaloSondeo:   time.Second,
		intervaloMetricas: 2 * time.Second,
	}
}

// Iniciar lanza el Hub y la goroutine de sondeo y difusión.
func (s *Servidor) Iniciar() {
	go s.hub.Ejecutar(s.ctx)
	go s.ejecutarDifusion()
}

// Hub devuelve el Hub de WebSocket.
func (s *Servidor) Hub() *tiemporeal.Hub {
	return s.hub
}

func responderJSON(w http.ResponseWriter, estado int, datos any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(estado)

	if err := json.NewEncoder(w).Encode(datos); err != nil {
		log.Printf("Error enviando JSON: %v", err)
	}
}

func responderError(w http.ResponseWriter, estado int, mensaje string) {
	responderJSON(w, estado, map[string]string{"error": mensaje})
}

// Rutas construye el enrutador con todas las políticas de seguridad.
func (s *Servidor) Rutas() http.Handler {
	mux := http.NewServeMux()

	conToken := func(h http.HandlerFunc) http.Handler {
		return seguridad.RequerirToken(s.Firmador, h)
	}
	soloAdmin := func(h http.HandlerFunc) http.Handler {
		return seguridad.RequerirToken(s.Firmador, seguridad.RequerirRol(seguridad.RolAdmin, h))
	}

	// Públicas.
	mux.HandleFunc("GET /openapi.json", s.manejarOpenAPI)
	mux.HandleFunc("GET /docs", s.manejarDocs)
	mux.HandleFunc("GET /health", s.manejarSalud)
	mux.HandleFunc("POST /api/v1/auth/login", s.manejarLogin)
	mux.HandleFunc("GET /api/v1/ws", s.manejarWebSocket)

	// Cualquier rol autenticado.
	mux.Handle("GET /api/v1/auth/yo", conToken(s.manejarYo))
	mux.Handle("POST /api/v1/predicciones", conToken(s.manejarPrediccion))
	mux.Handle("GET /api/v1/predicciones", conToken(s.manejarListado))
	mux.Handle("GET /api/v1/predicciones/{id}", conToken(s.manejarConsulta))
	mux.Handle("GET /api/v1/estadisticas", conToken(s.manejarEstadisticas))
	mux.Handle("GET /api/v1/modelo", conToken(s.manejarModelo))
	mux.Handle("GET /api/v1/entrenamiento/benchmark", conToken(s.manejarBenchmark))

	// Solo administradores.
	mux.Handle("GET /api/v1/cluster", soloAdmin(s.manejarCluster))
	mux.Handle("POST /api/v1/entrenamiento", soloAdmin(s.manejarEntrenamiento))

	return s.medir(seguridad.CabecerasSeguridad(s.CORS.Middleware(mux)))
}

// registroRespuesta conserva el código de estado para las métricas.
type registroRespuesta struct {
	http.ResponseWriter
	estado int
}

func (r *registroRespuesta) WriteHeader(estado int) {
	r.estado = estado
	r.ResponseWriter.WriteHeader(estado)
}

// Unwrap permite a http.ResponseController llegar al escritor original
// (necesario para tomar la conexión del WebSocket).
func (r *registroRespuesta) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

// medir registra la latencia de cada solicitud, salvo el WebSocket.
func (s *Servidor) medir(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/ws" {
			siguiente.ServeHTTP(w, r)
			return
		}

		inicio := time.Now()
		siguiente.ServeHTTP(&registroRespuesta{ResponseWriter: w, estado: http.StatusOK}, r)
		s.latencia.Registrar(time.Since(inicio))
	})
}

func (s *Servidor) manejarOpenAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(especificacionOpenAPI)
}

func (s *Servidor) manejarDocs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(paginaSwagger))
}

// manejarSalud informa el estado de la API y de sus dependencias.
func (s *Servidor) manejarSalud(w http.ResponseWriter, r *http.Request) {
	ctx, cancelar := context.WithTimeout(r.Context(), time.Second)
	defer cancelar()

	mongo := s.Almacen != nil && s.Almacen.Ping(ctx) == nil
	redis := s.Cache != nil && s.Cache.Ping(ctx)

	s.mu.RLock()
	coordinador := s.estadoCoordinador != nil
	s.mu.RUnlock()

	responderJSON(w, http.StatusOK, map[string]any{
		"estado":      "ok",
		"servicio":    "api-pc4",
		"mongo":       mongo,
		"redis":       redis,
		"coordinador": coordinador,
	})
}
