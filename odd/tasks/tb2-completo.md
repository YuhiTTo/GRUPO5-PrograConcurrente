# TB2 complete: secure API, WebSocket, cluster admin and SPA redesign

Objective: finish TB2 (due 2026-11-29 23:30) on top of SeuNg720p's `feature/tb2-frontend`.
Branch: `feature/tb2-completo` (from `develop` = `origin/main` + `origin/feature/tb2-frontend`). Delivery: single PR to develop, user decides push. Runners: `go test -race ./...` on touched packages, `npm run build` + `npm run lint` in `frontend/`.

## Specs

- S1 (statement, API): "Puede gestionar la autenticación con JWT tokens." Real login against the Go API replaces the demo session. Roles `analista` and `admin`. Credentials and secret come from env (`JWT_SECRET`, `ADMIN_USUARIO`, `ADMIN_CLAVE`, `ANALISTA_USUARIO`, `ANALISTA_CLAVE`). Prediction and data endpoints require a valid Bearer token; cluster and training-launch endpoints require `admin`.
- S2 (statement, TB2): "Integrar el frontend con el API concentradora (configuración de políticas de seguridad de API)". CORS allowlist from `CORS_ORIGENES`, security headers, login rate limiting, body size limits.
- S3 (statement, API): "Servir datos en tiempo real al frontend en formato JSON usando websockets". WebSocket endpoint pushing JSON events (metrics, predictions, training progress, logs).
- S4 (statement, API): "Hacer de coordinador del cluster, enviando tareas a los nodos de cómputo y unificando resultados." The API launches a distributed training job on the TCP coordinator with parameters entered in the UI (rubric: "configura el aplicativo con parámetros ingresados desde la UI").
- S5 (statement, frontend): "Panel administrador: métricas del cluster (uso CPU, latencia, número de nodos, logs)."
- S6 (statement, frontend): "Visualización de resultados (entrenamiento y simulación)". Training results page: model metrics (AUC, F1, confusion matrix), speedup/efficiency benchmark, live progress of a launched job.
- S7 (statement, Parte D): "mostrar, con datos reales, qué problema resuelve el sistema y a cuántas personas podría beneficiar." Dashboard shows real aggregates from MongoDB and social impact.
- S8 (user, 2026-11-28): "acabalo compleot mejora la ux y ui, manejar tecncia de codio de colore,s y dise;o, busca refeevias para inpiarte". Redesign with a coherent color-coding system (risk semantic colors), design tokens, light/dark, accessible contrast.
- S9: frontend served in `compose.yaml` (nginx, proxy to API including WebSocket upgrade).

## API contract (shared by backend and frontend)

All JSON. Errors: `{"error": "<mensaje>"}`.

- `POST /api/v1/auth/login` `{usuario, clave}` -> 200 `{token, usuario, rol, expira}` (expira RFC3339); 401 bad credentials; 429 too many attempts (5/min per IP).
- `GET /api/v1/auth/yo` (Bearer) -> 200 `{usuario, rol, expira}`; 401.
- `GET /health` public -> `{estado:"ok", servicio, mongo:bool, redis:bool, coordinador:bool}`.
- `POST /api/v1/predicciones` (any role) unchanged body/response.
- `GET /api/v1/predicciones/{id}` (any role) unchanged.
- `GET /api/v1/predicciones?limite=N` (any role, N<=100, default 20) -> `{predicciones:[{id, ocid, titulo, metodo, categoria, probabilidad, clase_predicha, umbral, fecha_consulta}]}` newest first.
- `GET /api/v1/estadisticas` (any role) -> `{total, alto_riesgo, bajo_riesgo, probabilidad_promedio, por_categoria:[{clave,total,alto_riesgo}], por_metodo:[...], ultimas_24h}`.
- `GET /api/v1/modelo` (any role) -> PC3 model metrics: `{descripcion, anio_inicio_entrenamiento, anio_fin_entrenamiento, anio_validacion, registros_entrenamiento, registros_validacion, umbral, auc_validacion, auc_prueba, ap_validacion, ap_prueba, validacion:{vp,vn,fp,fn,exactitud,precision,recall,f1}, prueba:{...}, historial:[...as in model file]}`.
- `GET /api/v1/entrenamiento/benchmark` (any role) -> `{paralelo:[{workers,tiempo_ms,aceleracion,eficiencia}], cluster:[{workers,tiempo_ms_promedio,repeticiones}]}` (from PC3 goroutines benchmark and PC4 TCP benchmark evidence).
- `POST /api/v1/entrenamiento` (admin) `{epocas:1..5, lote:256..65536}` -> 202 `{trabajo_id}`; 409 job running; 503 coordinator unavailable; 400 invalid.
- `GET /api/v1/cluster` (admin) -> `{coordinador:{disponible, estado:"esperando"|"listo"|"entrenando"|"error", workers:[{id, direccion, conectado_desde, lotes, ultimo_ms, promedio_ms}], trabajo:{id, epocas, lote, epoca, lote_actual, total_lotes, progreso, inicio, duracion_ms, error}|null, historial:[{id, workers, epocas, lote, duracion_ms, fin}]}, api:{cpu_porcentaje, memoria_mb, goroutines, solicitudes, latencia_ms:{p50,p95,p99}, cache:{aciertos, fallos}, inicio}, logs:[{hora, nivel, origen, mensaje}]}`.
- `GET /api/v1/ws?token=<jwt>` WebSocket (RFC 6455). Server messages `{tipo, hora, datos}`: `tipo` in `metricas` (admin only, same shape as `/api/v1/cluster`, every 2 s), `prediccion` (all, `{id, ocid, titulo, probabilidad, clase_predicha}` on each new prediction), `entrenamiento` (all, the `trabajo` object on change), `log` (admin only, one log entry).

## Tasks

- T1 [S1-S4] Backend Go: security, WebSocket hub, metrics, coordinator service mode. Route: delegated (parallel unit, disjoint surface `cmd/`, Go packages). Status: done, commit 75a997d. Contract deviations: `progreso` is 0-100; extra fields `trabajo.estado`, `trabajo.workers`, `api.clientes_ws`.
- T2 [S5-S9] Frontend redesign + integration + compose/nginx. Route: inline (parent), parallel to T1. Status: done, commit 61115aa.
- T3 [all] Seam check: full stack in Docker, end-to-end evidence, docs/README/evidence update. Route: inline. Status: done, commit f309af3 (e2e in Docker through nginx; fixed WS 403 from `$host`, JWT in access log, progress scale). Native review: consent pending (risk high, item 2).

## Log

- L1 (2026-11-28, user): "revisa qeu este todo actulizado, y servida las ramam nuevas, un coma;ero me dijo que avanzo, para la entrega del la sigueinte parte del trbaajoa, hay qeu revisarlo, y avanr todo lo demas que falta, para tneerelo todo completo"
- L2 (2026-11-28, user): "Encargeue tu , acabalo compleot mejora la ux y ui, manejar tecncia de codio de colore,s y dise;o, busca refeevias para inpiarte, asi mismo, como puede crear un dise;o co lo mcp de pen disponibles y de mas"
- L3: `data/entrenamiento_controlado.csv` regenerated locally (173 MB) with `go run preparacion/preparar_dataset_controlado.go` so the TCP cluster can run.
- L4: `.env.example` update is blocked by local permission rules; proposed content at the backend writer scratch `env.example.propuesto` must be copied by the user.
- L5 (2026-11-28, user): asked to use Penpot MCP (registered in local scope; needs session restart).
- L6: native review stopped with lens_context_budget_exceeded (8197 lines); independent verifier passed S1-S4, S9. Fixed F1 (X-Real-IP spoofing via published 8080), F2 (origin scheme), F3 (WS outlives token), P1 (coordinator 9000 published) in c71036d; re-probed live: spoofed IPs now 429 after 5, https origin 403, 9000 unpublished. F4 (no per-user WS cap) left as follow-up.
