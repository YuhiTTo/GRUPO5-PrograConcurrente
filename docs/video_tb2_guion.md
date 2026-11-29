# Guion del video TB2 (SIRCP)

Video de presentación de la solución para el TB2 de CC65 Programación
Concurrente y Distribuida (UPC 2026-20, Grupo 5, caso 4). Dura 5:47 (347 s),
por debajo del máximo de 6 minutos, y tiene tres bloques, uno por integrante.

- Video sin voz: `~/Videos/SIRCP_TB2/SIRCP_TB2_video_sin_voz.mp4`
  (1920 × 1080, 30 fps, sin audio).
- Cada bloque empieza con un rótulo "Presenta: <nombre>".
- Presentación de apoyo: `docs/presentacion/SIRCP_TB2_presentacion.pptx` (15
  diapositivas, también en PDF). Sigue el mismo orden del video y cada
  diapositiva lleva en las notas el texto que lee su integrante.
- El texto está escrito para leerse a unas 2.2 palabras por segundo. Cada línea
  indica cuándo empieza dentro del video y dentro de la grabación de su
  integrante.
- La demostración del bloque 3 es una grabación real del sistema desplegado,
  reproducida a 1.25×.

| Bloque | Integrante | Inicio | Fin | Duración de la grabación |
|---|---|---|---|---|
| 1 | Peña Cárdenas, Jhamil Brijan (U201714492) | 0:00 | 1:58 | 118 s |
| 2 | Manchay Paredes, Lucero Salome (U202216120) | 1:58 | 3:52 | 114 s |
| 3 | Mayhua Hinostroza, José Antonio (U202218044) | 3:52 | 5:47 | 115 s |

## Bloque 1: Jhamil (0:00–1:58)

Problema, pregunta de impacto social, limpieza concurrente y arquitectura.

| Video | En su grabación | En pantalla | Texto que lee |
|---|---|---|---|
| 0:00–0:12 | 0:00 | Portada: logo SIRCP, curso, Grupo 5, caso 4. Rótulo "Presenta: Jhamil Peña Cárdenas" | Hola, somos el Grupo 5 de Programación Concurrente y Distribuida. Les presentamos SIRCP, un sistema para anticipar el riesgo en las compras públicas del Estado. |
| 0:12–0:40 | 0:12 | 2.76 M procedimientos; 100 puntos con 21 en naranja (20.6 %); pregunta de impacto social palabra por palabra | El Estado publica sus contrataciones en los datos abiertos del OECE: dos millones setecientos sesenta mil procedimientos. Uno de cada cinco termina cancelado o desierto. Nuestra pregunta de impacto social es: ¿qué procedimientos tienen alto riesgo de terminar así, para que las entidades y los órganos de control actúen antes de que se pierda tiempo y dinero público? |
| 0:40–1:10 | 0:40 | Pipeline: productor, canal jobs, workers, canal resultados, agregador único, `etiquetas_procesos.csv`; cifras 5,145,770 ítems en 1.96 s y 2,461,327 procedimientos | Primero limpiamos los datos con un pipeline concurrente en Go. Un productor lee los ítems en lotes de cuatro mil noventa y seis filas y los reparte por un canal entre varios workers. Un único agregador reúne los resultados sin mutex, porque es el único que escribe. Procesamos cinco coma uno millones de ítems en menos de dos segundos y etiquetamos casi dos millones y medio de procedimientos. |
| 1:10–1:32 | 1:10 | Variables descartadas (montos, presupuesto, postores); años 2018–2023 entrenamiento, 2024 validación, 2025 prueba; 540 749 filas, 13 037 dimensiones, 74.1 % de sensibilidad | Para el modelo quitamos las variables que revelan la respuesta, como los montos o el número de postores. Usamos la entidad y las palabras de cada proceso. Entrenamos con 2018 a 2023, validamos con 2024 y probamos con 2025, donde detecta el setenta y cuatro por ciento de los procedimientos riesgosos. |
| 1:32–1:58 | 1:32 | Diagrama de arquitectura que crece: navegador, nginx, API, MongoDB, Redis, coordinador y 4 workers dentro de Docker Compose | La solución corre en Docker Compose con nueve contenedores. El navegador entra por nginx, que sirve la aplicación React y reenvía las llamadas a la API en Go. La API guarda las predicciones en MongoDB, usa Redis como caché y encarga los entrenamientos al coordinador, que trabaja con cuatro workers por TCP. Lucero les explica el entrenamiento. |

## Bloque 2: Lucero (1:58–3:52)

Entrenamiento paralelo con goroutines y clúster TCP.

| Video | En su grabación | En pantalla | Texto que lee |
|---|---|---|---|
| 1:58–2:33 | 0:00 | Patrón parameter server: coordinador, 3 workers, fragmentos, pasos 1 a 4, barrera; "sin condiciones de carrera". Rótulo "Presenta: Lucero Manchay Paredes" | Hola, soy Lucero. El entrenamiento usa paralelismo de datos con el patrón parameter server. El coordinador es el único dueño de los pesos. En cada paso envía a cada goroutine una copia de los pesos y un rango de filas. Cada worker calcula su gradiente parcial. El coordinador espera a todos en una barrera, suma los parciales en orden fijo y actualiza los pesos. Como solo él escribe, no hay condiciones de carrera y el resultado es reproducible. |
| 2:33–2:57 | 0:35 | Barras de tiempo con 1, 2, 4, 8 y 16 workers (20.08 s a 3.24 s), 6.19×, eficiencia 96 % → 39 % | Con los datos reales, dieciséis CPUs y cien épocas, pasamos de veinte segundos con un worker a tres coma dos segundos con dieciséis: seis veces más rápido. La pérdida y el AUC no cambian. La eficiencia baja porque la memoria y la barrera de cada paso pasan a ser el límite. |
| 2:57–3:25 | 0:59 | Topología con coordinador y 4 workers de 2 goroutines; diagrama de mensajes REGISTER, REGISTER_ACK, TRAIN, GRADIENT_RESULT; en naranja HEARTBEAT y JOB_START | En la PC4 cada goroutine pasó a ser un nodo. El coordinador escucha por TCP en el puerto nueve mil. Cada worker se registra con REGISTER; por cada mini-lote recibe TRAIN con los pesos y su rango, y responde con GRADIENT_RESULT. En el TB2 el coordinador funciona como servicio: mantiene a los workers con HEARTBEAT y reinicia cada trabajo con JOB_START. |
| 3:25–3:52 | 1:27 | Barras 160.7, 191.9 y 295.8 ms (1.00×, 0.84×, 0.54×); causas; diferencia máxima 4.2 × 10⁻¹⁵ | Fuimos honestos con el benchmark: en una sola computadora, con uno, dos y cuatro workers, el clúster no aceleró. Pasó de ciento sesenta a casi trescientos milisegundos. Cada mensaje TRAIN lleva los trece mil pesos serializados y todos los contenedores comparten la misma máquina. Aun así, los modelos son equivalentes. José les muestra la API. |

## Bloque 3: José (3:52–5:47)

API concentradora, demostración de punta a punta y cierre.

| Video | En su grabación | En pantalla | Texto que lee |
|---|---|---|---|
| 3:52–4:26 | 0:00 | Capas de la API (CORS y CSP, límite de inicio de sesión, JWT y roles, REST y Swagger); WebSocket; MongoDB y Redis; p95 0.23 ms. Rótulo "Presenta: José Mayhua Hinostroza" | Hola, soy José. La API concentradora está escrita en Go con la biblioteca estándar. Usa JWT con dos roles: analista y administrador. Aplicamos CORS con lista blanca, una CSP restrictiva y un límite de cinco intentos de inicio de sesión por minuto. Los eventos en tiempo real viajan por WebSocket. MongoDB guarda las predicciones y Redis las cachea. La latencia p95 es de 0.23 milisegundos, muy por debajo de los cien exigidos. |
| 4:26–4:33 | 0:34 | Demo 01: inicio de sesión | Ahora, la demostración en vivo. Ingresamos como analista. |
| 4:33–4:39 | 0:41 | Demo 02: panel de control | El panel resume las predicciones guardadas en MongoDB. |
| 4:39–4:45 | 0:47 | Demo 03: nueva predicción | Evaluamos un procedimiento: probabilidad, umbral y nivel de riesgo. |
| 4:45–4:50 | 0:53 | Demo 04: consulta por ID | Y lo consultamos por su identificador. |
| 4:50–4:56 | 0:58 | Demo 05: el analista no entra a `/cluster` | El analista no puede abrir la administración del clúster. |
| 4:56–5:07 | 1:04 | Demo 06: el administrador lanza 5 épocas | Como administrador, lanzamos un entrenamiento de cinco épocas y vemos el progreso en vivo por WebSocket. |
| 5:07–5:12 | 1:15 | Demo 07: resultados | Los resultados muestran el AUC y las matrices de confusión. |
| 5:12–5:19 | 1:20 | Demo 08: clúster | El clúster muestra los cuatro workers, sus métricas y los logs. |
| 5:19–5:27 | 1:27 | Demo 09: tema oscuro | La interfaz también tiene tema oscuro. |
| 5:27–5:33 | 1:35 | Demo 10: Swagger | Y la API está documentada con Swagger. |
| 5:33–5:47 | 1:41 | Respuesta: "De cada 100 procedimientos que terminarían cancelados o desiertos, SIRCP alerta 74 antes de convocarlos"; nombres de los tres integrantes | Respondiendo a nuestra pregunta: de cada cien procedimientos que terminarían cancelados o desiertos, SIRCP alerta setenta y cuatro antes de convocarlos. Así el Estado puede actuar a tiempo. Gracias. |

## Cómo grabar la voz

1. Reproduzca el video sin voz en una pantalla y grabe en una habitación
   silenciosa, a unos 20 cm del micrófono. Una grabación por integrante.
2. Empiece a grabar cuando el video llegue al inicio de su bloque y lea cada
   línea cuando el video llegue a su tiempo. Si termina antes, guarde silencio
   hasta la siguiente línea.
3. Recorte el inicio para que la grabación empiece justo en el inicio del
   bloque. Debe durar como máximo lo indicado en la tabla del principio
   (118 s, 114 s y 115 s). Si dura un poco menos, no hay problema.
4. Exporte en WAV, mono o estéreo, 48 kHz, con estos nombres en
   `~/Videos/SIRCP_TB2/`:
   - `voz_jhamil.wav` (empieza en 0:00 del video)
   - `voz_lucero.wav` (empieza en 1:58 = 118 s)
   - `voz_jose.wav` (empieza en 3:52 = 232 s)

En Audacity: Archivo > Exportar > Exportar como WAV.

## Mezclar las voces con el video

Desde `~/Videos/SIRCP_TB2/`:

```sh
ffmpeg -y -i SIRCP_TB2_video_sin_voz.mp4 \
  -i voz_jhamil.wav -i voz_lucero.wav -i voz_jose.wav \
  -filter_complex "[1:a]aresample=48000,adelay=0:all=1[a1];\
[2:a]aresample=48000,adelay=118000:all=1[a2];\
[3:a]aresample=48000,adelay=232000:all=1[a3];\
[a1][a2][a3]amix=inputs=3:duration=longest:normalize=0,\
loudnorm=I=-16:TP=-1.5:LRA=11,apad[a]" \
  -map 0:v -map "[a]" -c:v copy -c:a aac -b:a 192k -ar 48000 -t 347 \
  SIRCP_TB2_video_final.mp4
```

- `adelay` coloca cada voz en el segundo donde empieza su bloque (en milisegundos).
- `normalize=0` evita que `amix` baje el volumen de cada voz a un tercio.
- `loudnorm` deja el volumen a -16 LUFS, adecuado para reproducir en clase.
- `-c:v copy` no vuelve a codificar la imagen, así que la mezcla tarda pocos
  segundos. `-t 347` mantiene la duración del video (5:47).

Compruebe el resultado:

```sh
ffprobe -v error -show_entries format=duration:stream=codec_type \
  -of compact SIRCP_TB2_video_final.mp4
# stream|codec_type=video, stream|codec_type=audio, format|duration=347.0...
```

Si un integrante graba de nuevo, solo vuelva a ejecutar el comando de mezcla.
