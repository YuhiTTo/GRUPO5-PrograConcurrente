# Arquitectura y experiencia de usuario de SIRCP (TB2)

SIRCP estima el riesgo de que un procedimiento de contratación pública quede desierto o se cancele. La SPA en React se comunica con la API concentradora en Go mediante REST (JSON) y WebSocket. La API autentica con JWT, guarda las predicciones en MongoDB, usa Redis como caché y coordina el clúster TCP de entrenamiento.

## Pantallas y roles

| Ruta | Pantalla | Rol | Flujo |
| --- | --- | --- | --- |
| `/inicio-sesion` | Inicio de sesión | Público | Credenciales reales contra `POST /api/v1/auth/login`. Devuelve un JWT HS256 con rol y expiración |
| `/` | Panel de control | Analista y administrador | Agregados reales de MongoDB, impacto social, riesgo por categoría y método, últimas evaluaciones y predicciones en vivo por WebSocket |
| `/predicciones/nueva` | Nueva predicción (simulación) | Analista y administrador | Formulario con ejemplos precargados, resultado con escala de probabilidad y umbral |
| `/predicciones/consulta` | Consultar predicciones | Analista y administrador | Ficha completa por ID de MongoDB |
| `/entrenamiento` | Entrenamiento y resultados | Analista y administrador. Solo el administrador lanza trabajos | Métricas del modelo, matrices de confusión 2024 y 2025, curva por época, aceleración con goroutines, tiempos del clúster TCP y un formulario para lanzar un entrenamiento distribuido con progreso en vivo |
| `/cluster` | Administración del clúster | Administrador | Nodos conectados, CPU, memoria, latencia p50/p95/p99, Redis, historial de trabajos y logs en tiempo real |

## Capas

- `pages`: pantallas y el estado de sus formularios.
- `layouts` y `routes`: estructura del área de trabajo, protección de rutas por sesión y por rol, y cierre de sesión al expirar el token.
- `context`: `session` expone el usuario autenticado. `realtime` mantiene una conexión WebSocket con reconexión de espera exponencial y reduce los eventos (`metricas`, `prediccion`, `entrenamiento`, `log`) en un estado compartido.
- `components`: indicadores de estado, gráficos SVG sin dependencias externas, tarjetas y paneles.
- `services`: `http.ts` centraliza la URL base, el token Bearer, los tiempos de espera y los mensajes de error por código HTTP (401 cierra la sesión). `platform.ts` y `predictions.ts` validan cada respuesta antes de usarla.
- `hooks`: `useResource` carga y refresca datos REST; `useTheme` aplica el tema claro u oscuro.
- `styles`: `tokens.css` define el sistema de diseño y `app.css` los componentes.

## Seguridad de la integración

- El token se guarda en `sessionStorage`, de modo que se borra al cerrar la pestaña, y se envía como `Authorization: Bearer`. El WebSocket lo recibe como parámetro `token`, porque el navegador no permite cabeceras propias en el handshake.
- La interfaz oculta las rutas de administración a los analistas, pero la autorización real ocurre en Go: el servidor responde 403 aunque se llame al endpoint directamente.
- En Docker, nginx sirve la SPA y hace de proxy de `/api` y `/health` en el mismo origen, así que en producción no hace falta CORS. Además agrega `Content-Security-Policy`, `X-Frame-Options`, `X-Content-Type-Options` y `Referrer-Policy`. En desarrollo, Vite usa el mismo proxy, también para el WebSocket.

## Sistema de diseño y codificación por color

Referencias usadas:

- IBM Carbon, *Status indicator pattern*: cada estado combina forma, color y etiqueta. https://carbondesignsystem.com/patterns/status-indicator-pattern/
- NHS Scotland Turas, *Status palette*: asocia cada estado a una forma y mantiene el mismo significado en todo el producto. https://www.turasdesignsystem.nhs.scot/design/data-visualisation/status-palette/
- WCAG 2.1, criterio 1.4.1 (*Use of Color*) y Section508.gov, *Making color usage accessible*. https://www.section508.gov/create/making-color-usage-accessible/
- The Data School, *Why I stopped using red and green together in dashboards*: explica por qué conviene evitar el par rojo/verde. https://thedataschool.co.uk/vivek-patel/untitled-245

Reglas aplicadas:

1. **El riesgo usa azul y naranja**, nunca verde y rojo. Menor riesgo es azul (`--risk-low`) con un escudo con check; mayor riesgo es naranja (`--risk-high`) con un escudo con alerta. Este par divergente se distingue también con deuteranopía y protanopía.
2. **Ningún estado depende solo del color.** Cada indicador lleva icono, color y texto: listo con un círculo con check, entrenando con un spinner, advertencia con un triángulo, error con un octágono y en espera con un círculo punteado.
3. **El índigo de marca solo indica acciones y navegación**, nunca un estado.
4. **La probabilidad se muestra como una escala continua** con el umbral del modelo marcado, porque el valor crudo es menos útil que su distancia al umbral.
5. **La latencia toma color según la meta del enunciado (< 100 ms):** verde azulado por debajo de 50 ms, ámbar entre 50 y 100 ms y rojo desde 100 ms.
6. **Hay tema claro y oscuro con los mismos significados.** Los textos sobre fondos tintados mantienen un contraste de al menos 4,5:1. Las animaciones respetan `prefers-reduced-motion`.

## Identidad visual, iconografía y distribución

- **Logotipo.** El isotipo de SIRCP es un escudo índigo (`#3E4FD6`), que representa la contratación pública protegida, con tres barras ascendentes; la más alta usa el naranja de riesgo (`#D4580B`). Se dibuja en SVG en `components/Brand.tsx` (`LogoMark`), se usa en la barra lateral y en el inicio de sesión, y se repite como favicon en `public/favicon.svg`. Se lee bien a 32 px y sobre la barra lateral oscura.
- **Iconos.** Todos son de lucide con un mismo grosor de trazo (`--icon-stroke: 1.75`). Tamaños: 14–16 px en textos, insignias y botones, 18 px en la navegación y en los encabezados de panel, y 20–22 px en las tarjetas de indicadores. Cada elemento del menú, cada indicador y cada panel tiene un icono sobre un fondo tintado con el color suave de su significado. Los iconos son decorativos (`aria-hidden`), porque el texto siempre acompaña.
- **Espaciado.** Escala de 8 px (`--space-1` a `--space-6`, con medio paso de 4 px). Las cuadrículas usan 24 px de separación (16 px por debajo de 1280 px), los paneles 24 px de relleno y las filas de tabla 56 px de alto. El encabezado de cada página alinea antetítulo, título, descripción y acciones.
- **Jerarquía del panel de control.** Primero los cuatro indicadores clave, luego la tarjeta de impacto social con la cifra de alertas anticipadas por cada 100 procedimientos, y después el detalle por categoría, método y las últimas evaluaciones.

## Decisiones de interfaz

La barra lateral agrupa Análisis y Administración, y la segunda solo aparece para el rol administrador. El encabezado muestra el estado de la conexión en tiempo real, el selector de tema y la cuenta. Cada panel tiene estados de carga (skeleton), vacío y error. Los gráficos son SVG con `aria-label` y leyenda textual. En pantallas estrechas, el menú se abre como cajón y las cuadrículas pasan a una sola columna.
