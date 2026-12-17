# Una sesión por tarea

[Read in English](task-sessions.md)

Cada tarea puede tener una sesión de Claude propia, en su propia carpeta. La pides con
palabras normales, y en menos de un minuto sale en claude.ai y Claude Desktop, ya leyendo
su tarea. Con varias, trabajas en varias tareas a la vez, desde el ordenador o desde el
móvil, sin que ninguna pise a otra.

## Dónde funciona

| Comando | Linux | macOS | Windows |
|---|---|---|---|
| `session start`, `stop`, `list` | sí | todavía no | sí |
| `session restart` | sí | sí | solo la sesión de una tarea |
| `watch pr`, `clean` | sí | sí | sí |

En macOS `session start` dice que no está disponible, y no crea nada. En Windows, una
sesión que paró el límite de uso de Claude no se despierta sola cuando vuelve el límite:
`session start` con su tarea la trae de vuelta.

## Abre una sesión para una tarea

Pídeselo a la sesión en la que estás: «ábreme una sesión para la tarea de la web». Toda
sesión en Linux y Windows sabe hacerlo, en el ordenador o [desde otro](remote.es.md), porque el
inicio de cada sesión se lo cuenta. Lanza

```bash
augmented-brain session start task-new-website
```

y sale en claude.ai y Claude Desktop una sesión nueva, con el nombre de la tarea. Empieza
sola: lee su tarea, te dice en dos o tres líneas cómo está y se pone con el siguiente
paso. Solo oye lo que es de su tarea: las fechas de esa tarea, no el resto de avisos del
espacio, la revisión semanal ni las sesiones por recuperar, que salen en tus otras
sesiones. Cuando para (la tarea cerrada o aparcada, o esperándote), avisa en una línea a
la sesión que la pidió. Con `--model sonnet` (o cualquier modelo que acepte `claude
--model`) arranca con ese modelo en vez del de Claude por defecto.

El comando espera la primera respuesta de la sesión, hasta un minuto. Una sesión que no
puede trabajar no se queda abierta: si Claude Code no tiene la sesión iniciada, no se
abre nada, y si la primera respuesta es un error (el login caducó, el servicio está
saturado), la sesión se cierra. En los dos casos el comando dice qué hacer, como `claude
auth login`.

La sesión nueva no recibe todo lo que tiene tu terminal. Claude arranca sus sesiones
desde un programa en segundo plano, que guarda las variables con las que arrancó para
todas las sesiones posteriores, de cualquier tarea y espacio. Así que solo recibe lo que
una sesión necesita para trabajar: tu carpeta personal y tu usuario, `PATH`, el idioma,
las variables del escritorio y del agente de ssh, los proxies y los ajustes del propio
Claude (`CLAUDE_*`, `ANTHROPIC_*`). Un token que exportaste en una terminal, como
`GH_TOKEN` o `AWS_*`, se queda en esa terminal: una herramienta de la sesión usa su propio
login (`gh auth login`, un perfil de AWS).

## En qué carpeta se abre

La carpeta es la del primer repositorio de la tarea que encuentra en las carpetas de
trabajo del espacio. `--folder` da otra, siempre que esté dentro de las carpetas de
trabajo del espacio: una sesión fuera no encontraría su tarea. Una tarea que no nombra
ningún repositorio se abre en la primera carpeta de trabajo del espacio.

```bash
augmented-brain session start task-new-website --folder ~/projects/website
```

Dos reglas la mantienen segura:

- **Claude tiene que confiar en esa carpeta.** Un repositorio tiene que ser de confianza
  él mismo, para que sus ajustes y hooks nunca se ejecuten sin preguntar: que confíe en
  una carpeta de arriba no basta. Una carpeta que no es un repositorio es de confianza si
  lo es una carpeta de arriba, como hace el propio Claude. Si Claude aún no confía en
  ella, el comando dice qué hacer: en el ordenador (o por
  `ssh`), entra en la carpeta, lanza `claude`, acepta la pregunta y ciérralo con `/exit`.
  Luego pídelo otra vez. Para un worktree, la carpeta que nombra es su repositorio
  principal (también uno bare): Claude guarda allí la respuesta, así que decir que sí
  una vez vale para todos sus worktrees, también los que vengan.
- **Una tarea por carpeta.** Dos tareas en una carpeta se pisarían los cambios, así que
  una carpeta que ya usa la sesión de otra tarea se rechaza. Dale otra con `--folder`,
  como un worktree (abajo).

## Worktrees, para un repositorio bare

Un **worktree** es una segunda copia de trabajo de un repositorio git: otra carpeta, en
otra rama, con la misma historia. Un **repositorio bare** es uno con historia pero sin
copia de trabajo: hay quien guarda así cada proyecto y hace un worktree para cada
trabajo.

Cuando el repositorio de la tarea es bare, `session start` le hace a la tarea un worktree
propio a su lado: `site-new-website` para la tarea `task-new-website` de `site`, en una
rama nueva con el nombre de la tarea, desde la rama por defecto de origin. Antes la
trae, así que la rama empieza con el código de ahora; si no llega a origin, empieza con
lo último que este ordenador sabía, y lo dice. Si una sesión anterior de la tarea dejó
su rama, el worktree coge esa rama tal como estaba. Así dos tareas de un repositorio
nunca comparten carpeta. Si se pide otra vez, usa el mismo worktree.
Claude guarda la confianza de un worktree con su repositorio principal: basta con
confiar en uno de los dos.

El worktree se va solo cuando no se pierde nada: con `session stop`, al cerrar la tarea
o, si la sesión terminó de otra forma (un reinicio, cerrarla desde Claude Desktop), en el
próximo `session start`. Uno con cambios sin commitear, commits sin subir o ficheros que
git ignora y ninguna compilación rehace (un `.env`, una clave) se queda, y
`augmented-brain doctor` lo nombra.

Un worktree que quitas a mano no necesita nada más: cada inicio de sesión borra los
apuntes de carpetas que ya no están, y los cerrojos viejos de sesiones que acabaron.

## Verlas y cerrarlas

```bash
augmented-brain session list
```

lista las sesiones de tarea abiertas en este ordenador: la tarea, si corre y su carpeta.

- **retirada**: Claude la paró, como hace con todas al reiniciarse su servicio en
  segundo plano. La sesión de una tarea queda fijada en `claude agents`, así que Claude
  ya no la para por llevar horas sin uso. claude.ai enseña una retirada como
  desconectada. `session start` con su tarea la trae de vuelta, con toda su
  conversación. Si la tarea está aparcada o cerrada, la línea dice que su cierre no
  terminó, y da el `session stop` que lo termina.
- **fallida**: su última respuesta fue un error, como un login caducado. La línea dice
  qué hacer.
- **en espera**: la paró el límite de uso de Claude. La línea dice a qué hora vuelve el
  límite. Con el acceso remoto instalado (`augmented-brain remote install`), la sesión
  se despierta entonces, sola, y sigue con su tarea; te avisa cuando empieza la espera
  y cuando las sesiones han vuelto. Sin él, escríbele cuando vuelva el límite.
- **parada, esperando una respuesta que solo enseña su terminal**: algo ha hecho una
  pregunta en la terminal de la sesión, y Claude Desktop y claude.ai solo dicen que te
  espera en tu ordenador. La línea da el `claude attach` que la abre allí. Mira
  [Cuando un programa hace una pregunta](#cuando-un-programa-hace-una-pregunta).

```bash
augmented-brain session stop task-new-website
```

cierra la sesión y la quita de las listas de Claude Desktop y claude.ai, con su
worktree. La app de Claude del móvil puede seguir enseñándola, desconectada, hasta que la
archives allí. Cerrar la
tarea hace lo mismo, cuando la sesión termina su respuesta. Aparcarla o mandarla a
algún día, también, pero deja sus worktrees: la tarea sigue más adelante, y
`session start` le abre una sesión nueva y la devuelve a la fase que tenía, para que
aparcarla otra vez cierre también esa sesión. Pasarla a validación deja la sesión viva: la
prueba se hace ahí contigo, y si falla la tarea vuelve a ejecución en la misma
conversación. Una sesión también termina al reiniciar el
ordenador, y no vuelve sola: pídela otra vez.

**Archivar en Claude Desktop no cierra una sesión.** Claude la guarda en su lista, y
puede volver a levantarla la próxima vez que arranque, como hace con cada sesión que
paró por falta de uso. Ciérrala con `session stop`, aparca su tarea o ejecuta `clean`.

**Cuando Claude Code se actualiza**, Claude Desktop puede enseñar una sesión dos veces
durante un rato, una de ellas desconectada (a veces bajo «No folder»). Es la misma
sesión: claude.ai la enseña una vez, y Claude no da forma de quitar la línea de más
desde este ordenador.

## Reinicia una sesión tras actualizar

Tras `augmented-brain update`, las sesiones abiertas siguen con el programa con el que
empezaron.

```bash
augmented-brain session restart task-new-website
augmented-brain session restart --old
```

El primero reinicia una sesión, con la misma conversación; `--old` pone al día todas las
que están quietas y siguen con una versión anterior sin reiniciarlas (solo arranca otra
vez su augmented brain), y `update` lo lanza solo. La sesión de una tarea sigue con su
augmented brain anterior, que funciona, y sale nombrada con el comando que la reinicia. Una
sesión que está respondiendo nunca se corta. Funciona en Linux y macOS; en Windows solo con la sesión
propia de una tarea: cualquier otra, ciérrala y ábrela otra vez tú. Los detalles, en
[`session restart`](commands.es.md#augmented-brain-session-restart).

## Esperar a una pull request

Una sesión que abrió una pull request no se queda esperando sus checks. Deja esto en
marcha en segundo plano, con su tarea:

```bash
augmented-brain watch pr 104 --task task-new-website
```

Cuando los checks pasan o fallan, la pull request se mezcla o se cierra, o choca con su
rama base, apunta el resultado en la tarea, para que tus otras sesiones se enteren
aunque esta ya no esté, y la sesión te avisa en el acto. Nunca espera para siempre: 3
horas como mucho. Necesita `gh`, el comando de GitHub, con tu login. Todas las opciones,
en [`watch pr`](commands.es.md#augmented-brain-watch-pr).

## Cuando un programa hace una pregunta

Una sesión usa otros programas a través de servidores MCP (un conector, como uno para
las herramientas de tu empresa). Algunos te piden que confirmes antes de hacer algo:
«¿Escribo este registro?». Claude Code enseña esa pregunta solo en la terminal de la
sesión. La sesión de una tarea corre en segundo plano, sin nadie en su terminal, y
Claude Desktop y claude.ai solo dicen que te espera en tu ordenador, sin la pregunta. La
sesión se quedaría parada ahí.

Por eso, en la sesión de una tarea, augmented brain contesta que no en el acto, guarda la
pregunta y la sesión sigue. Después:

1. La sesión te hace la pregunta en el chat, con las palabras del programa y dos
   botones, **Aprobar** y **Rechazar**, y te manda una notificación. Claude Desktop y
   claude.ai enseñan las dos cosas, también en el móvil.
2. Pulsas uno. Si aprobaste, la sesión vuelve a hacer lo mismo, y esta vez augmented
   brain le contesta al programa que sí.

También puedes contestar en la página **Hoy** del panel, con **Aceptar** o **Rechazar**
(mira [El panel](panel.es.md)): la pregunta espera allí también, por si los botones no
te llegaron o los omitiste. Entonces la sesión se entera en unos segundos.

Solo vale un botón: un sí escrito a la sesión no vale. Los botones valen solo bajo las
palabras del programa: si la sesión redacta la pregunta a su manera, augmented brain la
para antes de que la veas. Si la sesión repite la llamada antes de que contestes,
augmented brain vuelve a decir que no y la sesión te lo vuelve a preguntar.

Tu sí vale una vez, para la misma llamada en la que se hizo la pregunta (la misma
herramienta, los mismos argumentos) en esa tarea, y solo durante dos horas. El programa
puede redactar su pregunta algo distinta al repetirla; si la sesión cambia lo que envía,
tu sí no vale. La sesión no puede contestar por ti: Claude Code no tiene en cuenta una
respuesta que la sesión rellene ella misma, el panel queda fuera de su alcance, y el
fichero que guarda las respuestas es de los que protege el [guardia](guard.es.md).

Una pregunta que pide algo más que un sí, como un campo que rellenar o una página que
abrir, se queda en la terminal, como antes. Entonces `session list` dice que la sesión
está parada y da el `claude attach` que la abre allí; en Linux, con el acceso remoto
instalado (`augmented-brain remote install`), además te avisa en la siguiente respuesta de
cualquier sesión. Así te enteras también de una sesión parada en un permiso.

Tus otras sesiones, las que tienes delante, siguen con la pregunta en su terminal, como
la enseña Claude Code.

## Limpia lo que queda

Claude Code hace worktrees y carpetas temporales propias, y deja algunas atrás; y las
sesiones cuya tarea ya no sigue, o que empezó otro y se archivaron, se quedan en sus
listas.

```bash
augmented-brain clean
```

enseña lo que queda de sesiones que ya terminaron, y lo quita solo si dices que sí:
nunca un worktree con trabajo propio, que solo nombra. Por una sesión que no abrió
ninguna tarea pregunta una a una. `doctor` y la revisión semanal avisan cuando hay algo
que limpiar. Los detalles, en [`clean`](commands.es.md#augmented-brain-clean).
