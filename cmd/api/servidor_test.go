package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"grupo5-prograconcurrente/distribucion"
	"grupo5-prograconcurrente/modelocontrolado"
	"grupo5-prograconcurrente/persistencia"
	"grupo5-prograconcurrente/seguridad"
	"grupo5-prograconcurrente/tiemporeal"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// --- Dobles de prueba ---

type almacenFalso struct {
	mu         sync.Mutex
	documentos map[string]persistencia.DocumentoPrediccion
	fallar     bool
}

func (a *almacenFalso) Guardar(_ context.Context, d persistencia.DocumentoPrediccion) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.fallar {
		return "", errors.New("caído")
	}
	id := bson.NewObjectID().Hex()
	a.documentos[id] = d
	return id, nil
}

func (a *almacenFalso) BuscarPorID(_ context.Context, id string) (*persistencia.DocumentoPrediccion, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, ok := a.documentos[id]
	if !ok {
		return nil, fmt.Errorf("envuelto: %w", mongo.ErrNoDocuments)
	}
	return &d, nil
}

func (a *almacenFalso) Listar(_ context.Context, limite int) ([]persistencia.ResumenPrediccion, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	resultado := []persistencia.ResumenPrediccion{}
	for id, d := range a.documentos {
		if len(resultado) == limite {
			break
		}
		resultado = append(resultado, persistencia.ResumenPrediccion{ID: id, OCID: d.OCID, Probabilidad: d.Probabilidad})
	}
	return resultado, nil
}

func (a *almacenFalso) Estadisticas(_ context.Context, desde time.Time) (*persistencia.Estadisticas, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return &persistencia.Estadisticas{
		Total:        int64(len(a.documentos)),
		PorCategoria: []persistencia.Grupo{},
		PorMetodo:    []persistencia.Grupo{},
	}, nil
}

func (a *almacenFalso) Ping(context.Context) error { return nil }

type cacheFalsa struct {
	mu    sync.Mutex
	datos map[string][]byte
}

func (c *cacheFalsa) Obtener(_ context.Context, k string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.datos[k]
	return v, ok
}

func (c *cacheFalsa) Guardar(_ context.Context, k string, v []byte, _ time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.datos[k] = v
}

func (c *cacheFalsa) Ping(context.Context) bool { return true }

type predictorFalso struct{}

func (predictorFalso) Predecir(r modelocontrolado.Registro) (modelocontrolado.Prediccion, error) {
	if r.Metodo == "" {
		return modelocontrolado.Prediccion{}, errors.New("metodo obligatorio")
	}
	return modelocontrolado.Prediccion{Probabilidad: 0.4, ClasePredicha: 1, Umbral: 0.22}, nil
}

type coordinadorFalso struct {
	mu       sync.Mutex
	estado   *distribucion.EstadoServicio
	caido    bool
	codigo   int
	datos    map[string]string
	ultimo   distribucion.SolicitudTrabajo
	llamadas int
}

func (c *coordinadorFalso) Estado(context.Context) (*distribucion.EstadoServicio, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.caido {
		return nil, errors.New("conexión rechazada")
	}
	copia := *c.estado
	return &copia, nil
}

func (c *coordinadorFalso) Lanzar(_ context.Context, s distribucion.SolicitudTrabajo) (int, map[string]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.llamadas++
	c.ultimo = s
	if c.caido {
		return 0, nil, errors.New("conexión rechazada")
	}
	return c.codigo, c.datos, nil
}

func (c *coordinadorFalso) fijarTrabajo(t *distribucion.EstadoTrabajo) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.estado.Trabajo = t
}

// --- Entorno ---

type entornoAPI struct {
	servidor    *Servidor
	http        *httptest.Server
	almacen     *almacenFalso
	coordinador *coordinadorFalso
	tokenAdmin  string
	tokenAnal   string
}

func nuevoEntornoAPI(t *testing.T) *entornoAPI {
	t.Helper()

	firmador, err := seguridad.NuevoFirmador(strings.Repeat("s", 32), time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	entorno := map[string]string{
		"ADMIN_USUARIO": "admin", "ADMIN_CLAVE": "clave-admin",
		"ANALISTA_USUARIO": "ana", "ANALISTA_CLAVE": "clave-ana",
	}
	credenciales, err := seguridad.CargarCredenciales(func(k string) string { return entorno[k] })
	if err != nil {
		t.Fatal(err)
	}

	info, err := CargarInfoModelo("../../modelos/modelo_controlado_pc3.json")
	if err != nil {
		t.Fatal(err)
	}

	almacen := &almacenFalso{documentos: map[string]persistencia.DocumentoPrediccion{}}
	coordinador := &coordinadorFalso{
		estado: &distribucion.EstadoServicio{Estado: distribucion.EstadoListo},
		codigo: http.StatusAccepted,
		datos:  map[string]string{"trabajo_id": "trabajo-1"},
	}

	ctx, cancelar := context.WithCancel(context.Background())

	s := NuevoServidor(ctx, Dependencias{
		Almacen:      almacen,
		Cache:        &cacheFalsa{datos: map[string][]byte{}},
		Modelo:       predictorFalso{},
		InfoModelo:   info,
		Coordinador:  coordinador,
		Firmador:     firmador,
		Credenciales: credenciales,
		CORS:         seguridad.NuevaPoliticaCORS("http://localhost:5173"),
	})
	s.intervaloSondeo = 20 * time.Millisecond
	s.intervaloMetricas = 40 * time.Millisecond
	s.Iniciar()

	servidorHTTP := httptest.NewServer(s.Rutas())
	t.Cleanup(func() {
		cancelar()
		servidorHTTP.Close()
	})

	tokenAdmin, _, _ := firmador.Firmar("admin", seguridad.RolAdmin)
	tokenAnal, _, _ := firmador.Firmar("ana", seguridad.RolAnalista)

	return &entornoAPI{
		servidor:    s,
		http:        servidorHTTP,
		almacen:     almacen,
		coordinador: coordinador,
		tokenAdmin:  tokenAdmin,
		tokenAnal:   tokenAnal,
	}
}

func (e *entornoAPI) pedir(t *testing.T, metodo, ruta, token, cuerpo string) (*http.Response, map[string]any) {
	t.Helper()

	solicitud, err := http.NewRequest(metodo, e.http.URL+ruta, strings.NewReader(cuerpo))
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		solicitud.Header.Set("Authorization", "Bearer "+token)
	}
	solicitud.Header.Set("Content-Type", "application/json")

	respuesta, err := http.DefaultClient.Do(solicitud)
	if err != nil {
		t.Fatal(err)
	}
	defer respuesta.Body.Close()

	contenido, _ := io.ReadAll(respuesta.Body)
	datos := map[string]any{}
	_ = json.Unmarshal(contenido, &datos)
	return respuesta, datos
}

const cuerpoPrediccion = `{"ocid":"ocds-1","metodo":"Licitación Pública","categoria":"goods","fecha_publicacion":"2024-03-01","buyer_id":"PE-1","metodo_detalle":"LP","titulo":"Compra de equipos","descripcion":"Equipos"}`

// --- Pruebas ---

func TestLoginEmiteTokenYYo(t *testing.T) {
	e := nuevoEntornoAPI(t)

	respuesta, datos := e.pedir(t, "POST", "/api/v1/auth/login", "", `{"usuario":"admin","clave":"clave-admin"}`)
	if respuesta.StatusCode != http.StatusOK {
		t.Fatalf("login: %d %v", respuesta.StatusCode, datos)
	}
	if datos["rol"] != "admin" || datos["usuario"] != "admin" || datos["token"] == "" {
		t.Fatalf("respuesta de login incorrecta: %v", datos)
	}
	if _, err := time.Parse(time.RFC3339, datos["expira"].(string)); err != nil {
		t.Fatalf("expira no es RFC3339: %v", datos["expira"])
	}

	respuesta, yo := e.pedir(t, "GET", "/api/v1/auth/yo", datos["token"].(string), "")
	if respuesta.StatusCode != http.StatusOK || yo["usuario"] != "admin" || yo["rol"] != "admin" || yo["expira"] != datos["expira"] {
		t.Fatalf("yo: %d %v", respuesta.StatusCode, yo)
	}

	if respuesta, _ := e.pedir(t, "GET", "/api/v1/auth/yo", "", ""); respuesta.StatusCode != http.StatusUnauthorized {
		t.Fatalf("yo sin token: %d", respuesta.StatusCode)
	}
}

func TestLoginRechazaYLimitaIntentos(t *testing.T) {
	e := nuevoEntornoAPI(t)

	if respuesta, datos := e.pedir(t, "POST", "/api/v1/auth/login", "", `{"usuario":"admin","clave":"mala"}`); respuesta.StatusCode != http.StatusUnauthorized || datos["error"] == nil {
		t.Fatalf("clave incorrecta: %d %v", respuesta.StatusCode, datos)
	}
	if respuesta, _ := e.pedir(t, "POST", "/api/v1/auth/login", "", `{"usuario":"admin"}`); respuesta.StatusCode != http.StatusBadRequest {
		t.Fatalf("sin clave: %d", respuesta.StatusCode)
	}

	// Ya hubo 2 intentos; 3 más llegan al límite de 5 y el sexto es 429.
	for i := 0; i < 3; i++ {
		e.pedir(t, "POST", "/api/v1/auth/login", "", `{"usuario":"admin","clave":"mala"}`)
	}
	respuesta, datos := e.pedir(t, "POST", "/api/v1/auth/login", "", `{"usuario":"admin","clave":"clave-admin"}`)
	if respuesta.StatusCode != http.StatusTooManyRequests || respuesta.Header.Get("Retry-After") == "" || datos["error"] == nil {
		t.Fatalf("se esperaba 429: %d %v", respuesta.StatusCode, datos)
	}
}

func TestRutasProtegidasYRoles(t *testing.T) {
	e := nuevoEntornoAPI(t)

	conToken := []string{
		"GET /api/v1/predicciones",
		"GET /api/v1/estadisticas",
		"GET /api/v1/modelo",
		"GET /api/v1/entrenamiento/benchmark",
		"GET /api/v1/predicciones/" + bson.NewObjectID().Hex(),
	}
	for _, ruta := range conToken {
		partes := strings.SplitN(ruta, " ", 2)
		if respuesta, _ := e.pedir(t, partes[0], partes[1], "", ""); respuesta.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s sin token: %d", ruta, respuesta.StatusCode)
		}
	}
	if respuesta, _ := e.pedir(t, "POST", "/api/v1/predicciones", "", cuerpoPrediccion); respuesta.StatusCode != http.StatusUnauthorized {
		t.Errorf("predicción sin token: %d", respuesta.StatusCode)
	}

	soloAdmin := []string{"GET /api/v1/cluster", "POST /api/v1/entrenamiento"}
	for _, ruta := range soloAdmin {
		partes := strings.SplitN(ruta, " ", 2)
		if respuesta, _ := e.pedir(t, partes[0], partes[1], e.tokenAnal, `{"epocas":1,"lote":8192}`); respuesta.StatusCode != http.StatusForbidden {
			t.Errorf("%s con analista: %d", ruta, respuesta.StatusCode)
		}
		if respuesta, _ := e.pedir(t, partes[0], partes[1], "", ""); respuesta.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s sin token: %d", ruta, respuesta.StatusCode)
		}
	}
}

func TestPrediccionCacheConsultaYListado(t *testing.T) {
	e := nuevoEntornoAPI(t)

	respuesta, datos := e.pedir(t, "POST", "/api/v1/predicciones", e.tokenAnal, cuerpoPrediccion)
	if respuesta.StatusCode != http.StatusOK || respuesta.Header.Get("X-Cache") != "MISS" {
		t.Fatalf("primera predicción: %d %s %v", respuesta.StatusCode, respuesta.Header.Get("X-Cache"), datos)
	}
	for _, campo := range []string{"id", "ocid", "probabilidad", "clase_predicha", "umbral", "interpretacion", "modelo"} {
		if _, ok := datos[campo]; !ok {
			t.Fatalf("falta el campo %s en la respuesta: %v", campo, datos)
		}
	}
	if datos["interpretacion"] != "Mayor riesgo estimado de desierto o cancelación" || datos["modelo"] != "Referencia PC3" {
		t.Fatalf("respuesta incorrecta: %v", datos)
	}

	respuesta, _ = e.pedir(t, "POST", "/api/v1/predicciones", e.tokenAnal, cuerpoPrediccion)
	if respuesta.Header.Get("X-Cache") != "HIT" {
		t.Fatalf("la segunda predicción debía venir de la caché: %s", respuesta.Header.Get("X-Cache"))
	}

	id := datos["id"].(string)
	respuesta, consulta := e.pedir(t, "GET", "/api/v1/predicciones/"+id, e.tokenAnal, "")
	if respuesta.StatusCode != http.StatusOK || consulta["id"] != id || consulta["prediccion"] == nil {
		t.Fatalf("consulta: %d %v", respuesta.StatusCode, consulta)
	}

	if respuesta, _ := e.pedir(t, "GET", "/api/v1/predicciones/no-valido", e.tokenAnal, ""); respuesta.StatusCode != http.StatusBadRequest {
		t.Fatalf("id inválido: %d", respuesta.StatusCode)
	}
	if respuesta, _ := e.pedir(t, "GET", "/api/v1/predicciones/"+bson.NewObjectID().Hex(), e.tokenAnal, ""); respuesta.StatusCode != http.StatusNotFound {
		t.Fatalf("id inexistente: %d", respuesta.StatusCode)
	}

	respuesta, listado := e.pedir(t, "GET", "/api/v1/predicciones?limite=1", e.tokenAnal, "")
	if respuesta.StatusCode != http.StatusOK || len(listado["predicciones"].([]any)) != 1 {
		t.Fatalf("listado: %d %v", respuesta.StatusCode, listado)
	}
	for _, limite := range []string{"0", "101", "abc"} {
		if respuesta, _ := e.pedir(t, "GET", "/api/v1/predicciones?limite="+limite, e.tokenAnal, ""); respuesta.StatusCode != http.StatusBadRequest {
			t.Errorf("limite=%s: %d", limite, respuesta.StatusCode)
		}
	}

	if respuesta, _ := e.pedir(t, "POST", "/api/v1/predicciones", e.tokenAnal, `{"ocid":"x","desconocido":1}`); respuesta.StatusCode != http.StatusBadRequest {
		t.Fatalf("campo desconocido: %d", respuesta.StatusCode)
	}

	e.almacen.fallar = true
	if respuesta, _ := e.pedir(t, "POST", "/api/v1/predicciones", e.tokenAnal, cuerpoPrediccion); respuesta.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("MongoDB caído: %d", respuesta.StatusCode)
	}
}

func TestModeloYBenchmark(t *testing.T) {
	e := nuevoEntornoAPI(t)

	respuesta, modelo := e.pedir(t, "GET", "/api/v1/modelo", e.tokenAnal, "")
	if respuesta.StatusCode != http.StatusOK {
		t.Fatalf("modelo: %d", respuesta.StatusCode)
	}
	if modelo["umbral"] != 0.22 || modelo["registros_entrenamiento"] != 393181.0 || modelo["auc_validacion"].(float64) < 0.66 {
		t.Fatalf("métricas del modelo incorrectas: %v", modelo)
	}
	validacion := modelo["validacion"].(map[string]any)
	if validacion["vp"] != 10856.0 || validacion["f1"].(float64) < 0.39 {
		t.Fatalf("matriz de validación incorrecta: %v", validacion)
	}
	if prueba := modelo["prueba"].(map[string]any); prueba["vp"] != 12182.0 {
		t.Fatalf("matriz de prueba incorrecta: %v", prueba)
	}
	if len(modelo["historial"].([]any)) != 14 {
		t.Fatalf("historial incorrecto")
	}

	_, benchmark := e.pedir(t, "GET", "/api/v1/entrenamiento/benchmark", e.tokenAnal, "")
	paralelo := benchmark["paralelo"].([]any)
	cluster := benchmark["cluster"].([]any)
	if len(paralelo) != 4 || len(cluster) != 3 {
		t.Fatalf("benchmark incompleto: %v", benchmark)
	}
	primero := cluster[0].(map[string]any)
	if primero["workers"] != 1.0 || primero["repeticiones"] != 5.0 || primero["tiempo_ms_promedio"] != 160.734 {
		t.Fatalf("promedio del clúster incorrecto: %v", primero)
	}
}

func TestEntrenamientoYCluster(t *testing.T) {
	e := nuevoEntornoAPI(t)

	respuesta, datos := e.pedir(t, "POST", "/api/v1/entrenamiento", e.tokenAdmin, `{"epocas":2,"lote":4096}`)
	if respuesta.StatusCode != http.StatusAccepted || datos["trabajo_id"] != "trabajo-1" {
		t.Fatalf("lanzamiento: %d %v", respuesta.StatusCode, datos)
	}
	if e.coordinador.ultimo != (distribucion.SolicitudTrabajo{Epocas: 2, Lote: 4096}) {
		t.Fatalf("parámetros reenviados incorrectos: %+v", e.coordinador.ultimo)
	}

	for _, cuerpo := range []string{`{"epocas":0,"lote":4096}`, `{"epocas":1,"lote":100}`, `x`} {
		if respuesta, _ := e.pedir(t, "POST", "/api/v1/entrenamiento", e.tokenAdmin, cuerpo); respuesta.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: %d", cuerpo, respuesta.StatusCode)
		}
	}

	e.coordinador.mu.Lock()
	e.coordinador.codigo = http.StatusConflict
	e.coordinador.datos = map[string]string{"error": "Ya hay un entrenamiento en curso"}
	e.coordinador.mu.Unlock()
	if respuesta, datos := e.pedir(t, "POST", "/api/v1/entrenamiento", e.tokenAdmin, `{"epocas":1,"lote":4096}`); respuesta.StatusCode != http.StatusConflict || datos["error"] != "Ya hay un entrenamiento en curso" {
		t.Fatalf("se esperaba 409: %d %v", respuesta.StatusCode, datos)
	}

	esperarAPI(t, func() bool {
		_, cluster := e.pedir(t, "GET", "/api/v1/cluster", e.tokenAdmin, "")
		coordinador := cluster["coordinador"].(map[string]any)
		return coordinador["disponible"] == true && coordinador["estado"] == "listo"
	})

	_, cluster := e.pedir(t, "GET", "/api/v1/cluster", e.tokenAdmin, "")
	api := cluster["api"].(map[string]any)
	for _, campo := range []string{"cpu_porcentaje", "memoria_mb", "goroutines", "solicitudes", "latencia_ms", "cache", "inicio"} {
		if _, ok := api[campo]; !ok {
			t.Fatalf("falta api.%s: %v", campo, api)
		}
	}
	if _, ok := cluster["logs"].([]any); !ok {
		t.Fatalf("logs debe ser una lista: %v", cluster["logs"])
	}

	// Coordinador caído: disponible=false y 503 al lanzar, sin caer la API.
	e.coordinador.mu.Lock()
	e.coordinador.caido = true
	e.coordinador.mu.Unlock()

	if respuesta, _ := e.pedir(t, "POST", "/api/v1/entrenamiento", e.tokenAdmin, `{"epocas":1,"lote":4096}`); respuesta.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("coordinador caído: %d", respuesta.StatusCode)
	}

	esperarAPI(t, func() bool {
		_, cluster := e.pedir(t, "GET", "/api/v1/cluster", e.tokenAdmin, "")
		coordinador := cluster["coordinador"].(map[string]any)
		return coordinador["disponible"] == false && coordinador["trabajo"] == nil
	})

	_, salud := e.pedir(t, "GET", "/health", "", "")
	if salud["estado"] != "ok" || salud["coordinador"] != false || salud["mongo"] != true || salud["redis"] != true || salud["servicio"] != "api-pc4" {
		t.Fatalf("health incorrecto: %v", salud)
	}
}

func TestCabecerasYCORSEnRutas(t *testing.T) {
	e := nuevoEntornoAPI(t)

	solicitud, _ := http.NewRequest(http.MethodOptions, e.http.URL+"/api/v1/predicciones", nil)
	solicitud.Header.Set("Origin", "http://localhost:5173")
	solicitud.Header.Set("Access-Control-Request-Method", "POST")
	solicitud.Header.Set("Access-Control-Request-Headers", "authorization, content-type")

	respuesta, err := http.DefaultClient.Do(solicitud)
	if err != nil {
		t.Fatal(err)
	}
	respuesta.Body.Close()

	if respuesta.StatusCode != http.StatusNoContent || respuesta.Header.Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Fatalf("preflight: %d %v", respuesta.StatusCode, respuesta.Header)
	}

	respuesta, _ = e.pedir(t, "GET", "/health", "", "")
	if respuesta.Header.Get("X-Frame-Options") != "DENY" || respuesta.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("faltan cabeceras de seguridad: %v", respuesta.Header)
	}

	respuesta, _ = e.pedir(t, "GET", "/docs", "", "")
	if respuesta.StatusCode != http.StatusOK || !strings.Contains(respuesta.Header.Get("Content-Security-Policy"), "unpkg.com") {
		t.Fatalf("docs: %d %s", respuesta.StatusCode, respuesta.Header.Get("Content-Security-Policy"))
	}

	respuesta, _ = e.pedir(t, "GET", "/openapi.json", "", "")
	if respuesta.StatusCode != http.StatusOK {
		t.Fatalf("openapi: %d", respuesta.StatusCode)
	}
}

func TestOpenAPIDocumentaTodasLasRutas(t *testing.T) {
	var especificacion struct {
		Paths map[string]map[string]any `json:"paths"`
	}
	if err := json.Unmarshal(especificacionOpenAPI, &especificacion); err != nil {
		t.Fatal(err)
	}

	esperadas := map[string][]string{
		"/health":                         {"get"},
		"/api/v1/auth/login":              {"post"},
		"/api/v1/auth/yo":                 {"get"},
		"/api/v1/predicciones":            {"get", "post"},
		"/api/v1/predicciones/{id}":       {"get"},
		"/api/v1/estadisticas":            {"get"},
		"/api/v1/modelo":                  {"get"},
		"/api/v1/entrenamiento/benchmark": {"get"},
		"/api/v1/entrenamiento":           {"post"},
		"/api/v1/cluster":                 {"get"},
		"/api/v1/ws":                      {"get"},
	}

	for ruta, metodos := range esperadas {
		for _, metodo := range metodos {
			if _, ok := especificacion.Paths[ruta][metodo]; !ok {
				t.Errorf("OpenAPI no documenta %s %s", metodo, ruta)
			}
		}
	}
}

func TestConfiguracionExigeSecretoLargo(t *testing.T) {
	if _, err := CargarConfiguracion(func(string) string { return "" }); err == nil {
		t.Fatal("sin JWT_SECRET la API no debe iniciar")
	}

	entorno := map[string]string{"JWT_SECRET": strings.Repeat("x", 32), "JWT_DURACION_MINUTOS": "30", "PROXY_CONFIABLE": "frontend"}
	config, err := CargarConfiguracion(func(k string) string { return entorno[k] })
	if err != nil {
		t.Fatal(err)
	}
	if config.DuracionToken != 30*time.Minute || config.ProxyConfiable != "frontend" || config.Direccion != ":8080" {
		t.Fatalf("configuración incorrecta: %+v", config)
	}
}

func esperarAPI(t *testing.T, condicion func() bool) {
	t.Helper()
	limite := time.Now().Add(3 * time.Second)
	for time.Now().Before(limite) {
		if condicion() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("la condición no se cumplió a tiempo")
}

// --- WebSocket extremo a extremo ---

func abrirWS(t *testing.T, base, consulta, origen string) (net.Conn, *bufio.Reader, int) {
	t.Helper()

	direccion := strings.TrimPrefix(base, "http://")
	conn, err := net.Dial("tcp", direccion)
	if err != nil {
		t.Fatal(err)
	}

	clave := make([]byte, 16)
	rand.Read(clave)

	solicitud := "GET /api/v1/ws" + consulta + " HTTP/1.1\r\nHost: " + direccion +
		"\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Version: 13\r\n" +
		"Sec-WebSocket-Key: " + base64.StdEncoding.EncodeToString(clave) + "\r\n"
	if origen != "" {
		solicitud += "Origin: " + origen + "\r\n"
	}
	conn.Write([]byte(solicitud + "\r\n"))

	lector := bufio.NewReader(conn)
	respuesta, err := http.ReadResponse(lector, nil)
	if err != nil {
		t.Fatal(err)
	}
	return conn, lector, respuesta.StatusCode
}

func leerMensajeWS(t *testing.T, conn net.Conn, lector *bufio.Reader) tiemporeal.Mensaje {
	t.Helper()
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))

	for {
		cabecera := make([]byte, 2)
		if _, err := io.ReadFull(lector, cabecera); err != nil {
			t.Fatal(err)
		}
		n := int(cabecera[1] & 0x7F)
		switch n {
		case 126:
			ext := make([]byte, 2)
			io.ReadFull(lector, ext)
			n = int(binary.BigEndian.Uint16(ext))
		case 127:
			ext := make([]byte, 8)
			io.ReadFull(lector, ext)
			n = int(binary.BigEndian.Uint64(ext))
		}
		payload := make([]byte, n)
		if _, err := io.ReadFull(lector, payload); err != nil {
			t.Fatal(err)
		}
		if cabecera[0]&0x0F != tiemporeal.OpTexto {
			continue
		}
		var m tiemporeal.Mensaje
		if err := json.Unmarshal(payload, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
}

func TestWebSocketAutenticacionYEventos(t *testing.T) {
	e := nuevoEntornoAPI(t)

	if conn, _, codigo := abrirWS(t, e.http.URL, "", ""); codigo != http.StatusUnauthorized {
		t.Fatalf("sin token: %d", codigo)
	} else {
		conn.Close()
	}
	if conn, _, codigo := abrirWS(t, e.http.URL, "?token="+e.tokenAnal, "http://malo.com"); codigo != http.StatusForbidden {
		t.Fatalf("origen no permitido: %d", codigo)
	} else {
		conn.Close()
	}

	analista, lectorAnalista, codigo := abrirWS(t, e.http.URL, "?token="+e.tokenAnal, "http://localhost:5173")
	if codigo != http.StatusSwitchingProtocols {
		t.Fatalf("analista: %d", codigo)
	}
	defer analista.Close()

	admin, lectorAdmin, codigo := abrirWS(t, e.http.URL, "?token="+e.tokenAdmin, "")
	if codigo != http.StatusSwitchingProtocols {
		t.Fatalf("admin: %d", codigo)
	}
	defer admin.Close()

	esperarAPI(t, func() bool { return e.servidor.Hub().Conectados() == 2 })

	// El administrador recibe métricas periódicas.
	encontrado := false
	for i := 0; i < 20 && !encontrado; i++ {
		encontrado = leerMensajeWS(t, admin, lectorAdmin).Tipo == "metricas"
	}
	if !encontrado {
		t.Fatal("el administrador no recibió metricas")
	}

	// Un cambio de trabajo en el coordinador llega a todos como "entrenamiento".
	e.coordinador.fijarTrabajo(&distribucion.EstadoTrabajo{ID: "trabajo-9", Estado: distribucion.TrabajoEnCurso, Epoca: 1, LoteActual: 3})

	// Una predicción nueva llega a todos.
	e.pedir(t, "POST", "/api/v1/predicciones", e.tokenAnal, cuerpoPrediccion)

	vistos := map[string]bool{}
	for i := 0; i < 10 && !(vistos["prediccion"] && vistos["entrenamiento"]); i++ {
		m := leerMensajeWS(t, analista, lectorAnalista)
		if m.Tipo == "metricas" || m.Tipo == "log" {
			t.Fatalf("el analista no debe recibir %s", m.Tipo)
		}
		vistos[m.Tipo] = true
	}
	if !vistos["prediccion"] || !vistos["entrenamiento"] {
		t.Fatalf("el analista no recibió todos los eventos: %v", vistos)
	}
}

func TestBenchmarkPromediosCoincidenConCSV(t *testing.T) {
	esperados := map[int]float64{1: 160.734, 2: 191.875, 4: 295.836}
	for _, p := range benchmarkCluster() {
		if p.TiempoMsPromedio != esperados[p.Workers] {
			t.Errorf("workers=%d: %v, esperado %v", p.Workers, p.TiempoMsPromedio, esperados[p.Workers])
		}
	}
}
