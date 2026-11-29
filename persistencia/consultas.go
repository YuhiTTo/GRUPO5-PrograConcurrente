package persistencia

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

// LimiteMaximoListado es la cantidad máxima de predicciones por consulta.
const LimiteMaximoListado = 100

// maximoGrupos limita los grupos por categoría y método.
const maximoGrupos = 10

// ResumenPrediccion es la vista resumida usada en listados.
type ResumenPrediccion struct {
	ID            string    `json:"id"`
	OCID          string    `json:"ocid"`
	Titulo        string    `json:"titulo"`
	Metodo        string    `json:"metodo"`
	Categoria     string    `json:"categoria"`
	Probabilidad  float64   `json:"probabilidad"`
	ClasePredicha uint8     `json:"clase_predicha"`
	Umbral        float64   `json:"umbral"`
	FechaConsulta time.Time `json:"fecha_consulta"`
}

// Grupo cuenta predicciones por una clave (categoría o método).
type Grupo struct {
	Clave      string `bson:"_id" json:"clave"`
	Total      int64  `bson:"total" json:"total"`
	AltoRiesgo int64  `bson:"alto_riesgo" json:"alto_riesgo"`
}

// Estadisticas agrega todas las predicciones almacenadas.
type Estadisticas struct {
	Total                int64   `json:"total"`
	AltoRiesgo           int64   `json:"alto_riesgo"`
	BajoRiesgo           int64   `json:"bajo_riesgo"`
	ProbabilidadPromedio float64 `json:"probabilidad_promedio"`
	PorCategoria         []Grupo `json:"por_categoria"`
	PorMetodo            []Grupo `json:"por_metodo"`
	Ultimas24h           int64   `json:"ultimas_24h"`
}

// Ping comprueba que MongoDB responde.
func (a *Almacen) Ping(ctx context.Context) error {
	if a == nil || a.cliente == nil {
		return fmt.Errorf("MongoDB no inicializado")
	}
	return a.cliente.Ping(ctx, readpref.Primary())
}

// Listar devuelve las predicciones más recientes primero.
func (a *Almacen) Listar(ctx context.Context, limite int) ([]ResumenPrediccion, error) {
	if limite < 1 || limite > LimiteMaximoListado {
		return nil, fmt.Errorf("límite fuera de rango")
	}

	opciones := options.Find().
		SetSort(bson.D{{Key: "fecha_consulta", Value: -1}, {Key: "_id", Value: -1}}).
		SetLimit(int64(limite)).
		SetProjection(bson.M{
			"ocid": 1, "titulo": 1, "metodo": 1, "categoria": 1,
			"probabilidad": 1, "clase_predicha": 1, "umbral": 1,
			"fecha_consulta": 1,
		})

	cursor, err := a.coleccion.Find(ctx, bson.M{}, opciones)
	if err != nil {
		return nil, fmt.Errorf("error listando predicciones: %w", err)
	}
	defer cursor.Close(ctx)

	resultado := make([]ResumenPrediccion, 0, limite)

	for cursor.Next(ctx) {
		var fila struct {
			ID            bson.ObjectID `bson:"_id"`
			OCID          string        `bson:"ocid"`
			Titulo        string        `bson:"titulo"`
			Metodo        string        `bson:"metodo"`
			Categoria     string        `bson:"categoria"`
			Probabilidad  float64       `bson:"probabilidad"`
			ClasePredicha uint8         `bson:"clase_predicha"`
			Umbral        float64       `bson:"umbral"`
			FechaConsulta time.Time     `bson:"fecha_consulta"`
		}

		if err := cursor.Decode(&fila); err != nil {
			return nil, fmt.Errorf("error leyendo predicción: %w", err)
		}

		resultado = append(resultado, ResumenPrediccion{
			ID:            fila.ID.Hex(),
			OCID:          fila.OCID,
			Titulo:        fila.Titulo,
			Metodo:        fila.Metodo,
			Categoria:     fila.Categoria,
			Probabilidad:  fila.Probabilidad,
			ClasePredicha: fila.ClasePredicha,
			Umbral:        fila.Umbral,
			FechaConsulta: fila.FechaConsulta,
		})
	}

	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("error recorriendo predicciones: %w", err)
	}

	return resultado, nil
}

// grupoPor construye una etapa que cuenta total y alto riesgo por campo.
func grupoPor(campo string) bson.A {
	return bson.A{
		bson.M{"$group": bson.M{
			"_id":         "$" + campo,
			"total":       bson.M{"$sum": 1},
			"alto_riesgo": bson.M{"$sum": bson.M{"$cond": bson.A{bson.M{"$eq": bson.A{"$clase_predicha", 1}}, 1, 0}}},
		}},
		bson.M{"$sort": bson.D{{Key: "total", Value: -1}, {Key: "_id", Value: 1}}},
		bson.M{"$limit": maximoGrupos},
	}
}

// Estadisticas agrega las predicciones en una sola consulta $facet.
// desde marca el inicio de la ventana de "últimas 24 horas".
func (a *Almacen) Estadisticas(ctx context.Context, desde time.Time) (*Estadisticas, error) {
	pipeline := bson.A{
		bson.M{"$facet": bson.M{
			"resumen": bson.A{
				bson.M{"$group": bson.M{
					"_id":         nil,
					"total":       bson.M{"$sum": 1},
					"alto_riesgo": bson.M{"$sum": bson.M{"$cond": bson.A{bson.M{"$eq": bson.A{"$clase_predicha", 1}}, 1, 0}}},
					"promedio":    bson.M{"$avg": "$probabilidad"},
				}},
			},
			"por_categoria": grupoPor("categoria"),
			"por_metodo":    grupoPor("metodo"),
			"recientes": bson.A{
				bson.M{"$match": bson.M{"fecha_consulta": bson.M{"$gte": desde}}},
				bson.M{"$count": "total"},
			},
		}},
	}

	cursor, err := a.coleccion.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("error agregando predicciones: %w", err)
	}
	defer cursor.Close(ctx)

	var filas []struct {
		Resumen []struct {
			Total      int64   `bson:"total"`
			AltoRiesgo int64   `bson:"alto_riesgo"`
			Promedio   float64 `bson:"promedio"`
		} `bson:"resumen"`
		PorCategoria []Grupo `bson:"por_categoria"`
		PorMetodo    []Grupo `bson:"por_metodo"`
		Recientes    []struct {
			Total int64 `bson:"total"`
		} `bson:"recientes"`
	}

	if err := cursor.All(ctx, &filas); err != nil {
		return nil, fmt.Errorf("error leyendo estadísticas: %w", err)
	}

	resultado := &Estadisticas{
		PorCategoria: []Grupo{},
		PorMetodo:    []Grupo{},
	}

	if len(filas) == 0 {
		return resultado, nil
	}

	fila := filas[0]
	if len(fila.Resumen) > 0 {
		resultado.Total = fila.Resumen[0].Total
		resultado.AltoRiesgo = fila.Resumen[0].AltoRiesgo
		resultado.BajoRiesgo = resultado.Total - resultado.AltoRiesgo
		resultado.ProbabilidadPromedio = fila.Resumen[0].Promedio
	}
	if fila.PorCategoria != nil {
		resultado.PorCategoria = fila.PorCategoria
	}
	if fila.PorMetodo != nil {
		resultado.PorMetodo = fila.PorMetodo
	}
	if len(fila.Recientes) > 0 {
		resultado.Ultimas24h = fila.Recientes[0].Total
	}

	return resultado, nil
}
