# SIRCP · Frontend TB2

El Sistema Inteligente de Riesgo en Compras Públicas permite evaluar procedimientos y consultar predicciones persistidas por la API Go de PC4. Es un prototipo académico de UPC, grupo 5. La probabilidad devuelta representa la estimación de que el procedimiento termine desierto o cancelado.

## Requisitos

- Node.js 20 desde 20.19, Node.js 22 desde 22.13, o Node.js 24 y posteriores. Node.js 26 y npm 11 satisfacen el requisito.
- Docker Desktop con Docker Compose para levantar los servicios del repositorio, o acceso a una instancia ejecutable de la API PC4.
- PowerShell en Windows. Usa `npm.cmd` para ejecutar los comandos de npm.

## Ejecutar en Windows

Desde la raíz del repositorio, crea el `.env` del backend si todavía no existe. Completa en tu equipo las variables de MongoDB y Redis del archivo según el [README del proyecto](../README.md).

```powershell
if (-not (Test-Path .env)) { Copy-Item .env.example .env }
docker compose build coordinador
docker compose up -d mongo redis api
Invoke-RestMethod http://localhost:8080/health
```

El servicio `coordinador` declara la construcción de la imagen que también ejecuta la API. El comando de construcción solo crea la imagen. El segundo comando arranca la API y sus dependencias.

```powershell
Set-Location frontend
npm.cmd ci
npm.cmd run dev
```

Abre `http://localhost:5173`. Usa el usuario `analista` y la contraseña `sircp-demo`. Son credenciales públicas de la demostración y se validan en la SPA.

## Configuración de API

Los valores por defecto conectan el proxy de Vite con `http://127.0.0.1:8080`. Para cambiar el destino del proxy, copia `.env.example` a `.env.local` dentro de `frontend` y configura `API_PROXY_TARGET`. Reinicia Vite después de cambiarlo.

Si el frontend se sirve desde otro origen y la API autoriza ese origen, configura `VITE_API_BASE_URL` con la URL base de la API y vuelve a compilar. Las variables `VITE_` son públicas. Para una instalación en el mismo origen, sirve `dist/`, reenvía `/health` y `/api/v1/` a Go y configura el retorno a `index.html` para las rutas de React Router. El proxy local de Vite solo opera en desarrollo y previsualización.

## Compilación y comprobaciones

```powershell
npm.cmd run typecheck
npm.cmd run lint
npm.cmd run build
npm.cmd run preview
```

La compilación queda en `frontend/dist/`. Abre `http://localhost:4173` para previsualizarla.

## Funcionalidades y alcance

- Inicio y cierre de sesión de demostración. La validación de usuario en React delimita el acceso a las pantallas. El backend todavía expone las rutas sin autenticación.
- Panel de control con estado HTTP y estadísticas de IDs únicos creados o consultados en la sesión de la pestaña. `/health` verifica que la API responda.
- Evaluación por `POST /api/v1/predicciones`. Solo la fecha es obligatoria y se envía en formato `AAAA-MM-DD`, con años entre 2004 y 2026. Las sugerencias de método provienen de `modelocontrolado/caracteristicas.go` y las categorías de `ml/ml_test.go`. El modelo normaliza el método y codifica la categoría recibida como texto.
- Consulta por `GET /api/v1/predicciones/{id}` con ID hexadecimal de MongoDB de 24 caracteres. Se muestran los campos guardados y el resultado de la evaluación.
- Entrenamiento, administración de clúster, seguridad de la API y WebSockets quedan pendientes.

Para una prueba manual, usa fecha `2025-05-20`, método `open`, categoría `goods` y un OCID de prueba. Envía el formulario, copia el ID y búscalo en **Consultar predicciones**. Revisa que la búsqueda conserve el resultado y que el panel cuente el mismo ID una sola vez.

Las rutas, capas de React, estado local y contrato de integración se describen en la [arquitectura de SIRCP](../docs/arquitectura_frontend_tb2.md).

Consulta los [resultados de verificación](../docs/evidencias/frontend_tb2.md).
