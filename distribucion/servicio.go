package distribucion

import (
	"fmt"
	"time"

	"grupo5-prograconcurrente/monitoreo"
)

// Estados del coordinador en modo servicio.
const (
	EstadoEsperando  = "esperando"
	EstadoListo      = "listo"
	EstadoEntrenando = "entrenando"
	EstadoError      = "error"
)

// Estados de un trabajo de entrenamiento.
const (
	TrabajoEnCurso    = "en_curso"
	TrabajoCompletado = "completado"
	TrabajoFallido    = "error"
)

// Límites de los parámetros que acepta un trabajo.
const (
	EpocasMinimas = 1
	EpocasMaximas = 5
	LoteMinimo    = 256
	LoteMaximo    = 65536
)

// SolicitudTrabajo son los parámetros de un entrenamiento lanzado por HTTP.
type SolicitudTrabajo struct {
	Epocas int `json:"epocas"`
	Lote   int `json:"lote"`
}

// Validar comprueba los rangos permitidos.
func (s SolicitudTrabajo) Validar() error {
	if s.Epocas < EpocasMinimas || s.Epocas > EpocasMaximas {
		return fmt.Errorf("epocas debe estar entre %d y %d", EpocasMinimas, EpocasMaximas)
	}
	if s.Lote < LoteMinimo || s.Lote > LoteMaximo {
		return fmt.Errorf("lote debe estar entre %d y %d", LoteMinimo, LoteMaximo)
	}
	return nil
}

// RespuestaTrabajo se devuelve al aceptar un trabajo.
type RespuestaTrabajo struct {
	TrabajoID string `json:"trabajo_id"`
}

// EstadoWorker describe un worker conectado.
type EstadoWorker struct {
	ID             string    `json:"id"`
	Direccion      string    `json:"direccion"`
	ConectadoDesde time.Time `json:"conectado_desde"`
	Lotes          int       `json:"lotes"`
	UltimoMs       int64     `json:"ultimo_ms"`
	PromedioMs     float64   `json:"promedio_ms"`
}

// EstadoTrabajo describe el trabajo actual o el último ejecutado.
type EstadoTrabajo struct {
	ID         string    `json:"id"`
	Estado     string    `json:"estado"`
	Workers    int       `json:"workers"`
	Epocas     int       `json:"epocas"`
	Lote       int       `json:"lote"`
	Epoca      int       `json:"epoca"`
	LoteActual int       `json:"lote_actual"`
	TotalLotes int       `json:"total_lotes"`
	Progreso   float64   `json:"progreso"`
	Inicio     time.Time `json:"inicio"`
	DuracionMs int64     `json:"duracion_ms"`
	Error      string    `json:"error,omitempty"`
	Salida     string    `json:"salida,omitempty"`
}

// ResumenTrabajo es una entrada del historial de trabajos terminados.
type ResumenTrabajo struct {
	ID         string    `json:"id"`
	Estado     string    `json:"estado"`
	Workers    int       `json:"workers"`
	Epocas     int       `json:"epocas"`
	Lote       int       `json:"lote"`
	DuracionMs int64     `json:"duracion_ms"`
	Fin        time.Time `json:"fin"`
	Error      string    `json:"error,omitempty"`
}

// EstadoServicio es la respuesta de GET /estado del coordinador.
type EstadoServicio struct {
	Estado    string                 `json:"estado"`
	Workers   []EstadoWorker         `json:"workers"`
	Trabajo   *EstadoTrabajo         `json:"trabajo"`
	Historial []ResumenTrabajo       `json:"historial"`
	Logs      []monitoreo.EntradaLog `json:"logs,omitempty"`
}
