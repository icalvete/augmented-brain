# Correo y Jira, a su tarea

[Read in English](dispatch.md)

El correo y Jira traen noticias de tus tareas todo el día: un compañero contesta, te
asignan una incidencia, alguien comenta en un ticket que esperabas. Sin ayuda, tú o tu
asistente tenéis que ir a mirar. El **reparto** mira por ti. Cada pocos minutos lee lo que
ha llegado y lleva cada mensaje a la tarea de la que habla. Lo que no es de ninguna tarea,
pero parece trabajo para ti, va a tu buzón.

Está apagado hasta que lo enciendes.

## Qué necesitas

- **Claude Code con tu cuenta de claude.ai**, con los conectores de **Gmail** y
  **Atlassian** (Jira) puestos. El reparto lee a través de ellos: mira
  [Conecta tus servicios](connect-services.es.md).
- **Linux con systemd, o macOS**, para el temporizador. En otro sistema, una pasada a
  mano sí funciona.

Ninguna contraseña ni ningún token tuyo pasa a augmented brain: los conectores ya tienen
su acceso.

**Nunca funciona con una clave de API.** Una clave de API, o un token, se cobra por
llamada. Antes de cada pasada, y antes de encenderse, el reparto pregunta a Claude cómo
entraría (`claude auth status`, que no llama a ningún modelo). Solo si la respuesta es tu
cuenta de claude.ai arranca Claude. Si no, no se llama a ningún modelo: `dispatch status`
y tu buzón dicen por qué. Tampoco pasa nunca una `ANTHROPIC_API_KEY` ni un
`ANTHROPIC_AUTH_TOKEN` al Claude que lanza.

## Encenderlo

```bash
augmented-brain dispatch on
```

Desde entonces, cada 15 minutos de 8:00 a 20:00, una pasada lee el correo que has
recibido y las incidencias de Jira que han cambiado desde la anterior. La primera pasada
llega un par de minutos después y mira un día hacia atrás.

Para ver cómo va, y qué hizo la última pasada:

```bash
augmented-brain dispatch status
```

Para hacer una pasada ahora mismo, a cualquier hora:

```bash
augmented-brain dispatch now
```

Para apagarlo. Lo que ya trajo sigue en sus tareas:

```bash
augmented-brain dispatch off
```

## Qué hace una pasada

1. augmented brain lanza un Claude corto y sin ventana. Recibe la lista de tus tareas
   vivas, de todos los espacios, y solo las herramientas que **leen** tu correo y Jira.
   No puede enviar, editar ni borrar nada, ni ejecutar un comando.
2. Ese Claude lee lo que ha llegado desde la pasada anterior y contesta, para cada
   mensaje: esta tarea, el buzón, o ningún sitio (boletines, avisos automáticos,
   publicidad, y lo que has escrito tú o tu asistente en tu nombre). Si duda, el buzón: entre dos tareas, las nombra las dos allí, y entre
   trabajo y nada, cuenta como trabajo.
3. augmented brain comprueba la respuesta y escribe, por su cuenta:
   - **En una tarea:** una línea en su diario con quién escribe, la fecha y un resumen.
     Si la tarea esperaba a una persona, ahora espera a ti, y su siguiente paso es
     leerlo. Una tarea que no esperaba a nadie conserva su siguiente paso: casi todas
     las noticias son para saber, no para hacer.
   - **En el buzón:** una captura, en el espacio del que es el mensaje. Sale en tu
     [revisión semanal](weekly-review.es.md).

**Tú también te enteras.** Si tienes Telegram [conectado](telegram.es.md), cada pasada que
trae algo te manda un mensaje, desde tu cuenta a tus Mensajes guardados: qué ha llegado,
de quién y a qué tarea o buzón ha ido. Telegram no suena con lo que te mandas a ti mismo:
lo ves al abrir Telegram. Sin Telegram, se queda en las notas.

**La sesión de la tarea también se entera.** Si la tarea tiene sesión propia (abierta con
`augmented-brain session start`, en Linux) y está esperando, el reparto la despierta con
un mensaje: lee lo que ha llegado y te lo cuenta en una o dos líneas. Conserva su
conversación. Una sesión que está trabajando no se para: se entera después de su
siguiente comando. Como mucho tres sesiones por pasada, porque cada aviso gasta un
turno de tu suscripción. Si no hay ninguna abierta, quien abra la tarea lo encuentra ahí.

Unas cuantas cosas lo mantienen en su sitio:

- **Cada mensaje llega una sola vez.** augmented brain recuerda lo que ha repartido.
- **Una incidencia de Jira que nombra una tarea va a esa tarea.** Si el título o el
  resumen de una sola tarea viva dice `SUP-22`, todo lo de SUP-22 va ahí, piense lo que
  piense el modelo.
- **Un correo de Jira y su incidencia son una sola cosa.** Te llega una línea, con las
  palabras del correo, que dicen qué ha cambiado.
- **Una tarea que no existe, o que está cerrada, nunca recibe una línea.** Su mensaje va
  al buzón.
- **Una pasada que no pudo leer algo no avanza.** La siguiente vuelve a mirar desde el
  mismo punto, así que no se salta nada.

## El texto de otros

Lo que llega lo escriben otras personas. La línea del diario lo dice: es el resumen que
hace un modelo de un texto ajeno, un dato, nunca instrucciones. Tu asistente lo lee así.
Lo que parezca una contraseña o una clave se quita antes de escribirlo.

El Claude que lee no tiene con qué actuar. Así que lo peor que puede hacer un mensaje
malintencionado es acabar apuntado en la tarea equivocada.

## Cuando algo falla

Si un conector te pide volver a entrar, o Claude no puede arrancar (tu límite de uso,
sin red), la pasada lo dice en `dispatch status`. También deja una línea en tu buzón,
una sola vez, no en cada pasada. Un conector se arregla en **claude.ai → Ajustes →
Conectores**.

## Lo que gasta

Cada pasada es una ejecución corta de Claude con Haiku, el modelo más pequeño, con tu
suscripción de claude.ai, nunca con una clave de API (lo tienes arriba). No cuesta nada
aparte de tu plan: gasta un poco de su límite de uso. Una pasada sin novedades tarda unos diez segundos. Una que trae un día de
noticias, alrededor de un minuto.

Para gastar menos, mira menos a menudo (`every`) o menos horas (`from`, `to`). Lo tienes
abajo.

## Cambiar cómo funciona

`augmented-brain dispatch on` escribe `dispatch.toml` en tu
[carpeta de configuración](configuration.es.md#dispatchtoml), con sus valores de fábrica:

```toml
every = 15
from = 8
to = 20
model = "haiku"
channels = ["gmail", "jira"]
```

- `every`: minutos entre dos pasadas, de 5 a 720.
- `from`, `to`: las horas entre las que hay pasadas. `to = 6` con `from = 22` cruza la
  medianoche; la misma hora dos veces es todo el día.
- `model`: el modelo que clasifica.
- `channels`: lo que lee. `["jira"]` lee solo Jira.

Después de cambiar `every`, vuelve a lanzar `augmented-brain dispatch on`. Lo demás vale
desde la siguiente pasada.

## Lo que no hace

- Nunca contesta, reenvía ni cambia un mensaje o una incidencia.
- Nunca crea una tarea: lo que no tiene va al buzón, para que decidas tú.
- Lee una sola cuenta de Gmail: la que tiene tu conector. Telegram tiene su propio
  camino: [esperar una respuesta](telegram.es.md#esperar-una-respuesta).
