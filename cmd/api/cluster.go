package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"grupo5-prograconcurrente/distribucion"
	"grupo5-prograconcurrente/monitoreo"
	"grupo5-prograconcurrente/seguridad"
)

// ErrCoordinadorNoConfigurado indica que COORDINADOR_URL está vacío.
var ErrCoordinadorNoConfigurado = errors.New("coordinador no configurado")

// clienteHTTPCoordinador habla con el modo servicio del coordinador.
type clienteHTTPCoordinador struct {
	base    string
	cliente *http.Client
}

// NuevoClienteCoordinador crea el cliente para COORDINADOR_URL.
func NuevoClienteCoordinador(base string) ClienteCoordinador {
	return &clienteHTTPCoordinador{
		base:    strings.TrimRight(strings.TrimSpace(base), "/"),
		cliente: &http.Client{Timeout: 3 * time.Second},
	}
}

func (c *clienteHTTPCoordinador) Estado(ctx context.Context) (*distribucion.EstadoServicio, error) {
	if c.base == "" {
		return nil, ErrCoordinadorNoConfigurado
	}

	solicitud, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/estado", nil)
	if err != nil {
		return nil, err
	}

	respuesta, err := c.cliente.Do(solicitud)
	if err != nil {
		return nil, err
	}
	defer respuesta.Body.Close()

	if respuesta.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("coordinador respondió %d", respuesta.StatusCode)
	}

	var estado distribucion.EstadoServicio
	if err := json.NewDecoder(io.LimitReader(respuesta.Body, 4<<20)).Decode(&estado); err != nil {
		return nil, fmt.Errorf("estado del coordinador inválido: %w", err)
	}

	return &estado, nil
}

func (c *clienteHTTPCoordinador) Lanzar(
	ctx context.Context,
	solicitud distribucion.SolicitudTrabajo,
) (int, map[string]string, error) {
	if c.base == "" {
		return 0, nil, ErrCoordinadorNoConfigurado
	}

	cuerpo, _ := json.Marshal(solicitud)

	peticion, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/trabajos", bytes.NewReader(cuerpo))
	if err != nil {
		return 0, nil, err
	}
	peticion.Header.Set("Content-Type", "application/json")

	respuesta, err := c.cliente.Do(peticion)
	if err != nil {
		return 0, nil, err
	}
	defer respuesta.Body.Close()

	datos := map[string]string{}
	if err := json.NewDecoder(io.LimitReader(respuesta.Body, 64<<10)).Decode(&datos); err != nil {
		return 0, nil, fmt.Errorf("respuesta del coordinador inválida: %w", err)
	}

	return respuesta.StatusCode, datos, nil
}

// EstadoCoordinadorAPI es la vista del coordinador en /api/v1/cluster.
type EstadoCoordinadorAPI struct {
	Disponible bool                          `json:"disponible"`
	Estado     string                        `json:"estado"`
	Workers    []distribucion.EstadoWorker   `json:"workers"`
	Trabajo    *distribucion.EstadoTrabajo   `json:"trabajo"`
	Historial  []distribucion.ResumenTrabajo `json:"historial"`
}

// MetricasAPI son las métricas del propio proceso de la API.
type MetricasAPI struct {
	CPUPorcentaje float64               `json:"cpu_porcentaje"`
	MemoriaMB     float64               `json:"memoria_mb"`
	Goroutines    int                   `json:"goroutines"`
	Solicitudes   uint64                `json:"solicitudes"`
	LatenciaMs    monitoreo.Percentiles `json:"latencia_ms"`
	Cache         monitoreo.EstadoCache `json:"cache"`
	Inicio        time.Time             `json:"inicio"`
	ClientesWS    int                   `json:"clientes_ws"`
}

// EstadoCluster es la respuesta de /api/v1/cluster y del evento "metricas".
type EstadoCluster struct {
	Coordinador EstadoCoordinadorAPI   `json:"coordinador"`
	API         MetricasAPI            `json:"api"`
	Logs        []monitoreo.EntradaLog `json:"logs"`
}

const logsEnCluster = 50

// estadoCluster combina el último sondeo del coordinador con las métricas
// y logs de la API.
func (s *Servidor) estadoCluster() EstadoCluster {
	s.mu.RLock()
	coordinador := s.estadoCoordinador
	s.mu.RUnlock()

	vista := EstadoCoordinadorAPI{
		Estado:    distribucion.EstadoError,
		Workers:   []distribucion.EstadoWorker{},
		Historial: []distribucion.ResumenTrabajo{},
	}

	logs := s.Logs.Ultimas(logsEnCluster)

	if coordinador != nil {
		vista.Disponible = true
		vista.Estado = coordinador.Estado
		vista.Trabajo = coordinador.Trabajo
		if coordinador.Workers != nil {
			vista.Workers = coordinador.Workers
		}
		if coordinador.Historial != nil {
			vista.Historial = coordinador.Historial
		}
		logs = append(logs, coordinador.Logs...)
	}

	sort.SliceStable(logs, func(i, j int) bool {
		return logs[i].Hora.Before(logs[j].Hora)
	})
	if len(logs) > logsEnCluster {
		logs = logs[len(logs)-logsEnCluster:]
	}

	return EstadoCluster{
		Coordinador: vista,
		API: MetricasAPI{
			CPUPorcentaje: s.cpu.Porcentaje(),
			MemoriaMB:     monitoreo.MemoriaMB(),
			Goroutines:    monitoreo.Goroutines(),
			Solicitudes:   s.latencia.Solicitudes(),
			LatenciaMs:    s.latencia.Percentiles(),
			Cache:         s.cache.Estado(),
			Inicio:        s.inicio,
			ClientesWS:    s.hub.Conectados(),
		},
		Logs: logs,
	}
}

func (s *Servidor) manejarCluster(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, s.estadoCluster())
}

// manejarEntrenamiento lanza un trabajo distribuido en el coordinador.
func (s *Servidor) manejarEntrenamiento(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4*1024)

	var solicitud distribucion.SolicitudTrabajo
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&solicitud); err != nil {
		responderError(w, http.StatusBadRequest, "JSON de entrada inválido")
		return
	}

	if err := solicitud.Validar(); err != nil {
		responderError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctx, cancelar := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancelar()

	estado, datos, err := s.Coordinador.Lanzar(ctx, solicitud)
	if err != nil {
		log.Printf("Coordinador no disponible al lanzar entrenamiento: %v", err)
		responderError(w, http.StatusServiceUnavailable, "Coordinador no disponible")
		return
	}

	claims, _ := seguridad.ClaimsDesdeContexto(r.Context())

	switch estado {
	case http.StatusAccepted:
		log.Printf(
			"Entrenamiento %s lanzado por %s: %d épocas, mini-lote %d",
			datos["trabajo_id"], claims.Usuario, solicitud.Epocas, solicitud.Lote,
		)
		responderJSON(w, http.StatusAccepted, map[string]string{"trabajo_id": datos["trabajo_id"]})
		go s.sondearCoordinador()

	case http.StatusBadRequest, http.StatusConflict, http.StatusServiceUnavailable:
		mensaje := datos["error"]
		if mensaje == "" {
			mensaje = http.StatusText(estado)
		}
		responderError(w, estado, mensaje)

	default:
		responderError(w, http.StatusBadGateway, "Respuesta inesperada del coordinador")
	}
}

// claveTrabajo resume el estado visible de un trabajo para detectar cambios.
func claveTrabajo(t *distribucion.EstadoTrabajo) string {
	if t == nil {
		return ""
	}
	return fmt.Sprintf("%s|%s|%d|%d", t.ID, t.Estado, t.Epoca, t.LoteActual)
}

// sondearCoordinador actualiza el estado en caché y difunde el trabajo si
// cambió. Un coordinador caído deja el estado como no disponible.
func (s *Servidor) sondearCoordinador() {
	ctx, cancelar := context.WithTimeout(s.ctx, 900*time.Millisecond)
	defer cancelar()

	estado, err := s.Coordinador.Estado(ctx)

	s.mu.Lock()
	anterior := s.estadoCoordinador
	if err != nil {
		s.estadoCoordinador = nil
	} else {
		s.estadoCoordinador = estado
	}

	var trabajo *distribucion.EstadoTrabajo
	if estado != nil {
		trabajo = estado.Trabajo
	}
	clave := claveTrabajo(trabajo)
	cambio := clave != s.ultimaClaveTrabajo
	s.ultimaClaveTrabajo = clave
	s.mu.Unlock()

	if err != nil && anterior != nil && !errors.Is(err, ErrCoordinadorNoConfigurado) {
		log.Printf("Coordinador no disponible: %v", err)
	}
	if err == nil && anterior == nil {
		log.Printf("Coordinador disponible: %s", estado.Estado)
	}

	if cambio && trabajo != nil {
		s.hub.Difundir("entrenamiento", trabajo, "")
	}
}

// ejecutarDifusion sondea el coordinador cada segundo y difunde las
// métricas a los administradores cada dos segundos.
func (s *Servidor) ejecutarDifusion() {
	sondeo := time.NewTicker(s.intervaloSondeo)
	defer sondeo.Stop()

	metricas := time.NewTicker(s.intervaloMetricas)
	defer metricas.Stop()

	s.sondearCoordinador()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-sondeo.C:
			s.sondearCoordinador()
		case <-metricas.C:
			if s.hub.Conectados() > 0 {
				s.hub.Difundir("metricas", s.estadoCluster(), seguridad.RolAdmin)
			}
		}
	}
}
