package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"grupo5-prograconcurrente/cache"
	"grupo5-prograconcurrente/modelocontrolado"
	"grupo5-prograconcurrente/persistencia"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Datos enviados por el cliente.
type SolicitudPrediccion struct {
	OCID             string `json:"ocid"`
	Metodo           string `json:"metodo"`
	Categoria        string `json:"categoria"`
	FechaPublicacion string `json:"fecha_publicacion"`
	BuyerID          string `json:"buyer_id"`
	MetodoDetalle    string `json:"metodo_detalle"`
	Titulo           string `json:"titulo"`
	Descripcion      string `json:"descripcion"`
}

// Respuesta de la predicción.
type RespuestaPrediccion struct {
	ID             string  `json:"id,omitempty"`
	OCID           string  `json:"ocid"`
	Probabilidad   float64 `json:"probabilidad"`
	ClasePredicha  uint8   `json:"clase_predicha"`
	Umbral         float64 `json:"umbral"`
	Interpretacion string  `json:"interpretacion"`
	Modelo         string  `json:"modelo"`
}

// Tiempo de vida de las entradas de Redis.
const ttlCache = 10 * time.Minute

// Límite del cuerpo de una predicción.
const tamanoMaximoPrediccion = 1024 * 1024

// prediccionCacheada es la parte del resultado que depende solo de las
// características del modelo, por lo que se puede reutilizar.
type prediccionCacheada struct {
	Probabilidad  float64 `json:"probabilidad"`
	ClasePredicha uint8   `json:"clase_predicha"`
	Umbral        float64 `json:"umbral"`
}

// eventoPrediccion es el contenido del mensaje WebSocket "prediccion".
type eventoPrediccion struct {
	ID            string  `json:"id"`
	OCID          string  `json:"ocid"`
	Titulo        string  `json:"titulo"`
	Probabilidad  float64 `json:"probabilidad"`
	ClasePredicha uint8   `json:"clase_predicha"`
}

// manejarPrediccion calcula, guarda y difunde una predicción.
func (s *Servidor) manejarPrediccion(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, tamanoMaximoPrediccion)
	defer r.Body.Close()

	var entrada SolicitudPrediccion

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&entrada); err != nil {
		responderError(w, http.StatusBadRequest, "JSON de entrada inválido: "+err.Error())
		return
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		responderError(w, http.StatusBadRequest, "Se permite un único objeto JSON")
		return
	}

	registro := modelocontrolado.Registro{
		OCID:             entrada.OCID,
		Metodo:           entrada.Metodo,
		Categoria:        entrada.Categoria,
		FechaPublicacion: entrada.FechaPublicacion,
		BuyerID:          entrada.BuyerID,
		MetodoDetalle:    entrada.MetodoDetalle,
		Titulo:           entrada.Titulo,
		Descripcion:      entrada.Descripcion,
	}

	// Las predicciones precalculadas se reutilizan desde Redis.
	claveCache := cache.ClavePrediccion(
		entrada.Metodo,
		entrada.Categoria,
		entrada.FechaPublicacion,
		entrada.BuyerID,
		entrada.MetodoDetalle,
		entrada.Titulo,
		entrada.Descripcion,
	)

	var prediccion prediccionCacheada
	acierto := false

	if bruto, ok := s.Cache.Obtener(r.Context(), claveCache); ok {
		if json.Unmarshal(bruto, &prediccion) == nil {
			acierto = true
		}
	}

	if !acierto {
		calculada, err := s.Modelo.Predecir(registro)
		if err != nil {
			responderError(w, http.StatusBadRequest, err.Error())
			return
		}

		prediccion = prediccionCacheada{
			Probabilidad:  calculada.Probabilidad,
			ClasePredicha: calculada.ClasePredicha,
			Umbral:        calculada.Umbral,
		}

		if bruto, err := json.Marshal(prediccion); err == nil {
			s.Cache.Guardar(r.Context(), claveCache, bruto, ttlCache)
		}
	}

	s.cache.Registrar(acierto)

	if acierto {
		w.Header().Set("X-Cache", "HIT")
	} else {
		w.Header().Set("X-Cache", "MISS")
	}

	interpretacion := "Menor riesgo estimado"
	if prediccion.ClasePredicha == 1 {
		interpretacion = "Mayor riesgo estimado de desierto o cancelación"
	}

	// Preparar los datos que guardaremos en MongoDB.
	documento := persistencia.DocumentoPrediccion{
		OCID:             entrada.OCID,
		Metodo:           entrada.Metodo,
		Categoria:        entrada.Categoria,
		FechaPublicacion: entrada.FechaPublicacion,
		BuyerID:          entrada.BuyerID,
		MetodoDetalle:    entrada.MetodoDetalle,
		Titulo:           entrada.Titulo,
		Descripcion:      entrada.Descripcion,
		Probabilidad:     prediccion.Probabilidad,
		ClasePredicha:    prediccion.ClasePredicha,
		Umbral:           prediccion.Umbral,
		Interpretacion:   interpretacion,
		Modelo:           "Referencia PC3",
		FechaConsulta:    time.Now().UTC(),
	}

	ctxGuardado, cancelarGuardado := context.WithTimeout(r.Context(), 5*time.Second)
	id, err := s.Almacen.Guardar(ctxGuardado, documento)
	cancelarGuardado()

	if err != nil {
		log.Printf("Error guardando predicción: %v", err)
		responderError(w, http.StatusServiceUnavailable, "No fue posible guardar la predicción")
		return
	}

	s.hub.Difundir("prediccion", eventoPrediccion{
		ID:            id,
		OCID:          entrada.OCID,
		Titulo:        entrada.Titulo,
		Probabilidad:  prediccion.Probabilidad,
		ClasePredicha: prediccion.ClasePredicha,
	}, "")

	// Responder después del guardado exitoso.
	responderJSON(w, http.StatusOK, RespuestaPrediccion{
		ID:             id,
		OCID:           entrada.OCID,
		Probabilidad:   prediccion.Probabilidad,
		ClasePredicha:  prediccion.ClasePredicha,
		Umbral:         prediccion.Umbral,
		Interpretacion: interpretacion,
		Modelo:         "Referencia PC3",
	})
}

// manejarConsulta devuelve una predicción guardada por su identificador.
func (s *Servidor) manejarConsulta(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	// Comprobar que el identificador tiene formato válido.
	if _, err := bson.ObjectIDFromHex(id); err != nil {
		responderError(w, http.StatusBadRequest, "El identificador no es válido")
		return
	}

	if bruto, ok := s.Cache.Obtener(r.Context(), cache.ClaveID(id)); ok {
		var cacheado persistencia.DocumentoPrediccion
		if json.Unmarshal(bruto, &cacheado) == nil {
			s.cache.Registrar(true)
			w.Header().Set("X-Cache", "HIT")
			responderJSON(w, http.StatusOK, map[string]any{
				"id":         id,
				"prediccion": cacheado,
			})
			return
		}
	}

	s.cache.Registrar(false)

	ctx, cancelar := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancelar()

	documento, err := s.Almacen.BuscarPorID(ctx, id)

	if errors.Is(err, mongo.ErrNoDocuments) {
		responderError(w, http.StatusNotFound, "Predicción no encontrada")
		return
	}

	if err != nil {
		log.Printf("Error consultando MongoDB: %v", err)
		responderError(w, http.StatusServiceUnavailable, "No fue posible consultar la predicción")
		return
	}

	if bruto, err := json.Marshal(documento); err == nil {
		s.Cache.Guardar(r.Context(), cache.ClaveID(id), bruto, ttlCache)
	}

	w.Header().Set("X-Cache", "MISS")
	responderJSON(w, http.StatusOK, map[string]any{
		"id":         id,
		"prediccion": documento,
	})
}

// manejarListado devuelve las últimas predicciones (limite <= 100).
func (s *Servidor) manejarListado(w http.ResponseWriter, r *http.Request) {
	limite := 20

	if valor := r.URL.Query().Get("limite"); valor != "" {
		n, err := strconv.Atoi(valor)
		if err != nil || n < 1 || n > persistencia.LimiteMaximoListado {
			responderError(w, http.StatusBadRequest, "limite debe ser un entero entre 1 y 100")
			return
		}
		limite = n
	}

	ctx, cancelar := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancelar()

	predicciones, err := s.Almacen.Listar(ctx, limite)
	if err != nil {
		log.Printf("Error listando predicciones: %v", err)
		responderError(w, http.StatusServiceUnavailable, "No fue posible listar las predicciones")
		return
	}

	responderJSON(w, http.StatusOK, map[string]any{"predicciones": predicciones})
}

// manejarEstadisticas devuelve los agregados de MongoDB.
func (s *Servidor) manejarEstadisticas(w http.ResponseWriter, r *http.Request) {
	ctx, cancelar := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancelar()

	estadisticas, err := s.Almacen.Estadisticas(ctx, time.Now().UTC().Add(-24*time.Hour))
	if err != nil {
		log.Printf("Error calculando estadísticas: %v", err)
		responderError(w, http.StatusServiceUnavailable, "No fue posible calcular las estadísticas")
		return
	}

	responderJSON(w, http.StatusOK, estadisticas)
}
