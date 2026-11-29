# Despliegue TB2 y guion para el video

Guía para levantar el sistema completo en una sola máquina con Docker Compose,
cargar datos reales y grabar el video y las capturas del informe.

## 1. Requisitos

- Docker Engine 24 o superior con Docker Compose v2 (`docker compose version`).
- Python 3.10 o superior (solo para cargar datos de demostración).
- Unos 4 GB de RAM libres y los CSV de OECE en `data/` (ver "Flujo de datos" en
  el README).

## 2. Preparar los datos

El clúster entrena con `data/entrenamiento_controlado.csv`. Si no existe:

```sh
go run ./preparacion/preparar_dataset_controlado.go
```

Genera unos 173 MB a partir de `data/main.csv` y los demás CSV de OECE.

## 3. Configurar el entorno

```sh
cp .env.example .env
openssl rand -hex 32        # pegue el resultado en JWT_SECRET
```

En `.env` cambie todas las contraseñas `change-me`: `MONGO_ROOT_PASSWORD`,
`REDIS_PASSWORD`, `ADMIN_CLAVE` y `ANALISTA_CLAVE`. La API no inicia si
`JWT_SECRET` tiene menos de 32 bytes. `.env` está en `.gitignore`; no lo suba.

## 4. Levantar el sistema

```sh
docker compose up -d --build
docker compose ps
```

Se levantan 9 contenedores: `coordinador`, `worker-1` a `worker-4`, `api`,
`frontend` (nginx), `mongo` y `redis`. Todos usan `restart: unless-stopped`,
así que vuelven a arrancar solos al reiniciar Docker.

| Servicio | Dirección | Uso |
|---|---|---|
| Aplicación web | http://localhost:8081 | Interfaz para el video |
| Swagger de la API | http://localhost:8080/docs | Documentación de endpoints |
| Salud | http://localhost:8081/health | Estado de API, MongoDB, Redis y coordinador |

Los puertos solo escuchan en `127.0.0.1`. El coordinador (9000 y 9100), MongoDB
y Redis quedan dentro de la red de Docker.

Comprobación rápida:

```sh
curl -s localhost:8081/health
# {"coordinador":true,"estado":"ok","mongo":true,"redis":true,"servicio":"api-pc4"}
```

## 5. Cargar datos reales para el panel

MongoDB arranca vacío. Este script toma una muestra aleatoria de procedimientos
reales publicados en 2025 desde `data/main.csv` y los evalúa con la API:

```sh
API_USUARIO=analista API_CLAVE='<clave del analista>' python3 scripts/cargar_demo.py -n 60
# 60 predictions saved (31 higher risk) from 60 sampled procedures of 2025.
```

Opciones: `-n` (cantidad), `-anio` (año de publicación), `-semilla` (muestra
reproducible) y `-api` (por defecto `http://localhost:8081`). El inicio de
sesión admite 5 intentos por minuto e IP; el script inicia sesión una sola vez.

## 6. Guion del video (máximo 6 minutos)

El enunciado exige como máximo 6 minutos y que participen los tres integrantes.
Grabe en una ventana de 1440 × 900 o mayor. Cada escena indica qué requisito
del enunciado demuestra.

| # | Escena | Qué mostrar | Requisito |
|---|---|---|---|
| 1 | Arquitectura | `docker compose ps` con los 9 contenedores en ejecución | Despliegue con Compose |
| 2 | Inicio de sesión | Clave incorrecta (mensaje de error), luego ingreso como `analista` | Autenticación JWT |
| 3 | Rol limitado | Como analista no aparece "Administración del clúster"; abrir `/cluster` redirige al panel | Políticas de seguridad |
| 4 | Panel de control | Métricas desde MongoDB, riesgo por categoría e impacto social | Datos reales y beneficiarios |
| 5 | Nueva predicción | "Cargar ejemplo" y "Evaluar": probabilidad, umbral y badge de riesgo | Predicción en tiempo real |
| 6 | Tiempo real | Con dos ventanas abiertas, una predicción nueva aparece en "En vivo" en la otra | WebSocket |
| 7 | Consultar | Buscar la predicción recién creada por su ID | Persistencia en MongoDB |
| 8 | Administrador | Cerrar sesión e ingresar como `admin` | Roles |
| 9 | Clúster | 4 workers conectados, CPU, latencia p50/p95/p99, goroutines y logs en vivo | Panel administrador |
| 10 | Entrenamiento | Lanzar 1 época con lote 8 192 y ver el progreso por WebSocket hasta "Completado" | Coordinador del clúster con parámetros de la UI |
| 11 | Resultados | AUC, matrices de confusión, curva de validación y aceleración con goroutines | Visualización de resultados |
| 12 | Tema oscuro | Cambiar el tema con el botón de la barra superior | Diseño y accesibilidad |
| 13 | API | `/docs` (Swagger) y una llamada sin token que responde 401 | API documentada y protegida |

Para la escena 6, abra la segunda ventana en modo incógnito: la sesión se
guarda en `sessionStorage`, una por pestaña.

## 7. Capturas para el informe

Guárdelas en `docs/evidencias/capturas_tb2/` con estos nombres:

| Archivo | Pantalla |
|---|---|
| `01_login.png` | Inicio de sesión con el mensaje de error |
| `02_panel.png` | Panel de control con datos cargados |
| `03_prediccion.png` | Resultado de una predicción de mayor riesgo |
| `04_consulta.png` | Consulta por ID |
| `05_entrenamiento_progreso.png` | Trabajo en curso con barra de progreso |
| `06_resultados.png` | Matrices de confusión y curva de validación |
| `07_cluster.png` | Workers, métricas y logs |
| `08_tema_oscuro.png` | Cualquier pantalla en tema oscuro |
| `09_swagger.png` | Documentación en `/docs` |
| `10_compose_ps.png` | Terminal con `docker compose ps` |

## 8. Operación

```sh
docker compose logs -f api coordinador     # seguir logs
docker compose restart api                 # reiniciar un servicio
docker compose stop                        # detener sin borrar datos
docker compose down                        # quitar contenedores (conserva MongoDB)
docker compose down -v                     # quitar también los datos de MongoDB
```

Tras cambiar el código, vuelva a ejecutar `docker compose up -d --build`.

## 9. Problemas frecuentes

| Síntoma | Causa y solución |
|---|---|
| `copie .env.example a .env` al iniciar | Falta `.env` o una variable; vea el paso 3 |
| La API se reinicia en bucle | `JWT_SECRET` con menos de 32 bytes: `docker compose logs api` |
| "Demasiados intentos" al iniciar sesión | Límite de 5 por minuto e IP; espere un minuto |
| El clúster muestra 0 workers | `docker compose restart worker-1 worker-2 worker-3 worker-4` |
| El entrenamiento responde 503 | Coordinador caído o sin `data/entrenamiento_controlado.csv` (paso 2) |
| El panel está vacío | MongoDB nuevo; ejecute el paso 5 |
| La sesión se cierra sola | El token expira a las 8 horas (`JWT_DURACION_MINUTOS`) |
