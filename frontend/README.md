# SIRCP · Frontend TB2

El Sistema Inteligente de Riesgo en Compras Públicas permite evaluar procedimientos, consultar predicciones persistidas por la API Go, seguir el entrenamiento distribuido y administrar el clúster en tiempo real. Es un prototipo académico de UPC, grupo 5. La probabilidad devuelta representa la estimación de que el procedimiento termine desierto o cancelado.

## Requisitos

- Node.js 20 desde 20.19, Node.js 22 desde 22.13, o Node.js 24 y posteriores. Node.js 26 y npm 11 satisfacen el requisito.
- Docker Desktop con Docker Compose para levantar los servicios del repositorio, o acceso a una instancia ejecutable de la API PC4.
- PowerShell en Windows. Usa `npm.cmd` para ejecutar los comandos de npm.

## Ejecutar en Windows

Desde la raíz del repositorio, crea el `.env` del backend si todavía no existe. Completa en tu equipo las variables de MongoDB y Redis del archivo según el [README del proyecto](../README.md).

```powershell
if (-not (Test-Path .env)) { Copy-Item .env.example .env }
docker compose up -d --build
Invoke-RestMethod http://localhost:8080/health
```

Ese comando levanta todo: el coordinador en modo servicio, los cuatro workers, la API, MongoDB, Redis y el frontend. La SPA queda servida por nginx en `http://localhost:8081`, con la API y el WebSocket en el mismo origen. Antes, los workers necesitan `data/entrenamiento_controlado.csv` (ver el README del proyecto).

```powershell
Set-Location frontend
npm.cmd ci
npm.cmd run dev
```

Abre `http://localhost:5173` para desarrollo o `http://localhost:8081` para la versión en Docker. Ingresa con los usuarios `ADMIN_USUARIO`/`ADMIN_CLAVE` o `ANALISTA_USUARIO`/`ANALISTA_CLAVE` definidos en el `.env` de la raíz. La API los valida y entrega un JWT.

## Configuración de API

Los valores por defecto conectan el proxy de Vite con `http://127.0.0.1:8080`. Para cambiar el destino del proxy, copia `.env.example` a `.env.local` dentro de `frontend` y configura `API_PROXY_TARGET`. Reinicia Vite después de cambiarlo.

Si el frontend se sirve desde otro origen y la API autoriza ese origen, configura `VITE_API_BASE_URL` con la URL base de la API y vuelve a compilar. Las variables `VITE_` son públicas. Para una instalación en el mismo origen, sirve `dist/`, reenvía `/health` y `/api/v1/` a Go y configura el retorno a `index.html` para las rutas de React Router. `nginx.conf` es la configuración de referencia e incluye la actualización a WebSocket de `/api/v1/ws`. El proxy local de Vite solo opera en desarrollo y previsualización, y también reenvía el WebSocket.

## Compilación y comprobaciones

```powershell
npm.cmd run typecheck
npm.cmd run lint
npm.cmd run build
npm.cmd run preview
```

La compilación queda en `frontend/dist/`. Abre `http://localhost:4173` para previsualizarla.

## Funcionalidades

- Inicio de sesión con JWT (`POST /api/v1/auth/login`). Los roles son analista y administrador. La sesión se cierra cuando el token expira o la API responde 401.
- Panel de control con agregados reales de MongoDB (`GET /api/v1/estadisticas`), impacto social calculado con las métricas del modelo, riesgo por categoría y método, últimas evaluaciones (`GET /api/v1/predicciones`) y predicciones en vivo por WebSocket.
- Nueva predicción (simulación) con ejemplos precargados y una escala de probabilidad que marca el umbral.
- Consulta por ID de MongoDB.
- Entrenamiento y resultados: AUC, matrices de confusión de 2024 y 2025, curva por época, aceleración con goroutines y tiempos del clúster TCP. El administrador configura épocas y tamaño de lote y lanza un entrenamiento distribuido, cuyo progreso se ve en tiempo real.
- Administración del clúster (solo administrador): nodos, CPU, memoria, latencia p50/p95/p99, Redis, historial de trabajos y logs.
- Tema claro y oscuro, navegación accesible con teclado y codificación de estado con color, icono y texto.

Para una prueba manual, entra como administrador, usa **Cargar ejemplo** en Nueva predicción y evalúa. El panel de control muestra la evaluación en vivo. Después, en Entrenamiento, lanza un trabajo de 1 época y sigue su avance en Administración del clúster.

Las rutas, capas de React, estado local y contrato de integración se describen en la [arquitectura de SIRCP](../docs/arquitectura_frontend_tb2.md).

Consulta los [resultados de verificación](../docs/evidencias/frontend_tb2.md).
