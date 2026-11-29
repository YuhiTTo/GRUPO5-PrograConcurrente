# Evidencias del backend TB2

Fecha: 28/11/2026. Equipo local Linux, Go 1.27.3. Rama `feature/tb2-completo`.

Este documento registra qué se probó en el backend de TB2 (API segura,
WebSocket, métricas y coordinador en modo servicio), con qué comandos y qué
resultado se observó.

## 1. Pruebas automatizadas

```sh
gofmt -l seguridad tiemporeal monitoreo cmd worker distribucion persistencia cache
go vet ./seguridad ./tiemporeal ./monitoreo ./cmd/... ./worker ./distribucion ./persistencia ./cache
go test -race ./seguridad ./tiemporeal ./monitoreo ./cmd/... ./worker ./distribucion ./persistencia ./cache ./datos ./modelocontrolado
```

Resultado: `gofmt` sin archivos pendientes, `go vet` sin avisos y todas las
pruebas en verde con el detector de carreras. Los paquetes con goroutines
(`tiemporeal`, `cmd/api`, `cmd/coordinador`) se repitieron 50 veces
(`-count=50`) sin fallos. Esa repetición detectó una carrera en el cierre del
WebSocket (ver sección 4), que se corrigió.

| Paquete | Qué se verifica |
|---|---|
| `seguridad` | Firma y verificación HS256, expiración, rechazo de tokens manipulados (carga cambiada, `alg: none`, otro secreto), secreto de menos de 32 bytes, credenciales en tiempo constante, middleware de token y de rol (401/403), limitador de 5 intentos por minuto (también con 100 goroutines simultáneas), CORS (lista blanca, mismo origen, solicitud previa 204/403) y cabeceras de seguridad. |
| `tiemporeal` | `Sec-WebSocket-Accept` con el ejemplo de RFC 6455, validación del handshake, decodificación de frames enmascarados (longitudes de 7, 16 y 64 bits y el ejemplo "Hello" del RFC), rechazo de frames sin máscara, demasiado grandes o de control inválidos, difusión del Hub por rol, desconexión de clientes lentos, y una conexión real: eventos, filtro por rol, ping/pong y cierre con código 1000. |
| `monitoreo` | Percentiles por rango más cercano, búfer circular, contadores concurrentes, lectura de `/proc/self/stat`, cálculo de CPU y degradación a 0 sin `/proc`, y registro de logs alimentado por el paquete `log`. |
| `worker` | El worker ignora `HEARTBEAT` y, con `JOB_START`, reinicia el barajado: dos trabajos iguales producen el mismo gradiente. La prueba falla si se quita la restauración del orden de los datos. |
| `cmd/coordinador` | Estado `esperando` sin workers y 503 al lanzar; validación 400; dos workers reales que reciben latidos, entrenan dos trabajos seguidos sin desconectarse; 409 con un trabajo en curso; progreso y archivo de salida por trabajo; un worker defectuoso se retira, el trabajo queda en `error` y el worker sano completa el trabajo siguiente; registros duplicados o con dataset incompatible se rechazan. |
| `cmd/api` | Inicio de sesión, `/auth/yo`, 401/429, rutas protegidas y por rol, predicción con caché MISS/HIT, consulta, listado y límites, MongoDB caído (503), métricas del modelo y promedios del benchmark, lanzamiento del entrenamiento (202, 400, 409 y 503 con coordinador caído), `/api/v1/cluster`, `/health`, CORS y CSP, OpenAPI con todas las rutas, y WebSocket extremo a extremo (token, origen, `metricas` solo para admin, `prediccion` y `entrenamiento` para todos). |

## 2. Modo por lotes sin cambios (prueba diferencial)

Se compiló el coordinador y el worker de la versión anterior (commit base) y de
la versión nueva, y se entrenó con los datos reales
(`data/entrenamiento_controlado.csv`, 393 181 registros):

```sh
./coordinador -addr 127.0.0.1:9011 -workers 2 -epocas 1 -lote 8192 -salida lotes_nuevo.json
./worker -id worker-1 -coordinador 127.0.0.1:9011 -goroutines 2   # y worker-2
```

Resultado: los 13 037 pesos son idénticos entre ambas versiones; la salida de
consola solo difiere en el orden de llegada de los workers y en los tiempos.
Ambos workers terminan con código 0 al recibir `STOP`.

## 3. Modo servicio con datos reales

```sh
./coordinador -servicio -http 127.0.0.1:9100 -addr 127.0.0.1:9000 -salida servicio/modelo_pc4.json
./worker -id worker-1 -coordinador 127.0.0.1:9000 -goroutines 2   # y worker-2
curl -X POST 127.0.0.1:9100/trabajos -d '{"epocas":1,"lote":8192}'
curl 127.0.0.1:9100/estado
```

Observado:

- Los dos workers se registran en unos 4 s (carga del CSV) y el estado pasa de
  `esperando` a `listo`.
- `POST /trabajos` responde 202 `{"trabajo_id":"trabajo-1"}`; un segundo envío
  inmediato responde 409 `{"error":"Ya hay un entrenamiento en curso"}`.
- `GET /estado` muestra el avance: lote 19/48 (39.5 %), 39/48 (81.2 %) y
  48/48 (100 %, `completado`, 311 ms), con 4-5 ms de respuesta por worker.
- Los pesos de `modelo_pc4_trabajo-1.json` son idénticos a los del modo por
  lotes con los mismos parámetros.
- Tras 70 s sin trabajos (dos latidos) los workers siguen conectados y un
  segundo trabajo (`{"epocas":2,"lote":4096}`, 96 lotes) termina en 1 044 ms.
- Tras más de 5 minutos sin trabajos (el plazo de espera del worker,
  `TimeoutEsperaTrabajo`), los workers siguen conectados y aceptan un trabajo
  nuevo, porque los latidos renuevan ese plazo.

## 4. API con MongoDB, Redis y coordinador reales

MongoDB 8.0 y Redis 7 en contenedores temporales; la API con
`MONGO_URI=mongodb://127.0.0.1:27018`, `COORDINADOR_URL=http://127.0.0.1:9100`
y `CORS_ORIGENES=http://localhost:5173`.

| Prueba | Resultado observado |
|---|---|
| `JWT_SECRET=corto ./api` | La API se niega a iniciar: "JWT_SECRET debe tener al menos 32 bytes" (código 1). |
| `GET /health` | `{"estado":"ok","servicio":"api-pc4","mongo":true,"redis":true,"coordinador":true}` |
| Login analista y admin | 200 con `token`, `usuario`, `rol` y `expira` (RFC 3339). |
| `GET /api/v1/predicciones` sin token | 401 |
| `GET /api/v1/cluster` con analista | 403 `{"error":"Permisos insuficientes para esta operación"}` |
| Token con la firma alterada | 401 `{"error":"Token inválido"}` |
| Dos predicciones iguales | 200 con `X-Cache: MISS` y luego `HIT`; cabeceras CSP y `X-Frame-Options: DENY`. |
| Listado y estadísticas | Listado del más reciente al más antiguo; `{"total":2,"alto_riesgo":0,"bajo_riesgo":2,...,"ultimas_24h":2}` |
| `GET /api/v1/modelo` | Umbral 0.22, AUC de validación 0.6627, AUC de prueba 0.6295, F1 0.393, 14 épocas en el historial. |
| `GET /api/v1/entrenamiento/benchmark` | Goroutines: 1, 2, 4 y 8 workers (aceleración 4.823 con 8). Clúster TCP: 160.734, 191.875 y 295.836 ms para 1, 2 y 4 workers. |
| `POST /api/v1/entrenamiento` (admin) | 202 `{"trabajo_id":"trabajo-3"}` |
| `GET /api/v1/cluster` | Coordinador disponible con 2 workers e historial; métricas de la API (memoria 18.1 MB, 17 goroutines, latencia p50 0.71 ms) y logs de la API y del coordinador. |
| Solicitud previa CORS desde `http://localhost:5173` | 204 con `Access-Control-Allow-Origin` |
| `/docs` | 200 con una CSP que permite Swagger UI desde unpkg. |
| 7 inicios de sesión fallidos seguidos | 401, 401 y luego 429 (el límite cuenta todos los intentos del minuto, incluidos los inicios de sesión anteriores de la prueba). |
| WebSocket analista | Handshake 101; recibe `prediccion` (2) y `entrenamiento`; cierre con código 1000. |
| WebSocket admin | Además recibe `log` y `metricas` cada 2 s. |
| WebSocket desde un origen no autorizado | 403 |
| Coordinador detenido | `/health` informa `coordinador:false`, `/api/v1/cluster` devuelve `disponible:false` y `POST /api/v1/entrenamiento` responde 503; la API sigue en servicio. |

Carrera corregida: si el servidor encolaba un cierre 1002 (frame sin máscara)
al mismo tiempo que el Hub retiraba al cliente, la goroutine de escritura podía
enviar el cierre genérico 1001. Ahora siempre envía primero el frame de control
pendiente.

## 5. Limitaciones conocidas

- El porcentaje de CPU usa 100 ticks por segundo (valor estándar de Linux) y se
  normaliza a la capacidad total de la máquina; fuera de Linux se informa 0.
- Si el coordinador se reinicia, los workers terminan y deben volver a
  iniciarse (por ejemplo con una política de reinicio en Docker Compose).
- La API solo acepta `X-Real-IP` cuando la conexión viene del proxy declarado en `PROXY_CONFIABLE` (en Compose, el contenedor `frontend`; su IP se resuelve por DNS cada 30 s). Una conexión directa al puerto 8080 con `X-Real-IP` falsificado se limita por su IP real.
- La comparación de mismo origen exige también el mismo esquema (`EsquemaSolicitud`, con `X-Forwarded-Proto` fijado por nginx).
- La conexión WebSocket se cierra con el código 1008 cuando vence el token (`AtenderHasta`).