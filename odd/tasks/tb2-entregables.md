# TB2 deliverables: UI polish, evidence screenshots, report, video

Objective: close every TB2 deliverable from the statement (~/Downloads/A_enunciado_CC65-TB2-1ACC0065_202620.pdf) before 2026-11-29 23:30.
Branch: `feature/tb2-entregables` from `develop`. Delivery: merge to develop and main on user request. Runners: `npm run build` + `npm run lint` in `frontend/`.

## Specs

- S1 (user): "mejora la interfaz con iconografía, distribución, logo y demás" — product logo (SVG, favicon), consistent icon system, cleaner layout and spacing; keep the color-coding rules of `docs/arquitectura_frontend_tb2.md`.
- S2 (statement): "Video de presentación de la solución, puntos importantes de su construcción y su funcionamiento (end to end), realizado en un máximo de 6 minutos donde participen todos los integrantes". User: "puede usar el skill o instalar hyperframes, para hacer el video, demostrando el funcionamiento de todo".
- S3 (statement): TB2 report in Word named `1ACC0065_TB2_202620_Informe_UXXXXXXXX` per student (U201714492, U202216120, U202218044), structure a) Carátula … j) Anexos; contains entregables 3 and 4 with corrections; TB2 points: "Desarrollo FrontEnd Web (Diseño adecuado a UX para usuario final)", "Integrar el frontend con el API concentradora (configuración de políticas de seguridad de API)", "Evaluación experimental (datos de prueba, evidencia de pruebas de funcionalidad, responde a preguntas que atiende el impacto social)", "Documentación y Presentación Final".
- S4 (statement): evidence screenshots of the running system ("Incluir las imágenes y demás recursos utilizados para la elaboración de la solución y pruebas").
- S5 (statement): Kanban updated and participation report. Needs user: `gh auth refresh -s project` and participation percentages.

## Tasks

- T1 [S1] UI polish (logo, icons, layout). Route: delegated writer (parallel unit, surface `frontend/`). Done f4eb7c0; build+lint pass, checked visually in screenshots.
- T2 [S3] TB2 report docx from the PC4 report. Route: delegated writer (parallel unit, surface `docs/informe/`). Done 56884f3 + 5268edd (ABET SO4 section, 54 pages). Placeholders: video link, Kanban figure, participation %.
- T3 [S4] Screenshots of the deployed app with Playwright (system Chrome). Route: inline after T1. Done 4199020.
- T4 [S2] Video with HyperFrames: demo footage + slots for each member's narration. Route: delegated writer. Done: ~/Videos/SIRCP_TB2/SIRCP_TB2_video_sin_voz.mp4 (5:47, 1080p, check ok), script docs/video_tb2_guion.md; voices pending from members.
- T5 [S5] Kanban and participation. Route: user.

## Log

- L1 (2026-11-28, user): "Si dale, adaem bsuca todos lo entregamble y docmeuntos que flata, si es necesatio peude ysar el askill o intalaar, hyperframes, apra hacer le video, demsotrando el funcioando de todo, bsuca am inforaicon mejraoa la interfas zovncn iconografica, distrucion losgo  y de mas,"
- L2: statement says video max 6 minutes with all members; docs/despliegue_tb2.md guion said ~8 min, corrected.
- L3 (2026-11-28, user): "si, agrégala" (ABET Student Outcome 4 section in the report).
