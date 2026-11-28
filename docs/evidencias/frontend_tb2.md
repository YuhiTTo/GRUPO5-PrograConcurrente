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
