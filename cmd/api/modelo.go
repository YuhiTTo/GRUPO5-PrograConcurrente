package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
)

// MatrizConfusion resume un conjunto de evaluación del modelo PC3.
type MatrizConfusion struct {
	Total     int     `json:"total"`
	VP        int     `json:"vp"`
	VN        int     `json:"vn"`
	FP        int     `json:"fp"`
	FN        int     `json:"fn"`
	Exactitud float64 `json:"exactitud"`
	Precision float64 `json:"precision"`
	Recall    float64 `json:"recall"`
	F1        float64 `json:"f1"`
}

// EpocaHistorial es una fila del historial de entrenamiento de PC3.
type EpocaHistorial struct {
	Epoca          int     `json:"epoca"`
	LossValidacion float64 `json:"loss_validacion"`
	AUCValidacion  float64 `json:"auc_roc_validacion"`
}

// InfoModelo son las métricas publicadas en /api/v1/modelo.
type InfoModelo struct {
	Descripcion             string           `json:"descripcion"`
	AnioInicioEntrenamiento int              `json:"anio_inicio_entrenamiento"`
	AnioFinEntrenamiento    int              `json:"anio_fin_entrenamiento"`
	AnioValidacion          int              `json:"anio_validacion"`
	RegistrosEntrenamiento  int              `json:"registros_entrenamiento"`
	RegistrosValidacion     int              `json:"registros_validacion"`
	Umbral                  float64          `json:"umbral"`
	AUCValidacion           float64          `json:"auc_validacion"`
	AUCPrueba               float64          `json:"auc_prueba"`
	APValidacion            float64          `json:"ap_validacion"`
	APPrueba                float64          `json:"ap_prueba"`
	Validacion              MatrizConfusion  `json:"validacion"`
	Prueba                  MatrizConfusion  `json:"prueba"`
	Historial               []EpocaHistorial `json:"historial"`
}

// CargarInfoModelo lee las métricas del archivo del modelo PC3, cuyas
// claves difieren de las expuestas por la API.
func CargarInfoModelo(ruta string) (InfoModelo, error) {
	var info InfoModelo

	contenido, err := os.ReadFile(ruta)
	if err != nil {
		return info, fmt.Errorf("no se pudo leer el modelo: %w", err)
	}

	var archivo struct {
		Descripcion             string           `json:"descripcion"`
		AnioInicioEntrenamiento int              `json:"anio_inicio_entrenamiento"`
		AnioFinEntrenamiento    int              `json:"anio_fin_entrenamiento"`
		AnioValidacion          int              `json:"anio_validacion"`
		RegistrosEntrenamiento  int              `json:"registros_entrenamiento"`
		RegistrosValidacion     int              `json:"registros_validacion"`
		Umbral                  float64          `json:"umbral_seleccionado_en_validacion"`
		AUCValidacion           float64          `json:"auc_roc_validacion"`
		AUCPrueba               float64          `json:"auc_roc_prueba_exploratoria"`
		APValidacion            float64          `json:"average_precision_validacion"`
		APPrueba                float64          `json:"average_precision_prueba_exploratoria"`
		Validacion              MatrizConfusion  `json:"validacion"`
		Prueba                  MatrizConfusion  `json:"prueba_exploratoria"`
		Historial               []EpocaHistorial `json:"historial"`
	}

	if err := json.Unmarshal(contenido, &archivo); err != nil {
		return info, fmt.Errorf("modelo con formato inválido: %w", err)
	}

	info = InfoModelo(archivo)
	if info.Historial == nil {
		info.Historial = []EpocaHistorial{}
	}

	return info, nil
}

func (s *Servidor) manejarModelo(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, s.InfoModelo)
}

// PuntoParalelo es una fila del benchmark de goroutines de PC3.
type PuntoParalelo struct {
	Workers     int     `json:"workers"`
	TiempoMs    int     `json:"tiempo_ms"`
	Aceleracion float64 `json:"aceleracion"`
	Eficiencia  float64 `json:"eficiencia"`
}

// PuntoCluster es el promedio del benchmark TCP de PC4 por workers.
type PuntoCluster struct {
	Workers          int     `json:"workers"`
	TiempoMsPromedio float64 `json:"tiempo_ms_promedio"`
	Repeticiones     int     `json:"repeticiones"`
}

// benchmarkParalelo copia data/comparacion_workers.csv (PC3, goroutines).
var benchmarkParalelo = []PuntoParalelo{
	{Workers: 1, TiempoMs: 20083, Aceleracion: 1.000, Eficiencia: 1.000},
	{Workers: 2, TiempoMs: 10435, Aceleracion: 1.925, Eficiencia: 0.962},
	{Workers: 4, TiempoMs: 6219, Aceleracion: 3.229, Eficiencia: 0.807},
	{Workers: 8, TiempoMs: 4164, Aceleracion: 4.823, Eficiencia: 0.603},
}

// medicionesCluster copia docs/evidencias/benchmark_pc4.csv (PC4, TCP):
// tiempo en milisegundos de cada repetición por cantidad de workers.
var medicionesCluster = []struct {
	workers int
	tiempos []float64
}{
	{1, []float64{170.760959, 157.320557, 157.481923, 159.243736, 158.862159}},
	{2, []float64{190.05068, 189.367188, 192.670498, 195.722338, 191.562305}},
	{4, []float64{283.51783, 339.169451, 287.037531, 284.01845, 285.436423}},
}

func benchmarkCluster() []PuntoCluster {
	resultado := make([]PuntoCluster, 0, len(medicionesCluster))

	for _, m := range medicionesCluster {
		suma := 0.0
		for _, t := range m.tiempos {
			suma += t
		}

		resultado = append(resultado, PuntoCluster{
			Workers:          m.workers,
			TiempoMsPromedio: math.Round(suma/float64(len(m.tiempos))*1000) / 1000,
			Repeticiones:     len(m.tiempos),
		})
	}

	return resultado
}

func (s *Servidor) manejarBenchmark(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, map[string]any{
		"paralelo": benchmarkParalelo,
		"cluster":  benchmarkCluster(),
	})
}
