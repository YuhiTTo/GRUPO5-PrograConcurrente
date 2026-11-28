# Arquitectura y experiencia de usuario de SIRCP

SIRCP presenta las estimaciones de riesgo de desierto o cancelación para que un analista pueda revisar procedimientos de contratación pública. La interfaz muestra la probabilidad, la clase, el umbral y el modelo entregados por la API.

| Ruta | Pantalla | Flujo |
| --- | --- | --- |
| `/inicio-sesion` | Inicio de sesión | Ingresar a una sesión de demostración, identificada en pantalla |
| `/` | Panel de control | Revisar disponibilidad HTTP, conteos, distribución y evaluaciones de la pestaña |
| `/predicciones/nueva` | Nueva predicción | Completar los datos, evaluar y revisar el resultado |
| `/predicciones/consulta` | Consultar predicciones | Ingresar un ID de MongoDB y recuperar la contratación y su evaluación |
| `/entrenamiento` | Entrenamiento y resultados | Pantalla pendiente de integración |
| `/cluster` | Administración del clúster | Pantalla pendiente de integración |

## Capas

- `pages` contiene pantallas y los estados de sus formularios.
- `layouts` y `routes` componen el área de trabajo y controlan el acceso de demostración.
- `components` reúne la identidad y los componentes compartidos de visualización de resultados.
- `services` implementa el acceso de demostración y el cliente HTTP con Fetch. `types` refleja el contrato de predicción.
- `hooks` mantiene las evaluaciones consultadas o creadas durante la sesión de la pestaña.
- `styles` define colores y estilos compartidos.

## Comunicación y datos

React Router cambia de pantalla en la SPA. El cliente envía JSON a `POST /api/v1/predicciones` y consulta `GET /api/v1/predicciones/{id}`. La API Go aplica el modelo PC3 y persiste el resultado en MongoDB. Redis reutiliza cálculos y consultas cuando está disponible. `GET /health` indica que el servidor HTTP responde. Su contrato carece de diagnósticos de MongoDB y Redis.

El dashboard usa los resultados recibidos por la interfaz, cuenta IDs únicos y muestra explícitamente que su alcance es la sesión de la pestaña. La sesión y este historial se conservan al recargar y se limpian al cerrar sesión. Se almacenan resúmenes locales con ID, OCID y resultados. La consulta de la ficha completa se realiza mediante la API.

## Decisiones de interfaz

La navegación lateral agrupa el trabajo del analista y el encabezado identifica la sesión. En pantallas estrechas, el menú se despliega desde el encabezado. Los estados de riesgo combinan texto y color, los controles tienen etiquetas visibles y la interfaz presenta estados vacíos, de carga y de error. La distribución binaria usa barras CSS y valores textuales. El resultado toma la clase y el umbral de la API.

## Integraciones posteriores

El responsable de seguridad debe definir la autenticación real, el manejo de sesión y expiración, la autorización en Go para cada endpoint y las políticas de origen y transporte del entorno de publicación. La sesión de demostración delimita la navegación de la SPA. El backend de PC4 expone actualmente las rutas sin autenticación. Entrenamiento, WebSockets y administración del clúster quedan pendientes.
