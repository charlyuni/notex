# Flujo del curso UPM

Este fork incluye un manifiesto inicial para el curso **Inteligencia Artificial, Competencia y Regulación (edición 3)** de UPM En Abierto.

## Qué está automatizado

- Los tres vídeos públicos del Módulo 1 están registrados en `courses/upm-ia-competencia-regulacion-ed3.json`.
- Notex puede extraer sus subtítulos mediante `yt-dlp` al añadir sus URLs como fuentes.
- La transformación `podcast` está preparada para producir un episodio educativo en español, con dos voces de guion y pausas de repaso.
- En macOS, `tools/render_podcast_macos.py` convierte un guion `PRESENTADOR`/`EXPERTO` en un archivo `.m4a` usando voces locales, sin enviar el contenido a un servicio externo.
- Cada módulo puede generar también una guía de estudio, un glosario y un cuestionario.

## Límite de Moodle

La página de Moodle y sus recursos internos requieren la sesión del estudiante. El servidor de Notex no debe recibir credenciales ni cookies de Moodle. Por eso el flujo separa:

1. recursos públicos, como los vídeos de YouTube;
2. materiales privados, que se exportan manualmente desde Moodle y se suben como PDF, HTML, texto o audio.

Así evitamos almacenar secretos de la cuenta y mantenemos el control sobre los materiales del curso.

## Flujo previsto

1. Crear un cuaderno para el curso.
2. Añadir las fuentes de un módulo.
3. Generar el podcast en español.
4. Generar preguntas de repaso.
5. Escuchar el episodio y responder las preguntas.
6. Desbloquear el siguiente módulo solo cuando el anterior esté comprendido.

## Estado actual y siguiente iteración

El importador de manifiestos ya está disponible mediante la opción
`-course-manifest`. La siguiente pieza será la generación de audio, comenzando por
una salida local configurable para no depender de una API de pago. El primer
episodio de prueba del Módulo 1 se generó en `data/podcasts/`, una carpeta local
excluida del repositorio.
