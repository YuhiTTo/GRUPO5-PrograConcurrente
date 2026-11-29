# Verificación del frontend TB2

Pruebas realizadas el 28 de noviembre de 2026 con Node.js 24.22.3, npm 11.19.1 y Chromium en Linux. Se verificó la compilación mediante el servidor de previsualización de Vite y su proxy. La integración usó la API Go del repositorio, el modelo de referencia PC3 y una instancia de prueba de MongoDB 7.0.31. Redis se mantuvo fuera de esta prueba y la API funcionó en su modalidad sin caché.

| Prueba | Resultado observado |
| --- | --- |
| `npm ci`, `npm run typecheck`, `npm run lint`, `npm run build` | Correctos. Se generó `frontend/dist/`. |
| Acceso de demostración | Una ruta protegida redirigió al inicio de sesión. Se validaron credenciales vacías e incorrectas, visibilidad de la contraseña y acceso correcto. |
| `GET /health` | La API real respondió HTTP 200 y el panel mostró disponibilidad. |
| `POST /api/v1/predicciones` | Dos casos con datos de prueba dieron HTTP 200. El caso con los ocho campos obtuvo clase 0 y 11,03 %. El caso con fecha únicamente obtuvo clase 1 y 39,52 %. Ambos usaron el umbral del modelo, 22 %. Dos clics consecutivos en el primer caso generaron una sola solicitud. |
| Validación de fecha | La interfaz mostró el error para fecha vacía y año 2027. La API Go devolvió HTTP 400 al enviar 2027 directamente. |
| `GET /api/v1/predicciones/{id}` | La API real devolvió la ficha y los mismos valores de resultado guardados. También se verificaron el formato del ID y el mensaje de una búsqueda que devolvió HTTP 404. |
| Dashboard e historial | Se verificó el estado vacío, la deduplicación al recuperar el mismo ID, la conservación de las métricas al recargar y el resultado de dos evaluaciones con una por clase. |
| Errores controlados | Se interceptaron solicitudes en Chromium para verificar los mensajes ante HTTP 400, HTTP 503, JSON inesperado y desconexión. Se probó también el cambio de estado de salud y su comprobación manual. |
| Navegación móvil y consola | Se verificó el menú a 390 px, ambas rutas pendientes, el cierre de sesión y el borrado del historial. El flujo exitoso terminó sin errores de consola y no se detectaron excepciones de JavaScript. |

La prueba real se hizo con MongoDB como proceso local. Quedan pendientes la ejecución de Docker Compose y Redis en Windows y las integraciones de autenticación de la API, WebSockets, entrenamiento y administración del clúster.

## Integración completa TB2 (28 de noviembre de 2026)

La prueba se hizo con `docker compose up -d --build`, que levantó coordinador en modo servicio, cuatro workers, API, MongoDB 8.0, Redis 7 y el frontend en nginx (`http://127.0.0.1:8081`). Las variables de entorno se generaron solo para esta prueba y no se guardaron en el repositorio. Todas las solicitudes pasaron por el proxy nginx.

| Prueba | Resultado observado |
| --- | --- |
| `GET /health` | `{"coordinador":true,"estado":"ok","mongo":true,"redis":true}` |
| Endpoint protegido sin token | HTTP 401 |
| Analista en `GET /api/v1/cluster` | HTTP 403 |
| Tres `POST /api/v1/predicciones` con JWT de analista | HTTP 200 en 7,3 ms, 1,3 ms y 1,1 ms |
| `GET /api/v1/estadisticas` | `total: 3`, agregados por categoría y método |
| `POST /api/v1/entrenamiento` (administrador, 2 épocas, lote 4096) | HTTP 202. A los 3 s el trabajo figuraba `completado` con 4 workers |
| Cabeceras de nginx | `Content-Security-Policy` y `X-Frame-Options: DENY` presentes. `/cluster` devuelve la SPA (HTTP 200) |
| Inicio de sesión en Chromium | Redirige al panel con datos reales de MongoDB y la indicación "Tiempo real activo" |
| Lanzamiento desde la UI (3 épocas, lote 2048) | Progreso en vivo por WebSocket: 26,2 %, época 1/3, mini-lote 151/192. Terminó en 5,35 s |
| Administración del clúster | 4 workers con 768 lotes cada uno, 2 a 6 ms por gradiente, latencia p50/p95/p99 de 0,55/6,32/6,71 ms, historial de trabajos y logs de API y coordinador |
| Nueva predicción en tema claro | La probabilidad de 29,06 % aparece sobre la escala con el umbral de 22 %, con la clase "Mayor riesgo" en naranja |

Defectos encontrados y corregidos durante la prueba:

- **El WebSocket respondía 403 detrás de nginx.** `proxy_set_header Host $host` quita el puerto, así que el `Origin` (`127.0.0.1:8081`) no coincidía con el host. Se corrigió con `$http_host`.
- **El JWT quedaba en el log de acceso de nginx**, porque viaja en la query del WebSocket. Se desactivó `access_log` en `/api/v1/ws`.
- **El progreso venía como porcentaje de 0 a 100.** El frontend ahora lo normaliza antes de dibujar la barra.
