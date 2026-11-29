package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"grupo5-prograconcurrente/cache"
	"grupo5-prograconcurrente/modelocontrolado"
	"grupo5-prograconcurrente/monitoreo"
	"grupo5-prograconcurrente/persistencia"
	"grupo5-prograconcurrente/seguridad"
)

//go:embed openapi.json
var especificacionOpenAPI []byte

const paginaSwagger = `<!DOCTYPE html>
<html lang="es">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Swagger UI - API TB2</title>
    <link rel="stylesheet"
          href="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui.css">
    <style>
        body {
            margin: 0;
            background: #fafafa;
        }
    </style>
</head>
<body>
    <div id="swagger-ui"></div>

    <script src="https://unpkg.com/swagger-ui-dist@5.11.0/swagger-ui-bundle.js"></script>

    <script>
        window.onload = function () {
            SwaggerUIBundle({
                url: "/openapi.json",
                dom_id: "#swagger-ui",
                deepLinking: true
            });
        };
    </script>
</body>
</html>`

// Configuracion son los parámetros leídos del entorno.
type Configuracion struct {
	Direccion      string
	RutaModelo     string
	SecretoJWT     string
	DuracionToken  time.Duration
	OrigenesCORS   string
	ProxyConfiable string
	CoordinadorURL string
}

// CargarConfiguracion lee las variables de entorno de la API.
func CargarConfiguracion(obtener func(string) string) (Configuracion, error) {
	config := Configuracion{
		Direccion:      valorPorDefecto(obtener("API_ADDR"), ":8080"),
		RutaModelo:     valorPorDefecto(obtener("MODELO_RUTA"), "modelos/modelo_controlado_pc3.json"),
		SecretoJWT:     obtener("JWT_SECRET"),
		DuracionToken:  8 * time.Hour,
		OrigenesCORS:   obtener("CORS_ORIGENES"),
		CoordinadorURL: strings.TrimSpace(obtener("COORDINADOR_URL")),
	}

	if len(config.SecretoJWT) < seguridad.LongitudMinimaSecreto {
		return config, fmt.Errorf(
			"JWT_SECRET debe tener al menos %d bytes (genere uno con: openssl rand -hex 32)",
			seguridad.LongitudMinimaSecreto,
		)
	}

	if valor := strings.TrimSpace(obtener("JWT_DURACION_MINUTOS")); valor != "" {
		minutos, err := strconv.Atoi(valor)
		if err != nil || minutos < 1 || minutos > 7*24*60 {
			return config, fmt.Errorf("JWT_DURACION_MINUTOS debe estar entre 1 y 10080")
		}
		config.DuracionToken = time.Duration(minutos) * time.Minute
	}

	// Nombre de host del proxy inverso propio (nginx); solo sus conexiones
	// pueden fijar X-Real-IP. Vacío: no se confía en cabeceras de proxy.
	config.ProxyConfiable = strings.TrimSpace(obtener("PROXY_CONFIABLE"))

	return config, nil
}

func valorPorDefecto(valor, defecto string) string {
	if strings.TrimSpace(valor) == "" {
		return defecto
	}
	return strings.TrimSpace(valor)
}

func main() {
	if err := ejecutar(); err != nil {
		log.Fatal(err)
	}
}

func ejecutar() error {
	// Los logs se copian a un búfer circular para el panel de administración.
	registroLogs := monitoreo.NuevoRegistroLogs("api", 200)
	log.SetOutput(io.MultiWriter(os.Stderr, registroLogs))

	config, err := CargarConfiguracion(os.Getenv)
	if err != nil {
		return err
	}

	firmador, err := seguridad.NuevoFirmador(config.SecretoJWT, config.DuracionToken)
	if err != nil {
		return err
	}

	credenciales, err := seguridad.CargarCredenciales(os.Getenv)
	if err != nil {
		return fmt.Errorf("credenciales: %w", err)
	}

	// Cargar el modelo una sola vez al iniciar.
	modelo, err := modelocontrolado.CargarModelo(config.RutaModelo)
	if err != nil {
		return fmt.Errorf("error cargando modelo: %w", err)
	}

	infoModelo, err := CargarInfoModelo(config.RutaModelo)
	if err != nil {
		return err
	}

	// Conectar con MongoDB al iniciar la API.
	ctxConexion, cancelarConexion := context.WithTimeout(context.Background(), 10*time.Second)
	almacen, err := persistencia.Conectar(ctxConexion)
	cancelarConexion()

	if err != nil {
		return fmt.Errorf("no se pudo conectar con MongoDB: %w", err)
	}
	defer almacen.Cerrar(context.Background())

	log.Println("Conexión con MongoDB establecida correctamente")

	// Redis es opcional: si no responde, la API sigue funcionando sin caché.
	ctxRedis, cancelarRedis := context.WithTimeout(context.Background(), 3*time.Second)
	redisCache, err := cache.Conectar(ctxRedis)
	cancelarRedis()

	if err != nil {
		log.Printf("Redis no disponible, se continúa sin caché: %v", err)
		redisCache = nil
	} else {
		log.Println("Conexión con Redis establecida correctamente")
		defer redisCache.Cerrar()
	}

	if config.CoordinadorURL == "" {
		log.Println("COORDINADOR_URL vacío: el panel del clúster quedará no disponible")
	}

	ctx, cancelar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancelar()

	servidorAPI := NuevoServidor(ctx, Dependencias{
		Almacen:      almacen,
		Cache:        redisCache,
		Modelo:       modelo,
		InfoModelo:   infoModelo,
		Coordinador:  NuevoClienteCoordinador(config.CoordinadorURL),
		Firmador:     firmador,
		Credenciales: credenciales,
		CORS:         seguridad.NuevaPoliticaCORS(config.OrigenesCORS),
		Proxy:        seguridad.NuevoProxyConfiable(config.ProxyConfiable, nil),
		Logs:         registroLogs,
	})

	// Cada línea de log nueva se envía a los administradores conectados.
	registroLogs.AlEscribir(func(e monitoreo.EntradaLog) {
		servidorAPI.Hub().Difundir("log", e, seguridad.RolAdmin)
	})

	servidorAPI.Iniciar()

	servidor := &http.Server{
		Addr:              config.Direccion,
		Handler:           servidorAPI.Rutas(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 * 1024,
	}

	log.Println("Modelo de referencia PC3 cargado correctamente")
	log.Printf("API REST disponible en %s", config.Direccion)

	errServidor := make(chan error, 1)
	go func() { errServidor <- servidor.ListenAndServe() }()

	select {
	case err := <-errServidor:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		log.Println("Deteniendo la API")
		ctxApagado, cancelarApagado := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelarApagado()
		_ = servidor.Shutdown(ctxApagado)
	}

	return nil
}
