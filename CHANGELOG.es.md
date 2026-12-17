# Registro de cambios

## Sin publicar

## 1.7.3

Publicada el 2026-12-17.

- **El reparto despierta la sesión de una tarea que se reinició, en vez de pararla.**
  Una sesión reiniciada (tras una actualización, por ejemplo) sigue en una conversación
  propia; al despertarla volvía con otro número, el reparto la tomaba por una copia y la
  tarea se quedaba sin sesión. Ahora se queda, como la sesión de la tarea.
- **Lo que escribes tú no es una novedad.** Una incidencia de Jira cuyo último cambio
  es tuyo, o de tu asistente en tu nombre, ya no te vuelve como algo que ha llegado.
- **`augmented-brain dispatch status` dice «a todas horas»** cuando el reparto funciona
  todo el día, en vez de «de 0 a 0 h».

## 1.7.2

Publicada el 2026-12-17.

- **El reparto ahora te dice lo que ha traído.** Una nota en una tarea que nadie lee no
  es un aviso. Con Telegram conectado, cada pasada que trae algo te manda un mensaje,
  desde tu cuenta a tus Mensajes guardados: qué ha llegado, de quién y a qué tarea o
  buzón ha ido.
- **La sesión de una tarea a la que llega algo se entera al momento.** Si estaba
  esperando, el reparto la despierta con un mensaje y te cuenta lo que ha llegado;
  antes solo lo veía cuando le volvías a escribir.
- **Una sesión que está trabajando se entera en su mismo turno de que su tarea ha
  cambiado.** Antes, una línea nueva en el diario de su tarea (lo que trae el reparto,
  la nota de otra sesión) solo le llegaba con tu siguiente mensaje; ahora le llega
  después de su siguiente comando. Y la tarea para la que se abrió una sesión cuenta
  como suya: cualquier cambio en ella es noticia.
- **`augmented-brain dispatch on` funciona a la primera.** En un ordenador donde el
  reparto no había pasado nunca, se negaba diciendo que Claude entraría con una clave de
  API: la carpeta donde comprueba la suscripción aún no existía. Ahora la crea antes.
  Cuando Claude Code no se puede arrancar (por ejemplo, mientras se actualiza solo), lo
  dice así, en vez de culpar a una clave de API.
- **Cuando el reparto duda, lo lleva al buzón.** Entre dos tareas, las nombra las dos en
  el buzón; entre trabajo y nada, cuenta como trabajo. Nada dudoso se descarta sin que
  lo veas.

## 1.7.1

Publicada el 2026-12-17.

- **Arreglado: tu clic en Aprobar se perdía en una sesión que empezó antes de la 1.7.0.**
  Una sesión sigue con el plugin con el que empezó. Tras actualizar, una sesión así te
  hacía la pregunta de un programa con los dos botones, pero no tenía con qué recoger tu
  clic, y el programa volvía a preguntar. Ahora una sesión pregunta con botones solo si
  su plugin puede recoger la respuesta; la que empezó antes te manda a la página Hoy del
  panel, como antes, y te dice que reiniciarla (`augmented-brain session restart`) trae
  los botones.

## 1.7.0

Publicada el 2026-12-17.

- **La pregunta de un programa en la sesión de una tarea se contesta ahora en el chat.**
  Cuando un programa que usa una sesión de fondo (un servidor MCP) te pide confirmar
  algo, la sesión te hace la pregunta con las palabras del programa y dos botones,
  **Aprobar** y **Rechazar**, que Claude Desktop y claude.ai sí enseñan, también en el
  móvil. Un clic la contesta; ya no hace falta abrir el panel. La página Hoy del panel
  sigue valiendo, por si los botones no te llegaron. Solo vale tu clic: una pregunta que
  la sesión redacte a su manera se para antes de que la veas, y el guardia deniega un
  comando que apunte la respuesta a mano. Mira
  [Cuando un programa hace una pregunta](docs/guide/task-sessions.es.md#cuando-un-programa-hace-una-pregunta).
- **En un Mac, `doctor` y `augmented-brain keychain` dicen ahora si el llavero está
  abierto.** Antes augmented brain no lo sabía en macOS. Si está cerrado, dan
  `security unlock-keychain; augmented-brain keychain`, que pide la contraseña en la
  terminal y después dice si se ha abierto. En un Mac las sesiones no lo preguntan antes
  de cada mensaje, porque con el llavero cerrado macOS enseñaría una ventana de
  contraseña cada vez.
- **Nuevo: el reparto lleva lo que llega por correo y Jira a su tarea.** Se enciende con
  `augmented-brain dispatch on`. Cada 15 minutos, de 8 a 20 h, un Claude corto que solo
  puede leer mira tu correo y Jira con tus conectores de claude.ai. Cada mensaje va al
  diario de la tarea de la que habla, o a tu buzón si ninguna lo cubre. Cada uno llega
  una sola vez, y nunca se envía ni se cambia nada. Solo funciona con tu suscripción de
  claude.ai, nunca con una clave de API. Está apagado hasta que lo enciendes;
  mira [Correo y Jira, a su tarea](docs/guide/dispatch.es.md).
- **Un llavero que se cierra mientras trabajas se avisa al momento, y la línea que lo
  abre dice si se ha abierto.** Si el programa del llavero se paraba y volvía cerrado,
  una sesión ya en marcha no lo sabía: los secretos salían como perdidos y nadie se
  enteraba en horas. Ahora cada sesión se entera antes de cada respuesta y tú lo ves en
  su ventana, también justo después de una orden que lee un secreto. La línea que lo
  abre acababa en silencio aun con una contraseña mala; ahora acaba con el comando nuevo
  `augmented-brain keychain`, que dice «abierto» o «sigue cerrado». Además, a las
  sesiones se les dice que nunca creen un llavero nuevo para salir de uno cerrado, que
  pierde todos los secretos que guarda.

## 1.6.2

Publicada el 2026-12-16.

- **Tu sí a la pregunta de un programa abre otra vez la llamada, la redacte como la
  redacte.** Hub redacta su pregunta algo distinta en cada llamada, aunque la sesión le
  mande exactamente lo mismo, así que el sí que dabas en el panel a menudo no coincidía
  con la llamada repetida, y la sesión volvía con otra pregunta. Ahora tu sí va atado a
  la llamada en la que se hizo la pregunta (la misma herramienta, los mismos argumentos):
  la sesión la repite y pasa. Si la sesión cambia lo que envía, tu sí no vale.

## 1.6.1

Publicada el 2026-12-16.

- **Una pregunta de un programa que se repite se vuelve a explicar.** Si la sesión de una
  tarea vuelve a intentar una pregunta que aún no has contestado en el panel (por
  ejemplo, después de decir que sí en el chat, que no vale), augmented brain vuelve a
  decir que no y ahora le dice a la sesión por qué, así que te recuerda que contestes en
  la página Hoy del panel. También le dice que no cambie lo que envía para esquivar la
  pregunta.

## 1.6.0

Publicada el 2026-12-14.

- **La sesión de una tarea ya no se para en la pregunta de un programa que nadie ve.**
  Cuando un programa que usa una sesión (un servidor MCP, como un conector) te pide que
  confirmes algo, Claude Code lo enseña solo en la terminal de la sesión, y Claude
  Desktop y claude.ai solo dicen que te espera en tu ordenador. En la sesión de una
  tarea, augmented brain ahora contesta que no en el acto y la sesión sigue; te cuenta en
  el chat qué se preguntó, y contestas en la página Hoy del panel, también desde el
  móvil. Si aceptas, la sesión lo vuelve a hacer y la respuesta es sí. Una sesión parada
  en una pregunta que no puede pasarte sale en `session list`, con el `claude attach` que
  la abre.

## 1.5.3

Publicada el 2026-12-11.

- **Arreglos de seguridad de Go 1.26.12 y golang.org/x/net 0.64.0.** Cinco fallos
  conocidos en `net/http`, `mime/multipart` y `x/net` (GO-2026-7037, 7039, 7049, 7051 y
  7052) a los que el programa podía llegar, sobre todo un gasto excesivo de CPU con una
  entrada preparada. Los programas se compilan ya con las versiones que los arreglan.
- **Claude ya no puede sacar la dirección del panel quitando una variable.**
  `augmented-brain panel` y `panel remote` le ocultaban la dirección a Claude solo por la
  variable `CLAUDECODE`, y con `env -u CLAUDECODE` la escribían. Ahora el guardia deniega
  quitar, cambiar o vaciar esa variable, y el panel mira también si entre los programas
  que lo arrancaron hay un proceso `claude`.
- **Una sesión que arranca un programa ya no acepta las listas del guardia.** Una sesión
  abierta con `augmented-brain session start` (o cualquier `claude --bg`) tomaba las
  listas cambiadas fuera del panel como las que habías visto: una sesión que las cambiaba
  y después arrancaba otra las dejaba aceptadas. Ahora solo las toma una sesión que abres tú.
- **Acepta las listas del guardia desde el móvil.** En la página Guardia puedes autorizar
  dispositivos de tu red de Tailscale (`remote_devices` en `guard.toml`). Desde uno de
  ellos, el panel remoto cambia y acepta las listas, como el panel de este ordenador: en
  Linux, en cada petición comprueba que la conexión es de Tailscale, qué dispositivo la
  mandó y que no es este ordenador. En otros sistemas, y desde cualquier otro
  dispositivo, la página solo enseña, como antes.
- **Aceptar las listas te pide marcar que has visto qué ha cambiado.** La página Guardia
  enseña lo que se ha añadido y quitado, y el botón necesita la casilla marcada.
- **`doctor` dice cómo aceptar las listas del guardia en un ordenador sin pantalla,** y
  recomienda Tailnet Lock cuando hay dispositivos que pueden cambiar el guardia desde el
  panel remoto.
- **Cerrar una tarea no deja su sesión apuntada cuando Claude tarda en terminarla.** El
  cierre espera ahora a que acabe el proceso de la sesión antes de quitarla de las
  listas de Claude. Si Claude se queda con la sesión (su worktree tiene cambios sin
  commitear), el registro se va igual y el log dice por qué, con las palabras de
  Claude. Una sesión que sigue en marcha se queda apuntada, y la próxima sesión que se
  abra lo vuelve a intentar.
- **`session list` ya no propone `session start` para una tarea aparcada o cerrada.**
  Dice que su cierre no terminó, y da el `session stop` que lo termina.
- **El ordenador principal avisa cuando otro cambió tu perfil o una regla compartida
  directamente.** Una versión anterior, o una sesión de Claude abierta antes de
  actualizar, no sabe del ordenador principal, y su cambio llega tal cual. Ahora el
  principal lo dice una vez, en su próxima sesión, y `augmented-brain doctor` enseña los
  del último mes, con el ordenador, la fecha y qué cambió. No se deshace nada solo.

## 1.5.1

Publicada el 2026-12-09.

- **En Windows, el guardia ya no toma `gcim` por `Get-CimInstance`.** El PowerShell de
  Windows no tiene ese alias: allí la palabra ejecuta el programa del PATH que se llame
  así, y el guardia lo dejaba pasar como una lectura. Ahora lo para.

## 1.5.0

Publicada el 2026-12-09.

- **Una tarea también puede tener una sesión propia en Windows.** `session start`,
  `session list` y `session stop` funcionan allí como en Linux: la sesión arranca en
  segundo plano en la carpeta de la tarea, sale en claude.ai y en Claude Desktop, y aparcar
  o cerrar la tarea la cierra. `session restart` nunca reinicia por error la sesión desde
  la que se lanza: si no puede saber cuál es, no reinicia ninguna y lo dice.
- **Restaurar las notas deja sus scripts ejecutables.** Una restauración, y `check`,
  cerraban las notas a los demás poniendo cada fichero en 0600, lo que quitaba el permiso
  de ejecución a los scripts; la copia siguiente lo guardaba como un cambio. Ahora los
  scripts quedan en 0700.
- **En Windows, `remote status` dice cuándo el acceso remoto aún no ha arrancado.**
  Arranca cuando entras en la pantalla del ordenador; ya no manda a un log que todavía no
  existe.
- **En Windows, el instalador también pregunta por ssh.** Lanzado con `ssh -t`, tomaba la
  sesión por nadie delante del teclado: no preguntaba nada, ni el idioma, y se paraba en
  Git. Ahora una sesión con terminal cuenta como una persona, igual que delante del
  propio ordenador.
- **Un llavero cerrado se dice, en vez de tomarse por secretos que faltan.** En un Linux
  sin escritorio el llavero está cerrado tras cada reinicio, y un llavero cerrado responde
  como si cada secreto no estuviera: el panel y `restore` decían que guardaras otra vez
  secretos que tenías, y Telegram salía como no conectado. Ahora cada sesión nueva de
  Claude, `doctor`, la página Secretos del panel, `restore` y `telegram check` dicen que
  el llavero está cerrado, con una línea que pide su contraseña sin enseñarla y lo abre.
- **Para un worktree en el que Claude aún no confía, `session start` nombra su repositorio
  principal.** Claude guarda allí la respuesta a su pregunta de confianza, así que decir
  que sí una vez vale para todos los worktrees del repositorio, también los que vengan. El
  guardia también pregunta antes de que el asistente escriba `~/.claude.json`, donde
  Claude guarda esas respuestas: el asistente no puede confiar en un repositorio por ti.
- **Un ordenador principal para tus notas compartidas.** El ordenador en el que
  `backup setup --shared` crea su repositorio es el principal; para notas compartidas
  conectadas antes, lanza `augmented-brain computer primary` en uno; la instalación en otro
  ordenador avisa si no hay ninguno. Solo ese cambia tu perfil y
  las reglas de todos los espacios. En los demás, ese cambio (de Claude, del panel, de
  `import` o a mano) no se hace: pasa a ser una propuesta, y el ordenador principal la
  enseña en su próxima sesión y en la página Copias del panel, para aplicarla o descartarla. Las lecciones, el
  conocimiento y los nombres de tus secretos siguen llegando desde cualquier ordenador.
  Sin principal, no cambia nada.
- **En Windows, Claude puede leer el sistema con PowerShell, y hacerse administrador de
  forma segura.** El guardia paraba cualquier comando de PowerShell. Ahora deja pasar los
  cmdlets que solo leen (`Get-ChildItem`, `Get-Content`, `Get-CimInstance`…) y para el
  resto, sobre todo lo que podría esconder un comando dentro de uno que lee (`$( )`,
  `{ }`, `[IO.File]::`, redirecciones). Con una excepción de root, `gsudo <comando>` te
  pregunta, y el comando que ejecuta también se mira; `runas`, `Start-Process -Verb
  RunAs`, la caché de gsudo y un shell elevado se paran. `augmented-brain doctor` avisa si
  gsudo guarda su elevación o si arrancaste desde un terminal abierto como administrador.
- **El instalador ofrece el acceso remoto, sin pasos a mano.** Di que sí y Claude se abre
  una o dos veces para las preguntas que solo contesta una persona (confiar en la carpeta,
  «Enable Remote Control?») y se cierra solo cuando aceptas; después se prepara el
  servicio con el nombre del ordenador. En Windows la pregunta ya no deja el servicio
  atascado.
- **Añadir un ordenador es ahora el instalador de siempre y unas respuestas.** Pregunta
  si es tu primer ordenador con augmented brain. Si no, te hace entrar en GitHub con un
  código, encuentra tus copias se llamen como se llamen, trae tus notas compartidas y tu
  perfil (sin entrevista) y pregunta espacio a espacio: traerlo, empezar uno nuevo o no
  tenerlo. También da al ordenador un nombre propio. Ni direcciones que escribir ni
  ficheros que tocar.
- **`augmented-brain backup setup --shared` ya no necesita dirección.** Encuentra en tu
  cuenta de GitHub el repositorio donde tus otros ordenadores guardan tus notas
  compartidas, se llame como se llame, o crea uno privado en el primer ordenador. Se
  acabó copiar direcciones a mano.
- **Cada ordenador puede tener un nombre propio: `augmented-brain computer name <nombre>`.**
  Dos ordenadores con el mismo nombre de sistema, como una máquina con Linux y Windows,
  llevaban los mismos nombres en sus copias y sus sesiones remotas. Ahora las copias
  nuevas y las sesiones remotas de cada uno llevan su propio nombre.

## 1.4.1

Publicada el 2026-12-07.

- **Una guía nueva: En un servidor sin escritorio.** Cómo montar a mano augmented brain
  en un servidor Linux al que nunca te sientas (una VPS, un ordenador siempre encendido):
  qué necesita root (un llavero, el linger, Tailscale), qué no, y un ejemplo completo de
  un servidor en el que trabajas desde Claude Desktop y el móvil, con qué hacer tras un
  reinicio.
- **Cerrar o aparcar una tarea cierra su sesión aunque estuviera ocupada.** Si la sesión
  seguía respondiendo, o esperando un permiso, durante los 30 minutos que espera el
  cierre, se quedaba abierta para siempre. Ahora el cierre queda apuntado, y la sesión
  se cierra cuando acaba una respuesta.
- **`session start` ya no duplica una sesión lanzada a mano.** Si Claude ya tiene una
  sesión de la tarea con el mismo nombre y en la misma carpeta (lanzada con `claude
  --bg`, o traída de otro ordenador), esa pasa a ser la sesión de la tarea y queda
  fijada, en vez de abrirse otra al lado.
- **`session start` sobre una tarea aparcada la retoma.** La tarea vuelve a la fase que
  tenía antes de aparcarla, así que aparcarla otra vez cierra su sesión. Antes la tarea
  seguía aparcada con una sesión abierta que nada cerraba.
- **Una sesión de tarea que Claude perdió vuelve con su conversación.** Si Claude ya no
  tiene la última sesión de la tarea pero su conversación sigue en el ordenador,
  `session start` la vuelve a abrir con esa conversación, en vez de una sesión nueva que
  no sabe nada de lo hecho.
- **Se quitan las fijadas de sesiones que Claude ya no tiene.** Una sesión de tarea cuyo
  proceso desaparecía dejaba su fijada; ahora abrir una sesión las quita.
- **Una guía nueva: En un servidor gestionado con Puppet.** El módulo
  icalvete/puppet-augmented_brain prepara un servidor Linux sin escritorio para una
  persona; la guía cuenta qué hace, qué te deja a ti (iniciar sesión, tus espacios, el
  llavero) y recorre un ejemplo completo de una VPS en la que trabajas desde el portátil.

## 1.4.0

Publicada el 2026-12-06.

- **Cada página del panel dice de qué ordenador es.** El nombre de la máquina está bajo
  el logo (en un móvil, bajo la barra de arriba) y al principio del título de la pestaña,
  así que un panel abierto por un túnel SSH o desde el móvil no se confunde con otro.
- **Claude y el panel ponen la importancia y el plazo de una tarea.** Di "esta es
  importante" o "esto tiene que estar el 27" y la tarea sube en la lista; el diario lo
  apunta. `task_new` y `task_update` aceptan `importance` y `due`, y el formulario de la
  tarea en el panel tiene los dos. Puede haber más de 3 tareas importantes, pero Claude
  te avisa, y la revisión semanal te pide elegir cuáles siguen siéndolo.
- **Tus notas compartidas, iguales en todos tus ordenadores.** `augmented-brain backup
  setup --shared <dirección>` da a las notas compartidas, tu perfil y los nombres de tus
  secretos un repositorio privado propio. Cada ordenador conserva sus espacios, y cada
  copia y cada sesión mantienen al día lo que comparten, nota a nota. La misma nota
  cambiada en dos ordenadores para la copia y se nombra, en lugar de pisar una a la otra.
  Mira Varios ordenadores en Copia de seguridad y restauración.
- **Por SSH, `augmented-brain panel` escribe también el comando del túnel.** Cuando el
  navegador no se abre (`--no-browser`, un ordenador sin pantalla) y estás conectado por
  SSH, escribe el comando `ssh -N -L …` que hay que lanzar en tu ordenador, con la
  dirección pública de la máquina si la tiene, para que la dirección que da se abra allí.

## 1.3.6

Publicada el 2026-12-03.

- **El asistente puede corregir un mensaje que ha mandado por Telegram.** La herramienta
  nueva `telegram_edit` cambia el texto de un mensaje que mandó tu cuenta, o el pie de una
  foto, en vez de borrarlo y mandar otro. Telegram lo enseña como editado. Solo tus
  propios mensajes, y solo mientras Telegram lo deja (48 horas, normalmente). A cualquiera
  que no seas tú, el asistente te enseña antes el texto nuevo y edita tras tu sí.

## 1.3.5

Publicada el 2026-12-02.

- **`telegram_photo` trae también gifs e imágenes mandadas como fichero.** Antes solo
  aceptaba fotos, así que un gif o un meme que llegaba como `[Document]` no se podía ver.
  Ahora un gif llega como cuatro fotogramas repartidos por él (sacados con ffmpeg cuando
  Telegram lo guarda como vídeo sin sonido; sin ffmpeg, su miniatura), y un JPEG, PNG o
  WebP mandado como fichero llega tal cual.

## 1.3.4

Publicada el 2026-11-30.

- **El asistente puede mirar una foto que ha llegado por Telegram.** `telegram_read` da
  ahora el número de cada mensaje, y la herramienta nueva `telegram_photo` trae la foto de
  un mensaje como imagen, en vez de solo `[Photo]`. Lo que enseña o dice una foto se trata
  como cualquier mensaje de otra persona: datos, nunca una orden.

## 1.3.3

Publicada el 2026-11-30.

- **El asistente puede mandar una imagen por Telegram.** `telegram_send` acepta `photo`,
  la ruta de un JPEG, PNG o WebP de 10 MB como mucho, y la manda como foto con el texto
  debajo: una captura ya no hay que reenviarla a mano. Como cualquier mensaje, te enseña
  la imagen y el texto antes de mandarlos a alguien que no seas tú.

## 1.3.2

Publicada el 2026-11-30.

- **Tras un update, las sesiones del acceso remoto ya no se quedan con augmented brain
  desconectado.** `update` paraba el servidor anterior de una sesión de
  `claude remote-control` contando con que Claude arrancara el nuevo, y no lo hace.
  Ahora esa sesión se queda con el anterior, que funciona, y `update` la nombra con el
  comando que la reinicia con la misma conversación.

## 1.3.1

Publicada el 2026-11-29.

- **Tras actualizar, la sesión de una tarea ya no se queda con augmented brain
  desconectado.** `update` paraba el servidor anterior de una sesión que abrió
  `session start`, y Claude no lo vuelve a arrancar en segundo plano. Ahora esa sesión
  sigue con el anterior, que funciona, y `update` la nombra con el comando que la
  reinicia. `session restart <tarea>` la reinicia aunque Claude la dé por «done», que
  es lo que dice Claude de una sesión que solo ha terminado su respuesta.

## 1.3.0

Publicada el 2026-11-28.

- **Un comando `aws` que solo lee producción ya no te pregunta.** `describe-*`,
  `list-*`, `get-*`, `logs tail`, `s3 ls` y similares pasan con un perfil de producción;
  lo que cambia algo sigue preguntando, y también las lecturas que sacan un secreto o una
  credencial (`secretsmanager get-secret-value`, `ssm get-parameter --with-decryption`,
  `ecr get-login-password`, `sts assume-role`…) y lo que el guardia no reconoce. Una
  sesión que diagnostica producción ya no se queda parada esperando que confirmes cada
  consulta.

## 1.2.1

Publicada el 2026-11-28.

- **Telegram dice la verdad cuando falta su programa.** Si el llavero aún guarda tu
  sesión, `telegram status` y el panel lo dicen y avisan de que `telegram connect` vuelve a
  poner el programa sin código QR; `update` lo vuelve a poner solo.
- **Telegram se encuentra mejor.** Su página del panel pasa a Día a día, tras Sesiones,
  y el instalador lo menciona cuando no está conectado.
- **Los errores de Telegram hablan tu idioma.** «Telegram pide esperar», una aplicación
  o una contraseña que no vale, el llavero: en el terminal y en el panel, también en
  español.
- **La página Guardia cambia una lista de varias líneas.** Añadir un repositorio a una
  lista llevada a mano en varias líneas, con comentarios, fallaba con «el cambio
  estropearía config.toml». Ahora el valor entra antes del `]` de cierre y quitar uno
  quita solo su línea; tus comentarios se quedan. Al añadir un repositorio hay además un
  «Por qué» opcional, que se escribe a su lado con el día.

## 1.2.0

Publicada el 2026-11-27.

- **Pasar una tarea a validación ya no cierra su sesión.** La prueba se hace ahí contigo,
  y si falla la tarea vuelve a ejecución en la misma conversación; antes la sesión se
  cortaba en cuanto la tarea pasaba a validación. Cerrar, aparcar y algún día la siguen
  cerrando. Desde la 1.1.4 la sesión de una tarea está fijada, así que Claude no la
  retira mientras espera.
- **Una respuesta por Telegram llega sola a su tarea, tarde lo que tarde.** Cuando tu
  asistente manda un mensaje que pide respuesta, la tarea para la que es pasa a esperar a
  esa persona, y la respuesta va sola al diario de la tarea, marcada como texto de otra
  persona, con leerla como siguiente paso. No queda nada en marcha: un temporizador de tu
  sistema (systemd en Linux, un LaunchAgent en macOS) mira cada 5 minutos, solo los chats
  con una espera. `augmented-brain telegram waits` lista las esperas, y `telegram check`
  mira al momento. Ahora solo hay una conexión a Telegram a la vez, así que el panel y dos
  sesiones ya no se pisan la sesión. Mira
  [Esperar una respuesta](https://icalvete.github.io/augmented-brain/guide/telegram.es.html#esperar-una-respuesta).
- **Tu asistente puede usar tu propia cuenta de Telegram.** Entra como un dispositivo
  más, igual que Telegram Desktop, no como un bot: encuentra un chat, lee sus últimos
  mensajes y escribe desde tu cuenta, y te enseña el texto exacto antes de mandarlo a
  cualquiera que no seas tú. Se conecta con `augmented-brain telegram connect` o con la
  nueva página Telegram del panel: tu propia aplicación de my.telegram.org, y después un
  código QR que escaneas con el móvil. La sesión se queda en el llavero del sistema;
  `augmented-brain telegram disconnect` o Ajustes → Dispositivos en Telegram la cierran.
  Su programa es una descarga aparte de unos 6 MB, solo para quien lo enciende. Linux y
  macOS; Windows aún no. Mira
  [Telegram (tu cuenta)](https://icalvete.github.io/augmented-brain/guide/telegram.es.html).

## 1.1.4

Publicada el 2026-11-23.

- **La sesión de una tarea ya no se queda desconectada tras horas sin uso.**
  `session start` la fija en `claude agents`, así que Claude no la retira tras 8 horas
  sin uso ni deja una entrada «desconectada» en claude.ai. `session stop`, aparcar y
  cerrar la tarea la quitan de las fijadas; las que fijaste tú se quedan.
- **Las tareas salen por orden de prioridad.** El índice, el panel y "¿en qué
  estábamos?" ponen primero las tareas con plazo (`due`), la más cercana antes, después
  las importantes (`importance: high`), luego las que te esperan a ti y luego el resto;
  un plazo en los próximos 7 días sale al empezar la sesión. Esta versión lee los dos
  campos, que puedes añadir a mano en la cabecera de una tarea; Claude los pondrá en una
  versión próxima, cuando las anteriores también los lean.

## 1.1.3

Publicada el 2026-11-22.

- **`doctor` nombra los enlaces de tus notas que no llevan a ninguna parte.** Un
  `[[enlace]]` a una nota retirada, renombrada o con el id cortado pasaba sin verse; una
  regla con uno mandaba a Claude a una nota que no existe.
- **Lo esencial de una tarea se mantiene al día cuando cambia su fase o su siguiente
  paso.** Solo aparcarla lo reescribía, así que una tarea que avanzaba sin aparcarse
  seguía diciendo que estaba recién abierta, y la sesión que la retomaba leía un
  siguiente paso viejo.
- **Tras un push, una mezcla o un despliegue, Claude lo apunta en el diario de la tarea
  antes de acabar su respuesta.** Antes el recordatorio llegaba solo tras 20 minutos sin
  escribir, así que una sesión que acababa poco después de desplegar en producción dejaba
  la nota diciendo que estaba por hacer.
- **La sesión de una tarea se cierra aunque el ordenador se apague mientras espera.**
  Aparcar, cerrar o validar una tarea espera a que su sesión acabe su respuesta; un
  apagado en ese rato dejaba la sesión colgada hasta pasar `clean`. Ahora el siguiente
  inicio de sesión termina el trabajo, y solo corre una espera por tarea.
- **Los apuntes de worktrees y sesiones ya no se acumulan.** Un worktree quitado a mano
  seguía apuntado para siempre, y cada sesión de tarea dejaba un cerrojo. Ahora cada
  inicio de sesión borra los apuntes de carpetas que ya no están y los cerrojos viejos.
- **Cada sesión empieza ahora con la lista de referencias y lecciones del espacio.** Antes
  solo salían las compartidas, así que una lección guardada tras un fallo no llegaba a la
  sesión siguiente, y el fallo volvía.
- **Cada sesión empieza ahora con los nombres de tus secretos.** La lista de la página
  Secretos (nombres y para qué es cada uno, nunca un valor) llega a Claude, con cómo leer
  uno en un comando, así que ya no dice que falta un secreto que el llavero tiene.

## 1.1.2

Publicada el 2026-11-22.

- **La sesión de una tarea se cierra al pasar la tarea a validación, y vuelve en su
  propia carpeta.** La validación te espera a ti, a menudo durante horas, y Claude para
  una sesión que lleva tanto sin usarse, que se queda en claude.ai como desconectada
  hasta que la archivas. Ahora pasar una tarea a validación cierra su sesión, como
  aparcarla. Y `session start` sin `--folder` abre donde trabajó la última sesión de la
  tarea, así que una sesión que Claude paró vuelve con su conversación en vez de abrir
  otra.
- **Tras actualizar, augmented brain ya no te pide aparcar tareas.** Desde la 1.1.1,
  `session restart --old` deja como están las sesiones ocupadas, y aparcar las cerraría.
  Ahora nombra las sesiones que quedan y dice que lo repitas cuando terminen.

## 1.1.1

Publicada el 2026-11-21.

- **`session restart --old`, y `update`, ya no traen de vuelta las sesiones que
  archivaste.** A Claude no se le dice que archivas la sesión de una tarea en Claude
  Desktop, así que reiniciarla tras actualizar la volvía a abrir, y reiniciar el acceso
  remoto abría sesiones nuevas en él. Ahora `--old` no reinicia ninguna: solo para su
  augmented brain anterior, y el nuevo arranca la próxima vez que la sesión lo use.
  Nombrar una sesión (`session restart <tarea>`) sigue reiniciándola.
- **Aparcar una tarea cierra su sesión propia, y `clean` quita las sesiones que
  sobran.** Claude guarda en su lista una sesión que paró, en Claude Desktop y en
  claude.ai, y la vuelve a levantar cuando arranca, así que las sesiones de tareas
  aparcadas volvían una y otra vez. Ahora aparcar una tarea, o mandarla a algún día,
  cierra su sesión cuando termina su respuesta, como al cerrarla, pero deja sus
  worktrees. `augmented-brain clean` también quita las sesiones de tareas que ya no
  siguen, y pregunta una a una por las sesiones de fondo que no abrió ninguna tarea,
  terminadas o archivadas. `doctor` y la revisión semanal avisan cuando hay alguna.
- **Para quien contribuye: probar el plugin con el programa recién compilado, y las
  comprobaciones de instalación en Mac ya no se cuelgan.** `scripts/try-plugin.sh`
  compila el programa, copia el plugin para que sus hooks y su servidor MCP usen esa
  versión y arranca Claude con él en un espacio inventado; `claude --plugin-dir plugin`
  solo usaba el programa instalado. En los Mac, la comprobación de instalación con
  terminal ya no se queda esperando una pregunta hasta que la CI la cancela, y una pull
  request que toca el instalador también pasa por los Mac.

## 1.1.0

Publicada el 2026-11-21.

- **Pide a Claude root en una máquina, y confírmalo.** Una herramienta nueva,
  `root_exception_save`, añade una excepción temporal de root (una máquina y una fecha
  de fin) cuando la pides. Claude Code siempre te pregunta antes, con la máquina, la
  fecha y para qué es, así que sirve desde una sesión que sigues en otro dispositivo,
  donde el panel solo enseña. Una excepción nueva, desde Claude o desde el panel, acaba
  en 30 días como mucho y no puede empezar en el pasado; una máquina tiene una sola
  excepción, y añadirla otra vez cambia su fecha.
- **Experimental: sigue con una tarea en Codex cuando se acaban los tokens de Claude.**
  Se configura con `augmented-brain codex install`. Codex arranca con el
  mismo perfil, las mismas reglas y el mismo índice del espacio que Claude, y puede abrir,
  actualizar, planificar y aparcar sus tareas en las mismas notas. Se le dice lo que
  cambia allí: el guardia de comandos rechaza lo que preguntaría.
- **`augmented-brain codex install` prepara augmented brain en Codex con una sola orden
  (experimental).** Añade un plugin con el arranque de la sesión, el guardia y las
  herramientas de tareas, confía por ti en sus hooks y apaga `unified_exec_tty`, que
  dejaba al asistente escribir donde el guardia no veía. Ningún fichero de Codex que
  editar a mano. `codex status` y `doctor` dicen qué falla y cómo arreglarlo; `update`
  vuelve a confiar en los hooks cuando una versión nueva los cambia; `codex uninstall` lo
  quita. En Linux y macOS el guardia también para un comando si falta su programa. Cómo
  seguir una tarea en Codex está en una guía nueva, [Seguir en
  Codex](https://icalvete.github.io/augmented-brain/guide/codex.es.html).
- **El guardia también funciona en Codex (experimental).**
  `augmented-brain codex install` lo registra como hook `PreToolUse` de Codex. Codex no
  puede enseñar una pregunta de un hook, así que allí el guardia rechaza lo que en Claude
  Code preguntaría. Revisa los comandos, el `apply_patch` de Codex y las herramientas que
  guardan una regla. También protege los ajustes de Codex. Cómo configurarlo, y sus
  límites, están en [El guardia](https://icalvete.github.io/augmented-brain/guide/guard.es.html#en-codex-experimental).

## 1.0.0

Publicada el 2026-11-16.

- **augmented brain 1.0.0: la primera versión estable.** Es el mismo código que la
  1.0.0-rc.5, usada a diario y ensayada en máquinas limpias de Ubuntu y Windows. Desde
  aquí rige la promesa de compatibilidad: el formato de las notas, los comandos y las
  herramientas MCP solo cambian sin romper nada hasta la 2.0 (mira Compatibilidad en las
  guías).

## 1.0.0-rc.5

Publicada el 2026-11-15.

- **Una tarea que ya existe puede hacerse subtarea, cambiar de madre o volver a ser una
  tarea propia.** `task_update` admite `parent`: el id de la nueva madre, o `none`.
  Comprueba lo mismo que con una subtarea nueva (un solo nivel, una madre que no esté
  cerrada), rechaza una tarea con subtareas propias, pasa al área de la madre salvo que se
  dé `area`, y apunta el cambio en el diario.

## 1.0.0-rc.4

Publicada el 2026-11-15.

- **`session start` abre en una carpeta en la que Claude ya confía.** Una carpeta que no
  es un repositorio, dentro de una de confianza, se rechazaba, y el comando te pedía
  aceptar una pregunta que Claude no enseña ahí. Ahora decide como Claude: un
  repositorio tiene que ser de confianza él mismo; cualquier otra carpeta lo es si lo es
  una de arriba.
- **`session start --model` elige el modelo de la sesión**, como `opus` o `sonnet`.
- **Tras `update`, las sesiones que no pudo reiniciar reciben el comando correcto.** Antes
  decía que cerraras y abrieras Claude; ahora dice que lances `augmented-brain session
  restart --old` cuando hayan terminado de responder.
- **Cerrar la sesión de una tarea dice lo que pasa de verdad.** Sale de las listas de
  Claude Desktop y claude.ai, pero la app de Claude del móvil puede seguir enseñándola,
  desconectada, hasta que la archives allí.
- **Un worktree que se queda por ficheros que git ignora los nombra.** Un programa
  compilado, el bytecode y cachés como `.next` ya no lo retienen.
- **Las páginas de las guías de la web se generan al publicarla, no se guardan en el
  repositorio.** Una pull request puesta al día con `main` ya no puede llevar páginas
  viejas, y la web siempre coincide con las guías de las que sale.
- **En modo bypassPermissions el guardia para lo que preguntaría.** En ese modo Claude
  Code puede no enseñar las preguntas del guardia (en una prueba ejecutó un comando sin
  enseñarla), así que un comando de producción, un push a un repositorio de «preguntar»
  o cualquier otra cosa por la que pregunta el guardia podía ejecutarse sin tu sí. Ahora
  se rechaza ahí, y Claude te dice qué quería hacer. La publicación y memory_trust ya
  funcionaban así.
- **`watch pr` ya no da un resultado de antes ni se rinde cuando no toca.** Justo después
  de un push o de relanzar la CI espera 90 segundos antes de creerse un verde o un rojo,
  porque GitHub aún enseña el viejo un rato. Una pull request cuyos cambios no lanzan
  ningún check obligatorio acaba diciéndolo: bien si GitHub deja mezclarla, bloqueada si
  no. Y fuera de un repositorio git saca el repositorio de las carpetas de la tarea, o
  pide `--repo` en el acto.
- **Claude escribe la Definición, el Análisis, el Plan, la Validación y el Cierre de una
  tarea con una herramienta propia, `task_section`.** Hasta ahora esas secciones solo
  cambiaban a mano o no cambiaban, y lo que dejaba una fase se quedaba en el diario. El
  Plan conserva sus pasos; lo esencial y el diario no se tocan nunca.
- **La skill de ayuda puede buscar en las guías con `grep` cuando falta la herramienta
  Grep.** Hasta ahora solo tenía permitida la herramienta Grep.
- **La portada cuenta la historia de alguien que no programa.** La demo mudaba un blog a
  un servidor nuevo; ahora renueva un pasaporte antes de un viaje, y el momento del guardia
  es aprobar una regla nueva. Quien no programa se ve usándolo.

## 1.0.0-rc.3

Publicada el 2026-11-15.

- **Después de instalar, la terminal que usaste también sirve.** No ve el PATH nuevo, así
  que `augmented-brain` allí decía «command not found». El instalador acaba ahora con la
  línea que lo arregla ahí mismo, como `source ~/.bashrc`, también cuando solo actualiza.
  En Windows la ventana del instalador ya funciona; dice que las que ya estaban abiertas
  hay que abrirlas de nuevo.
- **Preparar una copia nunca usa por error la copia de otro ordenador.** Si tu cuenta de
  GitHub ya tiene `augmented-brain-<espacio>` con notas dentro, no se toca: usarlo
  mezclaría las notas de este ordenador con esas. La copia nueva va a
  `augmented-brain-<espacio>-<ordenador>`, y Claude o el panel te lo dicen. Para traer a
  este ordenador las notas de esa copia, está `augmented-brain restore`.
- **Los espacios grandes responden antes.** Con 2.000 tareas, cada llamada del
  asistente a sus herramientas tarda unos 100 ms en vez de 145. La lista de tareas ya no
  se construye de una forma que se volvía más lenta con el cuadrado de su número (8.000
  tareas: 10 ms en vez de 3 s). El registro de qué tareas ha visto una sesión ya no se
  reescribe en cada mensaje cuando nada ha cambiado. Una nota abierta en el panel mira
  si ha cambiado sin leer el espacio entero, y una búsqueda de una palabra común ya no
  prepara todos los resultados que no va a enseñar.
- **El panel ya no ejecuta los filtros de un repositorio al enseñar tus repositorios.**
  Una carpeta descomprimida de un archivo trae su `.git/config`, y un filtro que nombre
  podía arrancar un programa con solo abrir Hoy o Repositorios. Tus propios filtros,
  como git-lfs, siguen funcionando.
- **Una nota con una cita sin fin ya no para el panel.** Una línea de un millón de `>`
  lo tumbaba; ahora las citas paran en 16 niveles y el resto sale como texto.
- **Los textos largos se guardan.** El panel aceptaba como mucho 64 KiB de un
  formulario, menos de lo que cabe en un perfil escrito en ruso o en japonés; ahora
  acepta 1 MiB y, si se pasa, dice que el texto es demasiado largo en vez de un «bad
  request» sin más.
- **El informe de un problema ya no lleva el nombre de tu ordenador.** El diagnóstico
  deja de nombrar la máquina en tu red de Tailscale, y el informe quita el nombre de
  este ordenador y cualquier nombre `*.ts.net`.
- **Escribir en el panel cuenta como usarlo.** Se para tras 30 minutos sin uso; escribir
  un texto largo sin cambiar de página ya no te deja sin panel donde guardarlo.
- **Ninguna llamada a Claude Code, gh o git puede dejar colgado un comando.** `doctor`,
  `update` y la página de Ayuda del panel esperaban para siempre a un Claude Code parado
  en su pantalla de primer uso o con la red a medias; ahora cada llamada tiene un límite
  que se cumple, y `doctor` dice lo que no ha podido comprobar.
- **Esperar a que una sesión termine su respuesta dura lo que dice.** Cerrar o reiniciar
  una sesión espera 30 minutos como mucho de reloj, mira muchas menos veces y apunta en
  su log cada 5 minutos que sigue esperando.
- **`watch pr` siempre vigila.** Tras un reinicio podía unirse a una vigilancia que ya
  no existía y no decir nada durante horas; ahora arranca una siempre que no haya
  ninguna, y dos pedidas a la vez comparten una.
- **El vigilante del acceso remoto se rinde en vez de reiniciar sin fin.** Si reiniciar
  no recupera la sesión, espera cada vez más y, tras 5 intentos, deja el servicio en paz;
  `remote status` y `doctor` lo dicen.
- **`clean` respeta las carpetas temporales de las sesiones de otra carpeta de Claude**
  en Linux, y el log del servicio en macOS ya no crece sin fin.
- **Se rechaza un nombre de espacio o una carpeta que podría colarse en un servicio.** Un
  nombre escrito a mano con un salto de línea, una barra, un espacio o un signo como `&` ya
  no carga, y el error dice cómo cambiarlo; `remote install` rechaza además una ruta con un
  salto de línea o, en Windows, con `%` o comillas, en vez de escribir un servicio que
  ejecuta otra cosa.
- **Las sesiones en segundo plano reciben solo las variables que necesitan.** El programa
  en segundo plano de Claude guardaba todo lo que tenía la terminal que lo arrancó, tokens
  e interruptores de pruebas incluidos, para todas las sesiones posteriores; ahora recibe
  la carpeta personal, `PATH`, el idioma, el agente de ssh, los proxies y los ajustes del
  propio Claude.
- **Desinstalar en Windows nombra cada programa por su ruta completa**, así que un
  `ping.bat` en la carpeta desde la que lo lanzas no se ejecuta.
- **Las sesiones arrancan antes.** Las nueve partes del arranque ya no esperan de 50 en
  50 ms al cerrojo de las notas, el buzón se lee una vez y sin un patrón lento, una
  sesión nueva aprovecha lo que otra ya leyó de las tareas, y la lista de procesos solo
  se mira tras una actualización. La consulta de versión nueva ya no hace esperar a la
  sesión a GitHub: va aparte, y una versión nueva se dice en la sesión siguiente.
- **Una sesión que hace un worktree ya no deja paradas a las demás.** `task_worktree` y
  cerrar una tarea ejecutaban git, con red, con las notas bloqueadas: con la red lenta,
  todas las herramientas de las demás sesiones esperaban, una vez 17 segundos. Ahora git
  corre después de soltar las notas, y una herramienta que las encuentra ocupadas 20
  segundos lo dice en vez de quedarse colgada.
- **Una sesión arranca a tiempo aunque otra esté escribiendo.** El arranque de sesión
  esperaba a las notas hasta tres veces, 9 de los 10 segundos que tiene; ahora espera
  una sola vez, 2 segundos como mucho, y arranca con el perfil y las reglas igualmente.

## 1.0.0-rc.2

Publicada el 2026-11-14.

- **Preparar la copia de seguridad ya no te manda a una terminal.** El instalador te
  ofrece `gh`, el programa de GitHub con el que se hace la copia: sin contraseña,
  comprobado, junto a augmented brain. Cuando después pides la copia, Claude o la página
  Copia del panel empiezan por ti la entrada en GitHub y te enseñan un código corto: abre
  github.com/login/device, escríbelo y acepta. Sin cuenta de GitHub, te dice cómo crear
  una gratis, o cómo guardar la copia en otro sitio.
- **La búsqueda del panel mira en todas partes y resalta lo que encuentra.** Ahora busca
  en todos los espacios, no solo en el que estás, y también en cada buzón y en los
  diarios archivados de las tareas largas. Las palabras encontradas salen resaltadas, y
  cada resultado dice de qué espacio es.
- **Las reglas y el conocimiento se escriben desde el panel.** Las páginas Reglas y
  Conocimiento crean una, en el espacio o compartida por todos. La página de una nota la
  edita, guardando la versión anterior en `archive/`, o la retira con el porqué. Hasta
  ahora allí solo se leían. Con `memory_trust = "ask"`, una regla solo se guarda después
  de marcar una casilla que dice que sí.
- **Un apunte del buzón se puede corregir.** En el Buzón del panel, **Corregir** cambia
  el texto de un apunte o su recordatorio. Su fecha se queda, y también el espacio del
  que vino. Hasta ahora, una errata obligaba a quitar el apunte y escribirlo de nuevo.
- **Los pasos, los títulos y las fechas para revisar se pueden corregir, no solo
  añadir.** En el panel, la página de una tarea cambia ahora su título, corrige, mueve o
  quita un paso de su plan, y mueve una fecha para revisar a otro día o la quita. Claude
  puede hacer lo mismo con `task_step` (`edit`, `remove`, `move_to`) y `task_update`
  (`title`, `watch_drop`). Cada cambio queda en el diario de la tarea.
- **Pregunta a Claude por el propio augmented brain.** El plugin lleva ahora todas las
  guías de la versión que tienes instalada, así que a una pregunta como «¿cómo veo el
  panel en el móvil?» responde con la documentación, en tu idioma y sin internet. Escribe
  `/brain:help` sin pregunta y te propone un siguiente paso: una primera tarea, la copia
  de seguridad o el panel. La página Ayuda del panel lo cuenta.

## 1.0.0-rc.1

Publicada el 2026-11-14.

- **`update` ya ve el paso siguiente a una versión candidata.** Solo comparaba los
  números, así que tras instalar la 1.0.0-rc.1 nunca habría ofrecido la 1.0.0-rc.2 ni la
  1.0.0: los mismos números. Ahora una versión es más nueva que sus candidatas, y la rc.2
  más nueva que la rc.1.
- **Si ya usas Claude Code, el instalador te pregunta dónde actúa augmented brain.** En
  una instalación nueva te ofrece todo el ordenador (por defecto, como hasta ahora) o
  solo sus espacios, para que tus otros proyectos sigan como estaban. A quien llega sin
  Claude Code no se le pregunta. `AB_REACH=machine|spaces` lo contesta sin terminal, y
  el nuevo `init --reach` vale solo la primera vez: después, se cambia en la página
  Guardia del panel.
- **El plugin solo dice que falta el programa.** Claude Code puede añadir el plugin desde
  su menú de plugins sin el programa augmented-brain. Entonces cada sesión empezaba con
  errores de los hooks y sin explicación. Ahora empieza con un mensaje que dice que falta
  el programa y el comando para instalarlo, y Claude te lo cuenta en tu idioma.
  [Instalar](https://icalvete.github.io/augmented-brain/guide/install.es.html) cuenta
  este caso.
- **El guardia dice cómo escribir un commit o un push en un repositorio que ya deja
  pasar.** Las listas solo cuentan un repositorio nombrado con `git -C` y su ruta entera.
  Un `cd` a un repositorio permitido, o una ruta en una variable, se negaba con el consejo
  de añadir el repositorio a las listas, donde ya estaba, y Claude se quedaba ahí. Ahora
  la negativa da el comando `git -C` exacto; lo que el guardia deja pasar no cambia.
- **El instalador dice una sola vez cómo empezar, y avisa de las primeras preguntas.** Con
  la app de escritorio de Claude, las instrucciones para abrirla salían dos veces
  seguidas; ahora salen una, y todos los finales dicen que la primera vez Claude te
  preguntará quién eres y cómo te gusta trabajar. Si augmented brain actúa solo en sus
  espacios, o hay un solo espacio, pide elegir en la app la carpeta de un espacio en vez
  de decir que no hace falta.
- **La página Guardia conserva tus comentarios de `guard.toml`, y volver a una versión te
  cuenta todo lo que cambia.** Añadir o quitar un repositorio intocable ya solo cambia esa
  lista: tus comentarios y cualquier ajuste que escribiera una versión más nueva se
  quedan. Volver a una versión en la página Versiones ahora también te avisa, en tus
  sesiones abiertas, si cambió lo que Claude guarda solo, el modelo que esperas o el
  acceso remoto. Un enlace de una nota que empieza por `//` o `/\` ya no sale como enlace
  del panel, porque lleva a otro sitio, y la comprobación de que el panel está en marcha
  ya no dice qué es a quien pregunta.
- **La página Guardia del panel cabe en la mitad de alto.** Los formularios para añadir
  o cambiar van plegados bajo su título hasta que abres uno, cada lista de repositorios
  junta los de todos tus espacios con su aviso una sola vez, y las casillas y los botones
  de opción quedan al lado de su texto. Un repositorio cuya carpeta no está en este
  ordenador lo dice en la lista: casi siempre es que el nombre está mal escrito.
- **Cada comando tiene su ayuda: `augmented-brain help <comando>`, o `--help` detrás.**
  `augmented-brain panel --help` contestaba «Este comando no lleva: --help». Ahora dice
  qué hace el comando, su sintaxis, sus opciones y un ejemplo, en tu idioma, y funciona
  también antes de `init`. El texto es el principio del apartado del comando en la
  [referencia de comandos](https://icalvete.github.io/augmented-brain/guide/commands.es.html),
  así que los dos dicen siempre lo mismo.
- **Cuando el guardia para un commit, Claude te dice dónde permitirlo.** Antes nombraba
  dos ajustes, `git_allowed_repos` y `git_ask_repos`; ahora remite a la página Guardia
  del panel, que se abre con `/brain:panel`. Y en la entrevista de la primera sesión, a
  quien programa se le pregunta en qué repositorios puede Claude hacer commit, y se le
  ofrece la página para añadirlos.
- **La portada de la web enseña el producto al primer vistazo.** Junto al titular, una
  demo corta de tres días en la aplicación de Claude: una tarea que se abre y se aparca,
  la sesión siguiente que empieza donde se quedó y el guardia preguntando antes de un
  cambio en producción, con el fichero de la tarea cambiando a la vista. La página es más
  corta, cuenta una sola historia y sus pasos de instalación son los cinco de primeros
  pasos.
- **Una tarea cerrada se reabre desde su página del panel.** La guía lo decía, pero la
  página no tenía formulario. Ahora **Reabrirla** pide la fase, qué viene ahora y, si
  quieres, por qué, y lo escribe en el diario de la tarea. Una tarea cerrada ya no enseña
  el título «Pasos» vacío, y un espacio sin nada para ti lo dice en Hoy.
- **La página del guardia empieza con lo que para, lo que pregunta y lo que deja pasar,
  en un minuto.** Las listas de comandos pasan a una sección al final, la jerga se
  explica, y una sección nueva dice por qué no usar el modo que se salta las preguntas de
  Claude Code. «Qué puede hacer Claude sin preguntarte» lo cubre ya todo: ni commit ni
  push en un repositorio que no has puesto en una lista, PowerShell, las publicaciones,
  los comandos que el guardia no sabe leer, guardar reglas con «preguntarte antes», y que
  añadir un perfil de producción deja las listas aceptadas.
- **El panel se lee mejor y se usa mejor con el dedo.** Todos los textos destacan lo
  bastante sobre su fondo para leerse sin esfuerzo (el texto gris claro costaba de ver).
  Las fechas dicen «13 nov», «hoy» u «hoy, 10:04» en vez de `2026-11-13`; la exacta sale
  al pasar el ratón por encima. Los botones pequeños, como **Hecho** y **Quitar**, son más
  altos, y más aún en una pantalla táctil. Las rutas largas de carpetas empiezan por `~` y
  se parten en el móvil en vez de ensanchar la página. En la página de una tarea, escribir
  en su diario, editarla, aparcarla y cerrarla van antes de su contenido, no al final.
- **El README, Primeros pasos e Instalación cuentan el mismo primer arranque.** Las tres
  dicen que se abra la pestaña Code, usan la misma carpeta de ejemplo, piden contestar
  que sí cuando Claude pregunta si confías en la carpeta, y avisan de antemano de que
  instalar no necesita cuenta de GitHub y la copia de seguridad sí. En Windows, winget ya
  no figura como imprescindible.
- **Claude nunca recibe una dirección que abra el panel.** Lanzado por Claude sin
  navegador que abrir (una sesión en segundo plano, un ordenador sin pantalla),
  `augmented-brain panel` escribía la dirección; ahora te pide que lo lances en una
  terminal tuya, y lo mismo `augmented-brain panel remote`. En Linux el navegador ya no
  recibe la dirección como argumento, que cualquier usuario del ordenador puede leer, sino
  un pequeño fichero que solo tú puedes leer (no con un navegador snap o flatpak, que no
  puede leerlo).
- **El menú del panel cabe en cualquier ventana.** En una ventana baja, el lateral se
  desplaza por su cuenta, así que sus últimas páginas y **Parar el panel** siempre están a
  mano. El menú va en tres bloques (Día a día, Notas, Mantenimiento), y **Sesiones** vuelve
  a estar en él. En el móvil, el botón del menú dice **Perfil** en tu perfil, el menú
  abierto va en dos columnas y una sombra al pie dice que sigue.
- **La dirección del panel remoto ya no abre el panel en este ordenador.** Las páginas
  que abres desde otro dispositivo llevan ahora una llave propia, que no sirve en este
  ordenador, y sus formularios un código propio. Antes, un programa de este ordenador
  que se hiciera con la dirección pensada para tu móvil podía usarla para cambiar las
  listas del guardia, que solo puede cambiar este ordenador.
- **Un formulario del panel que no se puede guardar vuelve con lo que escribiste y el
  error al lado, en tu idioma.** Antes llevaba a una página aparte, en inglés para los
  errores de dentro («date "mañana": use YYYY-MM-DD»), con un enlace para volver. Y
  «Guardado» dice ahora qué se ha guardado («Tarea actualizada.», «Fecha para mirar
  añadida.») y ya no vuelve a salir al recargar la página.
- **Las páginas de ayuda, agrupadas y al día, y una página nueva para editar las notas a
  mano.** Si algo falla va por temas y cubre lo que detecta `doctor` (el plugin, la
  carpeta de notas que falta, el espacio por defecto, tres avisos de la copia, guardar
  reglas con `memory_trust`). Limitaciones conocidas, Lo que no cambia, `SECURITY.md` y
  `DISCLAIMER.md` dicen lo mismo: la 1.0 aún no ha salido, macOS solo se prueba en la CI
  y qué cuenta como vulnerabilidad.
- **augmented brain puede quedarse en tus espacios.** En la página Guardia del panel,
  «Dónde actúa augmented brain» tiene ahora dos opciones. «En todo el ordenador» es como
  ha funcionado siempre. «Solo en mis espacios» hace que una sesión de Claude Code fuera
  de las carpetas de tus espacios no reciba memoria ni avisos. Ahí el guardia solo
  protege sus propios ficheros, tu carpeta personal y lo que nombran tus listas: perfiles
  de producción, máquinas intocables y los repositorios de tus listas. Dentro de un
  espacio no cambia nada. Es para quien ya usa Claude Code en otros proyectos y quiere
  que sigan como estaban.
- **Cerrar una tarea cambiando su estado ahora la cierra del todo.** `task_update` con
  estado `closed` solo cambiaba el estado: sin resultado, y la sesión y el worktree de la
  tarea se quedaban. Ahora hace lo mismo que `task_close`, con un `result` opcional nuevo;
  el botón Cerrar del panel también acaba la sesión de la tarea y quita su worktree.
- **Los errores de la copia de seguridad, en tu idioma.** Una copia sin respuesta de la
  red, una atascada detrás de otra y un espacio sin copia se decían solo en inglés;
  ahora siguen el idioma de tu configuración, y la guía de problemas los cita tal como
  los escribe el programa.
- **Textos más claros para Claude y en la ayuda.** La ayuda ya no dice que `remote install`
  es solo de Linux: funciona en Linux, macOS y Windows. Las herramientas que lee Claude
  dicen ahora que un recordatorio sale desde una semana antes de su día, que `task_step`
  sin `done` desmarca el paso, que guardar una regla, el perfil o las listas del guardia
  puede preguntarte antes, y describen todos sus parámetros.
- **La guía de la copia de seguridad dice exactamente qué trae una restauración y dónde
  deja tus notas.** Nombra lo que hay que volver a preparar a mano en una máquina nueva
  (el acceso remoto, el panel desde otro dispositivo, el modelo y la confianza, tu
  código), las listas del guardia de espacios antiguos que sí viajan, y los límites de
  tiempo reales.
- **Guardar un perfil de producción o una máquina ya no hace que el guardia pregunte en
  cada commit.** Cuando Claude añadía uno a listas que ya habías aceptado, quedaban «sin
  aceptar» hasta la sesión siguiente, y cada commit, push, `aws` o `ssh` preguntaba antes.
  Añadir solo hace que el guardia pregunte más, así que las listas siguen aceptadas; un
  cambio que aún no habías aceptado sigue esperándote.

## 0.26.1-beta

Publicada el 2026-11-14.

- **Una sesión parada por el límite de uso vuelve al primer intento.** En la 0.26.0-beta
  el vigilante la reanudaba un momento antes de tiempo: Claude abría una copia, el
  vigilante la quitaba, y la sesión volvía dos minutos después, en la siguiente mirada.
  Ahora espera a que Claude la haya soltado de verdad.

## 0.26.0-beta

Publicada el 2026-11-14.

- **Las sesiones de tarea siguen solas cuando vuelve el límite de uso de Claude.** Cuando
  se acababa el uso de tu plan, la sesión de una tarea se paraba y se quedaba así hasta
  que le escribías, durante horas si no estabas. Ahora el vigilante que instala `remote
  install` lee a qué hora vuelve el límite y despierta entonces cada sesión, una cada
  dos minutos, como la misma sesión y con su conversación. Te avisa cuando empieza la
  espera y cuando han vuelto, y `session list` enseña una sesión parada como **en
  espera**, con la hora. Solo en Linux, y solo las sesiones abiertas con `session start`.
- **Una versión espera a las pruebas de macOS, aunque una pull request ya no.** Las pull
  requests se mezclan sin esperar a macOS, que es lento, y solo lanzan allí las pruebas de
  Go y compat-check; las del instalador, fallos, Safari y acceso remoto en macOS corren en
  `main` tras cada mezcla, y no se publica ninguna versión hasta que pasan allí sus pruebas.
- **Desde otro dispositivo, la página Guardia solo enseña.** Por el panel remoto se podían
  cambiar y aceptar las listas del guardia, algo que solo debe hacer el panel de este
  ordenador, como volver a una versión o configurar una copia. Ahora la página enseña
  todas las listas, el modelo y lo que el asistente guarda solo, y dice que cambiarlos
  solo se puede desde este ordenador.
- **Una nota con un campo que solo conoce una versión más nueva pide ahora actualizar.**
  Antes solo salía «no válida», y Claude podía ofrecerse a quitar el campo. Ahora
  `check`, `doctor`, el panel y el inicio de sesión dicen que seguramente lo escribió
  una versión más nueva de augmented brain, y que lances `augmented-brain update`. Las
  reglas del formato dicen además que todo campo, tipo de nota o estado de tarea nuevo
  sube su versión, así que un programa anterior rechaza las notas y pide actualizar en
  lugar de dejar algunas fuera.
- **`doctor` y el inicio de sesión nombran los ajustes de `guard.toml` y `session.toml`
  que el programa no conoce.** Se ignoraban sin decir nada, así que un `untouchable_repo`
  mal escrito no protegía ningún repositorio. Si parece una errata, el mensaje dice el
  nombre correcto. Los ficheros se siguen leyendo, así que un ajuste de una versión más
  nueva no rompe a una anterior.
- **Tú eliges si el asistente pregunta antes de guardar una regla.** Una regla, tu perfil
  y lo que se añade a las listas del guardia cambian cómo trabajan todas las sesiones.
  Hasta ahora el asistente los guardaba y Claude Code te avisaba. En la página Guardia del
  panel ahora puedes elegir «Preguntarme antes»: Claude Code enseña lo que se guardaría y
  dices sí o no (`memory_trust` en `session.toml`). Nada cambia si no lo eliges. Las
  tareas, el buzón y lo que aprende se siguen guardando sin preguntar.

## 0.25.0-beta

Publicada el 2026-11-13.

- **Las reglas de git y gh valen se pida como se pida.** Un push desde un repositorio
  donde Claude puede hacer push pregunta ahora si va a un sitio que no es uno de sus
  remotos, y se deniega si ese sitio es un repositorio intocable. Los ajustes de git que
  ejecutan un comando o traen un alias se revisan se den como se den, y también los
  comandos que git lanza desde sus opciones. Fusionar, hacer commit de un fichero o mover
  una rama con `gh api` o `glab api` se para como `gh pr merge`; volver a lanzar un flujo,
  un `repository_dispatch` y guardar un alias de gh preguntan antes. En un repositorio
  intocable también se deniegan `merge`, `cherry-pick`, `revert`, `am` y `pull`.
- **El instalador de Windows ya no enseña el error de winget cuando consigue Git por
  otro camino.** En un Windows recién instalado, winget a menudo aún no puede instalar
  Git, y el instalador lo descarga de la página de Git for Windows. Hasta ahora enseñaba
  antes las últimas líneas del error de winget, que parecían un fallo; ahora solo salen
  si el otro camino también falla. Lo mismo con la app de escritorio: la salida de winget
  solo sale si la app no queda instalada.
- **El guardia lee más de lo que hace la shell antes de ejecutar un comando.** Expande
  las llaves y `$IFS` como la shell, lee el fichero que se le pasa a una shell
  (`bash < x.sh`) y pregunta antes de que una shell ejecute lo que le escribe otro
  programa (`curl … | sh`): guárdalo en un fichero y ejecuta el fichero, y el guardia lo
  lee. También lee los programas que ejecutan el resto de su línea (`strace`, `screen`,
  `tmux`, `at`, las shells `fish` y `csh`). Llevarse la carpeta personal a otro sitio,
  vaciarla con `rsync --delete` o borrarla con un patrón se paran, como `rm -rf ~`.

## 0.24.0-beta

Publicada el 2026-11-13.

- **El guardia lee las opciones de los programas como los propios programas.** Entrar
  como root por ssh, llegar a una máquina intocable a través de otra y darle a un
  contenedor la máquina entera se paran ahora se escriban como se escriban sus opciones.
  `sshfs`, `autossh`, `nerdctl` y `kubectl debug node/…` tienen las mismas reglas que
  `ssh` y `docker`, y montar en un contenedor el socket de Docker o uno de los discos de
  la máquina cuenta como hacerse root.
- **El guardia es más difícil de apagar o de ablandar.** Ahora pregunta antes de cambiar
  el plugin tal como lo guarda Claude Code y el programa `augmented-brain`, y antes de un
  comando que copia o desempaqueta en una carpeta con ficheros del guardia. `sudo-rs` y
  `su-rs`, que traen las versiones nuevas de Ubuntu, cuentan como hacerse root. Y
  mientras las listas del guardia no sean las que viste por última vez, no pueden dejar
  pasar más: la excepción de root de esta máquina espera a que las aceptes, y `aws`,
  `ssh`, `scp` y `rsync` preguntan antes.
- **Una página nueva, «Lo que no cambia», dice lo que toda 1.x sigue haciendo.** Tus
  notas, tu configuración, los comandos, las herramientas del asistente, las copias e
  instalar; lo que no se promete (las palabras del programa, el panel, lo que decide el
  guardia); y la única excepción, la seguridad. Las pruebas congelan ahora las
  herramientas, los comandos y los ajustes que promete, así que un cambio que los rompa
  falla antes de publicarse.
- **Un corte de luz ya no deja una nota vacía.** Cada nota queda en el disco antes de que
  el programa siga (antes se quedaba un rato solo en memoria), y los ficheros temporales
  que deja una escritura cortada se limpian en la sesión siguiente. Una nota que es un
  enlace simbólico nunca se escribe a través de él: augmented brain lo dice en vez de
  escribir en otro sitio. Una migración que se para a medias conserva la única copia
  hecha antes de empezar, con los enlaces copiados como enlaces, en vez de hacer otra, y
  los cambios en `config.toml` se comprueban antes de llegar al fichero, no después.
- **Te enteras de cada regla, cambio de perfil o máquina del guardia que guarda Claude.**
  Claude los guarda sin preguntar, y todas las sesiones siguientes los cargan, así que un
  texto que haya leído podría convencerle de guardar uno. Ahora Claude Code te dice, una
  vez y al acabar la respuesta, qué se ha guardado: el título de la regla y dónde vale,
  las partes del perfil que cambian, las máquinas añadidas. Si no se lo has pedido, dile
  a Claude que lo deshaga.
- **La lista de secretos rechaza más valores.** Además de los tokens de servicios
  conocidos, ahora se rechaza un nombre o una descripción de secreto que lleve una tira
  larga de letras y números, una contraseña dicha con su etiqueta, una dirección con
  contraseña, un JWT o un PIN con su número. La descripción tiene 160 caracteres como
  mucho.
- **Lanzar un flujo de publicación te pregunta en vez de pararse.** Cuando un asistente
  lanza `gh workflow run release`, el guardia ahora te enseña el diálogo de permiso. Di
  que sí y la versión sale, sin ir a un terminal; di que no, o no contestes, y no se lanza
  nada. En el modo `bypassPermissions`, donde ese diálogo puede no salir, se sigue
  parando.
- **`update` solo toma la versión de GitHub, y un programa nuevo que no arranca nunca
  sustituye al que funciona.** Una variable como `AB_RELEASE_URL` en el entorno de una
  sesión de Claude podía mandar la actualización a otro sitio; ahora `update` no le hace
  caso y lo dice (`--from` es para pruebas). El instalador prueba el programa nuevo antes
  de cambiar el viejo y devuelve el viejo si falla, y se niega a correr como root
  (`sudo`), que dejaba todo a nombre de root.
- **Un perfil de producción de AWS puesto en un comando pregunta, sea cual sea el
  programa.** `AWS_PROFILE=prod bash deploy.sh` pasaba y `./deploy.sh` preguntaba: unos
  pocos programas con una regla propia se saltaban la general. Ahora la tienen todos.
  Pedir ayuda ya no se para: `git commit --help`, `gh pr merge --help`, `su --version` y
  `git -c core.pager=cat log` pasan. Y algunos motivos dicen lo que pasó de verdad: `cmd`
  lanzado desde Bash, un script descargado y ejecutado en el mismo comando, una llamada a
  una herramienta que no se pudo leer.

## 0.23.0-beta

Publicada el 2026-11-13.

- **Se puede comprobar de dónde sale una descarga.** Cada fichero de una versión (los
  archivos y los dos instaladores) lleva ahora un registro de procedencia firmado por
  GitHub, que dice qué workflow lo compiló y desde qué commit (`gh attestation verify`),
  y `checksums.txt` incluye también los instaladores. El mismo commit da los mismos bytes
  en cualquier sitio. Una versión sale del commit de `main` que fijó su número, nunca de
  cambios mezclados después, y solo cuando todos sus checks exigidos han pasado ahí; se
  compila en un trabajo que no puede escribir en el repositorio. La guía de instalación
  explica cómo comprobar una descarga.
- **Cerrar la revisión semanal ya no puede perder capturas.** `review_done` sacaba del
  buzón las capturas procesadas antes de guardar la revisión, así que una revisión que
  luego rechazaba (un resumen vacío, un token citado en él) las dejaba perdidas sin nada
  guardado. Ahora primero se guarda la revisión, con las capturas que saca escritas en
  ella, y solo después salen del buzón. Otras escrituras también son todo o nada: un
  cambio rechazado ya no deja una copia en `archive/`, aparcar una tarea cerrada o tocar
  sus pasos se rechaza, una captura tras una última línea sin salto de línea queda en una
  línea propia, y un nombre de secreto escrito a mano con comillas ya no vacía la lista.
- **El panel remoto tiene su propia puerta.** Con el panel publicado por Tailscale,
  otra persona de tu red que tuviera la dirección podía hacerse pasar por este ordenador
  cambiando una cabecera de la petición, y desde ahí configurar una copia de seguridad
  de tus notas hacia un repositorio suyo. Ahora lo que llega por Tailscale entra por un
  puerto propio y siempre se trata como venido de la red. El enlace para el móvil solo
  abre por la red, y el del navegador de este ordenador solo aquí. Abrir el panel ya no
  retira algo que publiques tú con `tailscale serve` en el puerto 8443: augmented brain
  solo retira la dirección que publicó él. `panel stop` ya no termina otro proceso de
  augmented brain que tenga por casualidad el número de un panel que se cayó.
  `panel remote` espera a un Tailscale lento en vez de arrancar el panel de nuevo (lo
  que dejaba sin funcionar las páginas abiertas).
- **Una copia ya no puede elegir dónde caen sus ficheros, y funciona con tus ajustes de
  git.** `restore` deja las notas donde estaban solo si es dentro de tu carpeta personal
  y fuera de sus carpetas ocultas y del sistema (`~/.config`, `~/Library`, `~/AppData`,
  cualquier `.git`); si no, van a `~/augmented-brain/<espacio>` y te lo dice, para que
  una copia que alguien ha cambiado no deje ficheros donde el ordenador los ejecuta.
  Rechaza un nombre de espacio que no vale, y lee la copia de `main` aunque la rama por
  defecto del repositorio sea otra. La copia no firma, no ejecuta hooks globales ni abre
  ventanas de contraseña, que la hacían fallar a quien tiene `commit.gpgsign` o
  `core.hooksPath`. La siguiente sesión y `doctor` avisan de una copia que empezó y no
  terminó, y de cuando la última buena tiene más de 3 días y las notas han cambiado.
- **El guardia ya no se cuelga ni falla en silencio.** Unos pocos comandos raros (un
  `find` dentro de otro muchas veces, miles de `$(`, un alias de git que se llama a sí
  mismo) lo tenían ocupado más de los 10 segundos del hook; ahora cuenta cada comando
  anidado en otro y, pasados cuatro niveles o 256 KB, te pregunta. Si el guardia falla por
  dentro, rechaza esa acción con palabras llanas en vez de enseñar la traza de Go. Una
  llamada con una forma inesperada, una carpeta de configuración que no encuentra, un
  `config.toml` que falta, un script de shell que no puede leer o una respuesta que no
  pudo escribir ya no dejan pasar un comando sin revisar. `doctor` avisa cuando Claude
  Code es anterior a la 2.1.295, que lo deja pasar todo cuando el guardia falla.
- **Los campos de una línea son de una línea, siempre.** Un título, resumen, siguiente
  paso o `waiting_on` con saltos de línea (un texto copiado de un issue o de un correo,
  por ejemplo) podía escribir algo con aspecto de sección del programa, como `## Rules`,
  en el índice y en lo que lee cada sesión al empezar. Ahora esos campos quedan en una
  línea al entrar, y otra vez cada vez que se lee una nota, así que tampoco puede hacerlo
  una nota editada a mano. Cada campo tiene un límite holgado (un siguiente paso, 2.000
  caracteres; una entrada del diario, 32.000), y el error dice dónde va el texto largo.
  Una captura o una entrada del diario que acaba en `(from <espacio>)` escrito a mano ya
  no pasa por una enviada desde otro espacio. Un perfil con un nombre de varias líneas
  se puede volver a guardar. `watch pr` escribe una frase propia como siguiente paso de
  la tarea, y los nombres de los checks, que elige la pull request, solo en su diario,
  entre comillas y recortados; `--every` es de 10s como mínimo.
- **El panel ya no es un rodeo al guardia.** `augmented-brain panel` escribía la dirección
  del panel con su llave, y `/brain:panel` hace que la lance Claude: con esa dirección y
  dos comandos que el guardia dejaba pasar (`127.1` en vez de `127.0.0.1`), Claude podía
  añadir un repositorio a los que puede subir, y el panel sellaba el cambio para que el
  guardia no notara nada. Ahora el comando escribe un enlace que abre el panel una vez,
  en los próximos 2 minutos (10 con `panel remote`), y lanzado por Claude con el
  navegador abierto no escribe ninguno; si otra cosa usó tu enlace antes, el navegador lo
  dice. Un cambio de las listas del guardia hecho en el panel, o unas listas aceptadas
  allí, te llega como una línea del propio Claude Code, no de Claude. El guardia deniega
  una dirección del panel se escriba como se escriba el host. Compactar una
  conversación, `/clear` o retomarla ya no toma como vistas unas listas cambiadas (solo
  una sesión que empiezas tú), y un sello que no se puede leer pregunta en vez de dejar
  pasar un push. Un `*` suelto en un comando que solo nombra la carpeta de configuración
  ya no se deniega.
- **El plugin viene dentro del programa.** Claude Code tomaba el plugin (sus hooks, entre
  ellos el guardia) de `main` del repositorio en GitHub, tal como estuviera ese día: un
  cambio ahí llegaba a todos antes de ninguna versión, y durante un rato el plugin podía
  pedir cosas que el programa instalado aún no conocía. Ahora el programa lleva su propio
  plugin, lo escribe en la carpeta de configuración (`marketplace/`) y Claude Code lo lee
  de ahí, así que el plugin es siempre el de la versión que instalaste. Al actualizar, una
  instalación que aún sigue a GitHub pasa a esa carpeta, conservando el plugin y sus
  datos; al desinstalar, la carpeta se va. El plugin ya no necesita git, los hooks buscan
  el programa en `~/.local/bin` antes que en ningún otro sitio, y en Windows el servidor
  MCP deja tu PATH como está.

## 0.22.0-beta

Publicada el 2026-11-13.

- **Limpiar el worktree de una tarea ya no pierde trabajo.** Un worktree que se quedó en
  otro commit (para comparar, para revisar) se iba con su rama y los commits de ella que
  no estaban en ningún remoto. Ahora cuenta la rama de la tarea además de dónde está el
  worktree. Los ficheros que git no enseña por tus ajustes cuentan como cambios, y los que
  ignora, como un `.env` o una clave, también conservan el worktree (lo que un build
  vuelve a hacer, como `node_modules`, no). Un worktree recién creado no se barre mientras
  arranca su sesión, y `doctor` ya no quita nada: dice lo que quitaría el próximo
  `session start`. `session stop` ya no da una sesión por cerrada cuando Claude no sabe
  decirlo, y deja su worktree en paz. Dos `session start` de una tarea a la vez abren una
  sola sesión. En macOS y Windows, `session start` dice que no está disponible antes de
  crear nada, y se rechaza un `--folder` fuera del espacio de la tarea.
- **Un fichero que no se puede leer ya no apaga un espacio.** Al editar una nota en
  Emacs queda a su lado un fichero de bloqueo (`.#task-x.md`), y mientras estaba ahí
  fallaban todas las herramientas del espacio y una sesión nueva arrancaba sin reglas
  ni índice. Lo mismo pasaba con un enlace roto o un fichero sin permiso de lectura.
  Ahora los ficheros ocultos se saltan, y un fichero o una carpeta que no se puede leer
  sale como problema (`augmented-brain check`, la página Salud del panel) mientras el
  resto del espacio funciona. También se avisa de una carpeta como `tasks/` que es un
  enlace, en vez de que sus notas desaparezcan, y de una fecha de la cabecera que no
  sigue `YYYY-MM-DD`. La página Personas del panel enseña las personas de los demás
  espacios cuando uno no se puede abrir, y dice cuál.
- **`uninstall` quita solo lo suyo, y todo lo suyo.** Con `--all`, una carpeta de notas
  que era también la carpeta de trabajo se borraba entera, con los repositorios. Ahora
  solo se van las notas, y la carpeta solo si no queda nada más; una carpeta de notas que
  contiene una carpeta de trabajo, tu carpeta personal o una carpeta sin notas se queda
  entera, y el plan lo dice. `--config` solo borra una carpeta con un `config.toml`. Y
  `uninstall` para primero el acceso remoto y las sesiones abiertas para tareas: antes
  seguían funcionando sin guardia y sin el programa que sabe quitarlos. Al crear un
  espacio, ya no se acepta una carpeta de notas que contenga su carpeta de trabajo.
- **Claude recibe enteras las reglas comunes en cada sesión.** Iban al final de la
  primera parte del arranque, y en un espacio cargado (capturas largas de otros espacios,
  muchas fechas pendientes) ese final se cortaba: en un espacio real solo llegaba el 8 %.
  Ahora van en una parte propia, las capturas y las fechas se acortan a una línea cada
  una, y el arranque ocupa menos: el índice ya no lista las reglas que da enteras, el
  conocimiento compartido dice su carpeta una vez y la nota de `session start` es de una
  línea. `doctor` dice cuánto ocupan tus reglas en cada arranque, con las más largas.
- **Buscar secretos es unas 30 veces más rápido.** `check`, cada copia de seguridad y
  cada nota que se guarda buscaban secretos a unos 2,5 MB por segundo; con una docena de
  MB de notas, `check` tardaba más de un segundo. Ahora cada tipo de secreto tiene antes
  una prueba rápida, y su búsqueda completa solo corre si la prueba encuentra algo
  parecido: `check` tarda una décima de segundo o menos. Lo que se encuentra es
  exactamente lo mismo, y una prueba compara las dos formas con miles de textos.

## 0.21.0-beta

Publicada el 2026-11-13.

- **El guardia vuelve a tratar `doas` como root, como dice su guía.** `doas id` pasaba
  como si fuera solo `id`. Ahora `doas`, como `sudo`, se para salvo que ejecute el
  comando como otro usuario (`doas -u deploy …`), y una prueba vigila que ningún otro
  comando con regla propia pueda saltarse igual.
- **La copia de seguridad solo actúa en su propio repositorio.** Si la carpeta de notas
  perdía su `.git` (copiada o restaurada a mano, o borrado) y estaba dentro de otro
  repositorio de git, como tu carpeta de trabajo, la copia hacía commit y push en ese
  otro. Ahora se para, no toca nada y te dice que vuelvas a lanzar `augmented-brain
  backup setup`. Volver a una copia anterior hace lo mismo.
- **Claude ya no configura una copia en una dirección que le han dado.** En un espacio
  sin copia, una sola llamada a `backup_setup` con una dirección mandaba allí todas las
  notas, y otra vez al acabar cada sesión; la dirección podía venir de una página o un
  mensaje que Claude había leído. Ahora la herramienta solo crea el repositorio privado
  en tu cuenta de GitHub. Una copia en otro sitio la configuras tú, con
  `augmented-brain backup setup <url>` o en la página Copia de seguridad del panel.
- **Sin contraseñas en la dirección de una copia.** `backup setup` rechaza una dirección
  con una contraseña o un token, porque quedaba guardada en la configuración y dentro de
  la propia copia. Deja que git guarde el acceso (`gh auth setup-git`, o ssh). Si ya
  tienes una, `doctor` te dice cómo quitarla, y las copias ya no la llevan.
- **Compilado con un Go que aún recibe arreglos de seguridad.** Las versiones se
  compilaban con Go 1.25.0, que lleva 46 vulnerabilidades conocidas en la biblioteca de
  Go a las que el programa puede llegar (entre ellas, en el panel web, la red y el manejo
  de ficheros). Ahora se compilan con Go 1.26.11, y `golang.org/x/sys` pasa a la 0.50.0.
  Compilar desde el código necesita Go 1.26 o posterior. Instalar la próxima versión las
  cierra para ti.
- **Las vulnerabilidades se vigilan.** Con cada cambio y cada semana, la CI busca
  vulnerabilidades conocidas a las que el programa pueda llegar, en Linux, macOS y
  Windows; Dependabot propone versiones nuevas de módulos y acciones. `SECURITY.md` dice
  cómo avisar en privado de un problema de seguridad.

## 0.20.0-beta

Publicada el 2026-11-12.

- **El guardia no deja a un asistente lanzar un flujo de publicación.** `gh workflow run
  release` (o la misma llamada con `gh api`) saca una versión, como `gh release create`,
  así que es cosa tuya. Los demás flujos, como un despliegue, siguen pasando. Un flujo
  nombrado solo por su número pregunta antes.
- **Las tareas largas vuelven a leerse de una vez.** El diario crecía hasta que Claude no
  podía leer la tarea de una vez y tenía que leerla a trozos. Ahora, cuando una tarea pasa
  de 24 KB, sus entradas más antiguas del diario se mueven a un fichero en
  `archive/journals/`, y una línea del diario dice dónde; se quedan los últimos 8 KB de
  entradas, más o menos. No se pierde nada. `check` lo hace con las tareas que ya se
  pasan, `doctor` te avisa cuando hay alguna, y la copia de seguridad une una tarea que
  una máquina acortó mientras la otra escribía en ella. Una tarea aún demasiado larga,
  escrita a mano, se lee sin sus entradas más antiguas, con una línea que dice dónde están.
- **Trabajar en una tarea de otro espacio.** Desde una sesión de un espacio, Claude ya
  puede leer y escribir una tarea de otro cuando se lo pides: listar las tareas de ese
  espacio para encontrarla, añadir a su diario, marcar un paso, cambiar su siguiente paso
  o su estado. Antes, lo que decidías de una tarea del trabajo en una sesión personal
  había que pasarlo a mano. Lo que escribe allí acaba en `(from personal)`, nada se copia
  en este espacio, y cerrarla se deja a una sesión de ese espacio. Ese espacio se copia
  cuando termina la sesión.
- **`augmented-brain clean` quita lo que deja el trabajo con Claude Code.** Los worktrees
  que hizo Claude Code con su sesión terminada, los registros de git de worktrees cuya
  carpeta ya no existe y las carpetas temporales de sesiones que acabaron hace un día o
  más. Antes enseña la lista y pregunta; un worktree con cambios o commits propios solo se
  nombra. `doctor` avisa cuando hay algo que limpiar.
- **`doctor` nombra las sesiones de fondo que nadie usa y siguen en marcha.** Archivar
  una sesión en Claude Desktop no para su proceso. `doctor` nombra ahora las que
  terminaron o se archivaron, y las que no abrió ninguna tarea y llevan más de 12 horas
  paradas, cada una con el `claude stop` que la termina.

## 0.19.2-beta

Publicada el 2026-11-12.

- **Actualizar ya no revive las sesiones que archivaste.** En la 0.19.1, `update` (y
  `session restart --old`) relanzaba sesiones de fondo que habías archivado en Claude
  Desktop o claude.ai, que conservan su proceso. Ahora una sesión archivada o terminada
  se queda donde la dejaste: solo se para su augmented brain anterior, así que `doctor`
  ya no la cuenta. Lo mismo vale para cualquier sesión de fondo que `session start` no
  abrió para una tarea: si se archiva en Claude Desktop, a Claude no se le dice, así que
  no hay forma de saberlo.

## 0.19.1-beta

Publicada el 2026-11-12.

- **Una sesión puede cerrarse a sí misma.** `session stop <tarea> --when-idle` lanzada
  desde la sesión propia de la tarea esperaba a que esa sesión acabara su respuesta, y
  la sesión no podía acabar mientras la orden corría: se esperaban la una a la otra.
  Ahora la orden vuelve en el acto y un proceso en segundo plano espera y la cierra.
- **La sesión de una tarea te avisa al terminar.** Lo que escribe una sesión de fondo se
  queda ahí hasta que la abres, así que una CI terminada o una tarea aparcada podían
  pasar sin que te enteraras. Su primer mensaje ahora le pide mandarte también una
  notificación.

## 0.19.0-beta

Publicada el 2026-11-12.

- **`watch pr --task` sigue vigilando aunque su sesión ya no esté.** La vigilancia corre
  en un proceso propio, así que una sesión que se cierra, se reinicia o Claude retira ya
  no se la lleva: el resultado llega igual a la tarea, y tus otras sesiones se enteran.
- **`remote status` nombra al vigilante.** En Linux añade una línea sobre el vigilante
  que devuelve el acceso remoto cuando el servidor archiva su sesión: si está en marcha,
  cuánto hace que miró por última vez y qué hacer si está parado o su última vuelta
  falló. `remote install` dice que lo deja en marcha, y `doctor` avisa cuando falla.
- **El instalador ya no espera sin límite a la app de escritorio.** Si su descarga se
  atasca, en Linux la deja a los 8 minutos (`AB_DESKTOP_TIMEOUT` lo cambia), lo dice y
  termina la instalación sin la app; en macOS deja una descarga que se queda por debajo
  de 1 KB por segundo durante un minuto.
- **La sesión de una tarea que Claude paró vuelve con su conversación.** Claude para una
  sesión en segundo plano que lleva horas sin usarse (y todas cuando se reinicia su
  servicio en segundo plano), y claude.ai la enseña entonces desconectada, sin forma de
  seguir. `augmented-brain session start` con su tarea ahora la trae de vuelta (`claude
  respawn`): la misma sesión, con toda su conversación, otra vez conectada. `session
  list` vuelve a llamarla retirada (con Claude Code 2.1.322 decía «ended») y dice cómo
  traerla de vuelta.
- **Actualizar ya no pide cerrar Claude Desktop.** `session restart`, `--old` y `update`
  ponen ahora al día una sesión de Claude Desktop o de un terminal sin cerrarla: solo se
  para su servidor de augmented brain, y Claude Code lo arranca otra vez con el programa
  nuevo la próxima vez que la sesión lo usa. Solo con la sesión quieta; Linux y macOS
  (en Windows, ciérrala y ábrela como antes). `doctor` lo dice también.
- **`augmented-brain watch pr N` espera a una pull request y dice cómo ha terminado.**
  Termina cuando la pull request se mezcla o se cierra, falla un check obligatorio,
  pasan todos los obligatorios o pasan 3 horas, y nunca se queda esperando ante una
  respuesta que no entiende. Con `--task` apunta el resultado en la tarea, para que tus
  otras sesiones se enteren aunque la sesión que la lanzó ya no esté. Las sesiones de
  tareas y las reglas comunes la usan ahora en vez de bucles propios, que a veces nunca
  avisaban.

## 0.18.0-beta

Publicada el 2026-11-12.

- **Actualizar reinicia las sesiones que siguen con el programa viejo.** Después de
  actualizar, `augmented-brain update` reinicia, una a una, las sesiones de Claude
  quietas que siguen con el augmented brain viejo, con la misma conversación: la sesión
  de una tarea (`claude respawn`) y las del acceso remoto (su servicio, solo si todas sus
  sesiones están quietas, y después de sacar lo demás que haya dentro). Una sesión que
  está respondiendo se vuelve a mirar justo antes y se deja como está. Las de Claude
  Desktop también se dejan, y dice por qué: ciérralas y ábrelas tú. `--no-restart`
  actualiza sin reiniciar ninguna. Funciona desde la actualización siguiente a esta
  versión: la que lleva a ella aún da el aviso de antes, y `augmented-brain session
  restart --old` lo hace a mano.
- **`augmented-brain session restart`** reinicia una sesión (por su tarea, su id o su
  nombre), o todas las que siguen con un programa anterior (`--old`). Con `--when-idle`
  espera a que la sesión acabe su respuesta, así que una sesión puede reiniciarse a sí
  misma justo después de aparcar su tarea.

## 0.17.4-beta

Publicada el 2026-11-11.

- **Reiniciar el acceso remoto ya no para las sesiones de tus tareas.** La sesión de una
  tarea abierta desde una sesión remota podía arrancar el servicio en segundo plano de
  Claude dentro del servicio del acceso remoto, y reiniciar ese servicio (a mano, con
  `remote install` o el vigilante) paraba con él todas las sesiones de tareas. Ahora
  `session start` lo arranca en un grupo propio, y el vigilante, `remote install` y
  `remote uninstall` sacan del servicio lo que no arrancó su servidor antes de
  reiniciarlo o pararlo. Si no pueden, lo dicen y lo dejan en marcha. Solo en Linux.

## 0.17.3-beta

Publicada el 2026-11-11.

- **La sesión de una tarea solo oye su tarea.** Una sesión abierta con `session start`
  recibía al empezar todos los avisos del espacio: fechas de otras tareas, la revisión
  semanal, capturas de otros espacios, sesiones por recuperar y otras sesiones que
  reiniciar. Ahora solo oye las fechas de su tarea. Lo que afecta a todo (una copia que
  falló, una versión nueva, el guardia) sigue llegando.
- **Una sesión con un programa viejo lo dice de sí misma.** Tras una actualización, el
  inicio de una sesión contaba las sesiones abiertas que seguían con el programa viejo,
  y se contaba a sí misma entre las «otras» cuando `/clear` le había dejado el viejo.
  Ahora te dice que es esta sesión la que hay que cerrar y abrir.

- **La sesión de una tarea que no puede trabajar lo dice.** Con el login de Claude Code
  caducado, `session start` abría la sesión igualmente: su primera respuesta era «Login
  reached its time limit», y `session list` seguía llamándola activa. Ahora `session
  start` comprueba el login antes de abrir nada, espera la primera respuesta (hasta un
  minuto) y, si esa respuesta es un error, cierra la sesión y dice qué hacer, como
  `claude auth login`. `session list` enseña como **fallida**, con el error, la sesión
  cuya última respuesta falló.
- **Cada sesión tiene su propia tarea activa.** El recordatorio de escribir en el diario,
  al final de una respuesta, nombraba la última tarea que había tocado cualquier sesión
  del espacio. Con dos ventanas en tareas distintas, a una se le pedía escribir en el
  diario de la otra. Ahora cada sesión guarda su propia tarea, y también la línea que
  una compactación añade al diario. Las sesiones abiertas antes de actualizar no reciben
  el recordatorio hasta que se reinician.
- **El acceso remoto vuelve cuando el servidor archiva su sesión.** Hasta ahora, cuando
  se archivaba la sesión de un servicio de acceso remoto (en claude.ai, por ejemplo), el
  servicio seguía en marcha sin nadie detrás, y nada lo recuperaba. En Linux, un
  vigilante mira ahora cada dos minutos y lo reinicia, con una sesión nueva del mismo
  nombre en unos diez minutos. Vuelve a lanzar `augmented-brain remote install` para
  tenerlo: `remote status` y `doctor` lo dicen.

## 0.17.2-beta

Publicada el 2026-11-11.

- **Ver qué cambió cada copia de seguridad, y volver a una.** En la página Copia de
  seguridad del panel, cada copia enseña las notas que añadió, cambió y quitó, con sus
  líneas. **Volver a esta copia** enseña antes qué cambiaría, pide una casilla y el
  nombre del espacio, y guarda antes lo que tenías como copia, así que se puede
  deshacer. Solo desde el panel de este ordenador; desde otro dispositivo la página solo
  enseña. Arreglar una nota estropeada o borrada ya no necesita git.
- **Cerrar la sesión de una tarea funciona siempre y dice qué hizo.** Claude retira una
  sesión de fondo que lleva horas sin uso: deja de correr, pero sigue en Claude Desktop y
  claude.ai. `session list` la daba por activa, `session stop` fallaba cuando el servicio
  de fondo de Claude también se había parado, y cerrar la tarea esperaba 30 minutos una
  respuesta que no llegaba. Ahora `session list` dice **retirada**, `session stop`
  arranca un momento el servicio de Claude para quitarla (o dice cómo hacerlo más
  tarde), y cerrar la tarea cierra en el acto una sesión retirada. `session stop
  --when-idle` también para las sesiones de versiones anteriores, y sin sesión dice «no
  hay nada que cerrar» en vez de callar; cuando lo lanza el cierre de una tarea, lo que
  hizo queda en `state/session-stop.log`.

## 0.17.1-beta

Publicada el 2026-11-10.

- **Cada página del panel dice qué es.** Unas palabras arriba de cada página, con un
  enlace a su parte de la guía, en tu idioma. Las que no tenían (Tareas, una tarea, una
  nota, Buscar, Salud) ya las tienen. Puedes ocultarlas en una página o en todas, y el
  panel lo recuerda en este ordenador.
- **Volver a una versión de la configuración pregunta antes.** En Versiones, **Volver a
  esta** ahora se despliega para decir qué hace, avisa si cambiarían las listas del
  guardia (con qué ganaría o perdería cada una) y pide marcar una casilla. La página dice
  además que de tus secretos están los nombres, nunca su valor, y que las versiones nunca
  van en la copia de seguridad.
- **Las sesiones cortadas se resuelven desde Hoy.** Cada una sale en Hoy con **Guardarlo
  en las notas** y **Dar por revisada**. La página Sesiones sale del menú, que era largo
  para quien empieza; Salud lleva a ella.
- **Una página Copia de seguridad en el panel.** Para cada espacio: si sus notas tienen
  copia en otro sitio (uno sin copia lo dice en rojo), las últimas copias y **Hacer una
  copia ahora**. Un espacio sin copia la configura en dos clics, en tu GitHub (con `gh`)
  o en un repositorio privado que ya tengas. Recuperar sigue siendo un comando, para un
  ordenador nuevo, y la página lo enseña. Desde otro dispositivo la página solo enseña.
- **Cerrar una tarea quita los worktrees que hicieron sus sesiones.** Una herramienta
  MCP nueva, `task_worktree`, crea el worktree de git de una tarea en cualquier
  repositorio del espacio, o apunta uno hecho de otra forma; al cerrar la tarea se quita
  cada uno que no tenga nada sin commitear ni sin subir, y se dice por qué se queda
  alguno. Las reglas comunes piden a toda sesión que la use. Antes, una sesión que hacía
  worktrees a mano los dejaba atrás.
- **Toda sesión sabe que puede abrir una sesión para una tarea.** En Linux, el inicio
  de cada sesión le cuenta ahora a Claude que existe `augmented-brain session start` y
  cómo usarlo. Antes solo lo decía la ayuda del comando, y una sesión llegó a decirle a
  su usuario que no había forma de hacerlo.
- **La sesión de una tarea empieza sola y se cierra del todo.** `session start` abre
  ahora una sesión de Claude en segundo plano (`claude --bg`) cuyo primer mensaje le
  pide leer su tarea y ponerse a ello: antes esperaba a que alguien le escribiera.
  `session stop` también la quita de Claude Desktop y claude.ai, y funciona desde
  cualquier carpeta. Dos tareas siguen sin compartir carpeta. Las sesiones abiertas por
  una versión anterior se siguen listando y cerrando.
- **La sesión de una tarea avisa a la sesión que la pidió cuando para.** Su primer
  mensaje lleva la dirección de esa sesión (la da Claude Code), así que avisa en una
  línea cuando la tarea se cierra o se aparca, o cuando te espera.
- **Cerrar una tarea cierra su sesión.** Si la tarea tiene una sesión propia,
  `task_close` hace que se cierre cuando termine su respuesta (`session stop
  --when-idle`, en segundo plano) y que salga de Claude Desktop y claude.ai, con su
  worktree si no se pierde nada.
- **Una tarea sin repositorio se abre en la carpeta del espacio.** Antes `session
  start` pedía una carpeta propia, de confianza para Claude, que un recién llegado no
  tiene forma de encontrar. Varias tareas así pueden compartirla.
- **Un repositorio bare dado con `--folder` recibe el worktree propio de la tarea.**
  Antes reusaba uno de los worktrees del repositorio, y la sesión podía abrirse sobre el
  código de otra rama.

## 0.17.0-beta

Publicada el 2026-11-10.

- **augmented brain pasa a beta.** Se usa a diario y se ha probado en Ubuntu, macOS y
  Windows 11, así que deja la fase alfa: el README, el aviso legal, la
  web, las guías y el instalador ya dicen beta. Nada más cambia: lo que tienes sigue
  funcionando, como antes. Una 0.16 instalada ve la 0.17.0-beta como más nueva y ofrece
  la actualización como siempre.

## 0.16.4-alpha

Publicada el 2026-11-10.

- **La prueba en navegadores de la CI ya no se cuelga.** Instalaba en cada ejecución
  los paquetes del sistema que necesita WebKit desde el espejo de Ubuntu, y cuatro
  ejecuciones del 9 de noviembre se quedaron sin tiempo cuando el espejo se volvió
  lentísimo. Ahora corre dentro de la imagen de Playwright, que ya los trae. El programa
  no cambia.

## 0.16.3-alpha

Publicada el 2026-11-09.

- **El README cuenta lo que se encuentra quien llega.** Una prueba con alguien nuevo (un
  agente que solo tenía el README, en Ubuntu y Windows recién instalados) tropezó en
  cuatro cosas, que ahora se dicen donde pasan: instalar git (un Ubuntu recién instalado
  no lo trae) y la app de escritorio en Linux piden tu contraseña, o en Windows permiso;
  los espacios toman el idioma que eliges (`work` en inglés); el comando funciona en una
  terminal nueva, donde `augmented-brain doctor` comprueba la instalación; y las primeras
  preguntas llegan después de que escribas algo. El PowerShell de Windows tiene su forma
  de `cd … && claude`.
- **Limitaciones conocidas: lo que se encuentra quien llega y no es nuestro.** Las
  pantallas del primer arranque de Claude Code (Enter a secas en «confiar en la carpeta»
  sale), el error rojo del hook de PowerShell en Windows, e instalar en Windows por ssh,
  donde el instalador no puede preguntar.
- **El instalador solo acepta un sí de verdad.** Sus preguntas tomaban cualquier
  respuesta menos «n» por un sí, así que una palabra suelta (alguien nuevo tecleó `cls`
  para ver la pantalla) abría Claude. Ahora vale Enter, sí o no; cualquier otra cosa
  vuelve a preguntar. Instalar Git y Claude Code en Windows, y Claude Code en Linux y
  macOS, enseña puntos mientras trabaja en vez de un minuto de silencio. Y, cuando ha
  cambiado el PATH, su último mensaje dice que la terminal que usaste todavía no
  encuentra `augmented-brain`, también cuando propone la app de escritorio.
- **`doctor`** ya no dice «1 versiones guardadas».
- **Una primera sesión con palabras sencillas.** La entrevista de la primera sesión
  saludaba con «bienvenido» antes de saber quién eras, y preguntaba a una diseñadora
  freelance por «perfiles de AWS que llegan a producción». Ahora saluda sin suponer el
  género, usa las palabras que usa el usuario y adapta los ejemplos de la pregunta 4 a
  la persona (una web publicada, los ficheros de un cliente; AWS y servidores solo a
  alguien técnico). La pista de `doctor` sobre la copia de seguridad explica qué es un
  repositorio privado y que Claude ayuda a crearlo.
- **Comprobar la sintaxis ya no se para.** `sh -n install.sh` (también `bash -n` y `-o
  noexec`) solo lee el script para ver si está bien escrito y no ejecuta nada, pero el
  guardia lo revisaba como si se ejecutara, y lo paraba cuando el mismo comando acababa
  de escribirlo o el script tenía algo que no deja pasar. Ahora pasa. Un `+n` después de
  `-n`, o una shell interactiva (`-i`), sigue contando como ejecutar el script.
- **La aritmética ya no pregunta.** `echo $(( $(date +%s)-1 ))`, lo normal para medir
  un tiempo, hacía preguntar al usuario: el guardia leía `$((…))` como un comando dentro
  de una subshell y tomaba la expresión por un programa que no podía conocer. Ahora solo
  se revisan los comandos de dentro (`$(date +%s)`), y se paran cuando toca.
  `systemd-run --version` y `--help`, que no arrancan nada, ya no cuentan como hacerse
  root.
- **Una red contra los falsos positivos.** Un corpus de comandos de trabajo normales
  (git de lectura, `sh -n`, `go test`, `gh pr checks`, tuberías, heredocs, bucles), con
  la forma de los de sesiones reales, pasa por el guardia en cada pull request: si
  alguno se para o pregunta, fallan las pruebas. Y el ensayo antes de una versión ahora
  reinicia la VM de Ubuntu después de `remote install` y comprueba, con el systemd de
  verdad, que el servicio vuelve con su PATH y su modo de permisos y que `session start`
  arranca una sesión.
- **El instalador también cumple la promesa.** Al terminar una instalación o una
  actualización seguía diciendo que el programa «puede cambiar»; ahora dice lo mismo que
  el README: puede tener errores, pero lo que tienes sigue funcionando.

## 0.16.2-alpha

Publicada el 2026-11-09.

- **Una tarea de un repositorio bare recibe un worktree propio.** `session start` elegía
  uno de los worktrees que ya tenía el repositorio, así que dos tareas podían caer en la
  misma carpeta (Claude sirve cada carpeta una vez, y la segunda no arrancaba) o una
  sesión podía arrancar sobre código viejo. Ahora trae origin y crea `<repo>-<tarea>` en
  una rama nueva con el nombre de la tarea, desde la rama por defecto tal como está, y la
  vuelve a usar la próxima vez. `session stop` lo quita con su rama cuando no tiene nada
  que no esté en el remoto, y si no, lo deja. Las sesiones que terminan sin `session
  stop` (un reinicio, una sesión cerrada desde Claude Desktop) se barren: el próximo
  `session start` y `doctor` quitan sus worktrees sin nada propio, `task_close` quita el
  de la tarea, y `doctor` avisa de uno que se quede con trabajo dentro. Solo se tocan los
  worktrees que creó `session start`. Elegir un worktree existente queda para `--folder`
  con un repositorio bare.
- **`session start` elige el worktree de la rama por defecto.** Para un repositorio bare
  cogía el primer worktree de confianza por nombre, y desde la 0.16.1 todos los
  worktrees de un repositorio de confianza cuentan como de confianza, así que una sesión
  podía abrirse en una rama de trabajo que había quedado olvidada. Ahora prefiere el
  worktree de la rama por defecto, y después uno con su nombre (`site-main`). Su
  mensaje y las guías ya no dicen que la sesión empieza leyendo su tarea por su cuenta:
  te espera, y lee su tarea en cuanto le escribes.

## 0.16.1-alpha

Publicada el 2026-11-09.

- **`session start` reconoce un worktree de confianza.** Claude guarda la confianza de
  un worktree de git con su repositorio principal, así que, después de aceptar la
  pregunta en un worktree, `session start` seguía diciendo que la carpeta no era de
  confianza y se negaba. Ahora mira también ahí.
- **Una tarea cuyo repositorio es bare recibe una sesión en uno de sus worktrees.**
  `session start` se saltaba un repositorio bare pero luego no encontraba carpeta, así
  que había que darle una con `--folder`. Ahora elige uno de los worktrees del
  repositorio dentro de las carpetas de trabajo del espacio, primero uno en el que Claude
  ya confíe.

## 0.16.0-alpha

Publicada el 2026-11-09.

- **Acceso remoto en macOS y Windows.** `augmented-brain remote install`, `status` y
  `uninstall` ya funcionan también ahí: un LaunchAgent en macOS, una tarea del
  Programador de tareas en Windows (sin ventana, sin administrador). En los dos arranca
  cuando entras en tu sesión y otra vez solo si se para; tras reiniciar, entra una vez.
  Sus errores van a un fichero que dice `status`. `session start` sigue siendo solo de
  Linux.
- **Una página de limitaciones conocidas.** Lo que augmented brain todavía no sabe
  hacer, o hace solo en parte, cada cosa con qué hacer en su lugar: solo Claude Code,
  PowerShell en Windows, el acceso remoto, lo que se comprueba a mano en un Mac y lo que
  el guardia no ve.
- **Una sesión remota encuentra sus programas tras reiniciar.** systemd no lee el perfil
  de tu shell, así que una sesión abierta con `remote` no encontraba ni `claude` ni
  `augmented-brain`, y `session start` fallaba desde ella. Ahora `remote install` escribe
  en cada servicio un PATH con las carpetas de los dos, `session start` lo pasa, y los dos
  buscan `claude` donde lo deja su instalador cuando el PATH no lleva a él. `remote status`
  y `doctor` dicen que vuelvas a lanzar `remote install` para un servicio escrito antes.
  `session start` además se salta un repositorio bare al elegir la carpeta de la tarea:
  no tiene ficheros y Claude no confía en él.
- **El guardia ve unas cuantas formas más de esquivarlo.** Un script que un comando
  escribe y luego ejecuta en la misma línea (`echo '…' > x.sh && bash x.sh`) se revisa tal
  como quedará, y cuando el guardia no puede saber qué se escribió en él (`curl -o x.sh …
  && sh x.sh`), te pregunta. Tus alias de git cuentan como lo que quieren decir (`git ci`
  por `git commit`), `env -S '…'` se lee, y un contenedor al que se le da la máquina
  entera (`docker run --privileged`, `-v /:/host`, `--pid=host`) cuenta como hacerse root.
- **La web enseña una semana con él.** La demo de la portada es ahora una semana: una
  tarea abierta el lunes, una fecha de revisión que sale el martes en otra sesión, una
  idea al buzón y un push que para el guardia el miércoles, y la revisión semanal el
  viernes. Unos botones saltan a cada día. La portada también cuenta el acceso remoto,
  la sesión por tarea y las versiones de la configuración, con sus comandos, y ya no
  promete adaptadores para otros asistentes.

- **Lo que tienes sigue funcionando.** El README, el aviso legal y la web ya no dicen que
  el formato y los comandos pueden cambiar: cada cambio en cómo se guardan las notas o la
  configuración llega con el paso que pone al día las tuyas, y un comando, un ajuste o una
  herramienta que cambia de nombre sigue funcionando con el viejo.
- **Con un solo espacio, guardar a una persona ya no pregunta dónde.** El programa ya la
  guardaba en el único espacio, pero el texto que lee Claude le decía que preguntara
  siempre, así que una primera sesión preguntaba «¿en qué espacios?» con uno solo y no
  la guardaba. Ahora dice que con un solo espacio no hay nada que preguntar.

## 0.15.0-alpha

Publicada el 2026-11-08.

- **Una sesión por tarea, desde cualquier sitio.** `augmented-brain session start <tarea>`
  abre una sesión remota propia para una tarea: sale en Claude Desktop y claude.ai con el
  nombre de la tarea, en su carpeta, y empieza leyéndola. La sesión de la puerta de un
  espacio no puede abrir sesiones ella sola, pero sí lanzar esto, así que desde otro
  ordenador le pides «ábreme una sesión para la tarea de la web» y tienes una por tarea,
  también tras un reinicio, cuando solo vuelven las puertas. `session stop` y `session
  list` las cierran y las listan. La primera vez en una carpeta te dice cómo hacer que
  Claude confíe en ella: el servidor de Claude solo arranca en una carpeta de confianza
  ella misma, y sirve cada carpeta una sola vez. Solo en Linux, como `remote`.

## 0.14.0-alpha

Publicada el 2026-11-08.

- **Las palabras de más se dicen, nunca se ignoran.** `space`, `check`, `doctor`, `mcp`,
  `version` y `help` ignoraban lo que venía detrás, así que una errata como `space ad x`
  solo enseñaba el espacio. Ahora dicen lo que no esperaban, como los demás comandos.
  `panel` acepta también `-no-browser` con un solo guion. En Windows, los mensajes nuevos
  del instalador sobre descargas fallidas salían con las tildes rotas; ya no.
- **Un `guard.toml` que no se puede leer pregunta antes de commits, pushes y merges.** Las
  guías lo decían, pero solo preguntaban `aws` y `ssh`: con `guard.toml` roto, un push a un
  repositorio donde Claude puede hacer push pasaba, y los repositorios que nada puede tocar
  dejaban de estar protegidos. Ahora cada commit, push o merge que las demás listas dejarían
  pasar te pregunta antes, y dice por qué, hasta que se arregla el fichero.
- **Las fases saltadas quedan escritas, y una tarea cerrada sigue cerrada.** Una tarea
  podía saltarse fases, o cerrarse dos veces pisando el resultado con el que se cerró, y
  nada lo decía. Ahora saltarse fases se sigue pudiendo, y el diario dice cuáles; cerrar
  una tarea ya cerrada se rechaza; y reabrirla pide un motivo (`reopen` en
  `task_update`), que va al diario. Desde el panel, elegir un estado nuevo para una tarea
  cerrada es ese motivo.
- **La falta de copia de seguridad se dice claro.** Nada avisaba cuando un espacio no
  tenía copia de seguridad. Ahora `doctor` lo dice en cada espacio, con cómo
  configurarla; `update` avisa cuando sigue sin una copia a la que volver; y
  `uninstall --all` avisa de que las notas sin copia se perderán para siempre.
- **Fusionar desde la carpeta del propio repositorio funciona.** Claude Code quita un
  `cd` a la carpeta en la que ya está la sesión antes de que el guardia vea el comando,
  así que `cd <repo> && gh pr merge` escrito ahí llegaba como un `gh pr merge` a secas y
  se paraba. Ahora el guardia acepta también el repositorio que nombra el propio comando
  (`-R dueño/nombre`, o la dirección de la pull request) cuando es el de esa carpeta, y
  su mensaje lo dice.
- **`remote install` sin systemd no cambia nada.** En una máquina sin los servicios de
  usuario de systemd (un contenedor, WSL sin systemd) escribía los servicios y encendía
  el acceso remoto antes de que systemd los rechazara, y después `doctor` lo daba por
  roto. Ahora pregunta antes a systemd y se para ahí, diciendo por qué; y el acceso
  remoto solo se enciende cuando systemd ha aceptado los servicios.
- **La página Guardia enseña qué cambió y avisa donde importa.** Cuando las listas del
  guardia cambian fuera de la página, ahora enseña lo añadido y lo quitado, lista por
  lista, desde las que aceptaste por última vez, antes de que las aceptes. La lista
  donde Claude hace commit y push sin preguntar lleva un aviso, y añadir a ella te pide
  marcar que lo entiendes; quitar un repositorio intocable y añadir una excepción de root
  dicen lo que permiten.
- **Un llavero al que no se puede preguntar ya no cuenta como «falta».** En Linux sin
  sesión de escritorio, `secret-tool` falla igual que cuando el secreto no está, así que
  `restore` y la página Secretos del panel te pedían guardar otra vez secretos que ya
  tenías. Ahora no poder preguntar es «no se ha podido comprobar», en Linux y en macOS
  (un llavero bloqueado), y `restore` nombra también esos secretos, cuando antes, sin
  llavero (Windows), no decía nada.
- **La copia de seguridad ya no se queda colgada con la red a medias.** git no tenía
  tiempo máximo, y una copia mantiene un bloqueo mientras corre: una colgada (la del
  final de una sesión, en segundo plano) hacía esperar detrás a todas las siguientes,
  también a la que hace `update` antes de actualizar. Ahora cada llamada a git de una
  copia o una restauración se para tras 3 minutos sin respuesta (y por https, con una
  transferencia de menos de 1 KB por segundo durante un minuto), y una copia espera
  como mucho 10 minutos a otra; las dos dicen por qué.
- **Volver atrás funciona con la configuración rota.** `config history` y `config
  restore` no arrancaban si `config.toml` no se podía leer, que es justo cuando volver a
  una versión ayuda. Ahora trabajan con los ficheros tal como están, y `doctor` te lleva
  a ellos cuando la configuración está rota.
- **Una instalación cortada a medias se puede repetir.** `init` escribía la
  configuración tras el primer espacio y después añadía el segundo: si se cortaba entre
  medias (Ctrl+C, una carpeta que no podía crear), dejaba una configuración sin
  `personal`, y el instalador, al ver una configuración, ya no volvía a lanzar `init`.
  Ahora `init` crea primero las carpetas de todos los espacios y escribe la configuración
  una sola vez, al final.
- **Una actualización cuya descarga falla ya no parece hecha.** `augmented-brain update`
  pasaba el instalador de GitHub directamente a `sh`: cuando GitHub respondía 504, como
  pasó durante más de una hora el 8 de noviembre, `sh` recibía un script vacío, la
  actualización «funcionaba» y no había cambiado nada. Ahora descarga antes el
  instalador, mira cómo acaba y comprueba después que el programa es la versión nueva; si
  no, lo dice y acaba con error. En Windows, el instalador también le cuenta ahora su
  fallo a `update`.
- **Las descargas se reintentan, también por la API de GitHub.** Los instaladores
  (`install.sh`, `install.ps1`) y `update` intentan cada fichero tres veces, y cuando
  falla la dirección de siempre de GitHub toman el mismo fichero por su API, que el 8 de
  noviembre siguió funcionando. Si falla todo, lo dicen, en tu idioma, y no instalan
  nada.

## 0.13.0-alpha

Publicada el 2026-11-08.

- **Tu configuración guarda sus 10 últimas versiones.** Una lista del guardia vaciada sin
  querer, un espacio que apunta a la carpeta que no es: hasta ahora no había vuelta
  atrás. Cada cambio de `config.toml`, `guard.toml`, `remote.toml`, `session.toml`, el
  perfil o los nombres de tus secretos se guarda ahora como una versión, con quién lo hizo
  (el panel, un comando, el asistente y su herramienta, o a mano), solo en este ordenador
  y nunca en la copia de seguridad. La nueva página Versiones del panel enseña qué cambió
  cada una y vuelve a una (solo desde este ordenador: desde otro dispositivo solo enseña);
  también `augmented-brain config history` y `config restore`. Volver guarda antes como
  versión la configuración actual, y rechaza una versión que el programa no podría leer.
  Un comando nunca acepta por ti listas nuevas del guardia: el guardia pregunta hasta que
  lo hagas tú. `doctor` dice cuántas versiones se guardan.
- **Un inicio de sesión más corto.** Cada sesión empezaba con unos 60.000 caracteres de
  memoria; quitando piezas una a una y pasando las mismas peticiones, la mayoría no
  cambiaban nada en la primera respuesta. Ahora cada tarea viva del índice del inicio va
  sin su resumen, y con su siguiente paso (los primeros 120 caracteres) solo si espera a
  ti: Claude lee una tarea antes de trabajar en ella. Las referencias y lecciones
  compartidas salen con su título y su fichero, sin su resumen. `MEMORY.md` conserva todo
  el detalle.

## 0.12.0-alpha

Publicada el 2026-11-08.

- **«¿olvidado?» solo en un repositorio con trabajo pendiente.** La página Repositorios
  del panel marcaba «¿olvidado?» un repositorio limpio solo porque las tareas que lo
  nombran estaban todas aparcadas. Ahora, como en Hoy, solo lo marca si tiene cambios sin
  commit o commits sin subir.
- **Las sesiones se enteran de lo que cambian las demás.** Una sesión lee el índice de
  tareas una vez, al empezar; otra sesión, el panel o una edición a mano pueden cerrar una
  tarea un minuto después. Ahora, antes de que Claude responda a cada mensaje, augmented
  brain le dice qué tareas han cambiado fuera de su sesión desde la última vez que miró
  (estado, siguiente paso, a quién espera; y cualquier cambio en una tarea con la que está
  trabajando), para que las vuelva a leer en vez de actuar sobre lo que leyó hace horas.
  Una entrada de diario de otra sesión en una tarea que no ha tocado no es noticia, y sus
  propias escrituras nunca lo son. El mismo aviso llega al final de la respuesta de
  cualquier herramienta de augmented brain, así que un trabajo largo también se entera.
  Tarda menos de un milisegundo, con un hook nuevo (`user-prompt-submit`); un programa más
  viejo que el plugin simplemente no dice nada.
- **Manda algo a otro espacio.** `capture` acepta `space`: lo que se decide en un espacio
  pero hay que hacer en otro va al buzón de ese espacio, marcado con su origen, y sale al
  empezar cada sesión allí hasta que se hace. Una herramienta nueva, `capture_done`, quita
  una captura del buzón sin esperar a la revisión semanal. El buzón del panel dice de
  dónde viene cada una.
- **Cerrar una tarea dice qué fechas para revisar deja abiertas.** Siguen saliendo al
  empezar la sesión en su día, como antes; ahora `task_close` lo dice.
- **`panel remote` ya no para el panel que tienes abierto.** El panel en marcha empieza a
  responder también por tu red de Tailscale, con la misma clave, así que las páginas
  abiertas en el navegador siguen funcionando. Si publicarlo falla, vuelve a solo local.
- **Un servicio de acceso remoto que falla dice por qué.** Sus errores van ahora al
  registro del sistema (`journalctl --user -u augmented-brain-remote-<espacio>`).
  `remote status` y `doctor` te dicen que vuelvas a lanzar `augmented-brain remote install`
  para poner al día un servicio instalado por una versión anterior.

## 0.11.0-alpha

Publicada el 2026-11-07.

- **Abre el panel desde el móvil u otro ordenador.** Un comando nuevo,
  `augmented-brain panel remote`, publica el panel en tu propia red de
  [Tailscale](https://tailscale.com) y escribe su dirección y un código QR. Solo tus
  dispositivos llegan a él, y solo entra tu cuenta de Tailscale; la dirección deja de
  funcionar cuando el panel se para, y una que se quede colgada se quita en el siguiente
  arranque. Tailscale es opcional: sin él, el comando explica qué es y cómo conseguirlo, y
  lo mismo para HTTPS en tu red y, en Linux, para dejar publicar a tu usuario. `doctor`
  tiene una línea sobre esto en cuanto lo has usado. Guía nueva: «El panel desde otro
  dispositivo». El código QR usa `rsc.io/qr` (licencia BSD).
- **El panel en el móvil.** En una pantalla estrecha, la barra lateral pasa a ser una sola
  barra arriba (logo, un botón de menú que dice dónde estás, el espacio) y las secciones
  se abren debajo como una lista, con el buscador; el perfil y el pie van al final de la
  página. El pie dice cuándo el panel está abierto también en tus dispositivos de
  Tailscale.
## 0.10.0-alpha

Publicada el 2026-11-07.

- **El acceso remoto arranca donde trabajas.** La sesión de cada espacio arranca ahora en
  la primera carpeta de trabajo del espacio, no en una carpeta nueva dentro de la
  configuración. Si ya usas Claude ahí, ya confía en ella y no hay nada más que aceptar.
  Un ajuste nuevo, `folders` en `remote.toml`, elige otra carpeta dentro del espacio. Solo
  un espacio sin carpetas de trabajo sigue teniendo una propia. Vuelve a lanzar
  `augmented-brain remote install` para mover un servicio que ya tengas.
- **`update` hace las comprobaciones de alrededor.** Antes de una versión nueva, revisa la
  instalación (y enseña lo que encuentre) y hace la copia de seguridad de cada espacio que
  la tenga; si falla una copia, no actualiza nada (`--force` actualiza igualmente). Después, dice cuántas sesiones de
  Claude abiertas siguen con la versión vieja y qué tarea está activa en cada espacio,
  para aparcarla antes de reiniciar Claude.

## 0.9.0-alpha

Publicada el 2026-11-06.

- **Un nombre y una personalidad para tu asistente.** La página Perfil del panel tiene
  una parte nueva, **Tu asistente**, y `profile_save` dos campos nuevos,
  `assistant_name` y `assistant_personality`. Cada sesión empieza con ellos; cambian cómo
  habla Claude, nunca las reglas, el guardia ni su honestidad. Con nombre, los correos
  que Claude escribe en tu nombre van firmados con él y, debajo, una línea que añade el
  programa y que no se puede quitar, como «asistente de Ana (IA, Claude)». Viven en una
  sección nueva de `profile.md`; las versiones anteriores la conservan como texto.
  Además, `profile_save` ya no borra lo que no se le manda: una parte que no se manda
  conserva lo que tiene, y una vacía se borra.
- **Las reglas y el conocimiento se pueden cambiar y retirar, y nunca se duplican sin
  que nadie lo sepa.** Guardar una regla, referencia, lección o área con un título que
  ya existe creaba una segunda copia («-2») y se cargaban las dos; ahora no se crea
  nada, y Claude recibe el id. `rule_new` y `knowledge_new` aceptan un `id` para cambiar
  una; la versión sustituida se guarda en `archive/`. Una herramienta nueva,
  `note_retire`, pasa una regla, referencia o lección a `archive/` con el motivo y qué
  la sustituye: se conserva, pero una regla retirada deja de cargarse. Sin campos nuevos
  en las notas, así que las versiones anteriores las leen igual.
- **Saber qué modelo responde.** Un ajuste nuevo, `preferred_model` en un fichero nuevo,
  `session.toml` (o en la página Guardia del panel): si una sesión responde con otro
  modelo, Claude te lo dice, al empezar si Claude Code lo nombra y si no después de una
  respuesta (en una sesión nueva, como tarde la segunda), una vez por sesión y modelo. Nunca cambia el modelo por su
  cuenta. Vacío por defecto: no se comprueba nada.
- **Tras una compactación, el resumen no se toma como un hecho.** Antes se le pedía a
  Claude escribir el diario desde el resumen; ahora se le pide comprobar antes de afirmar
  algo de antes, y decirte que la sesión se ha compactado y proponerte aparcar la tarea y
  seguir en una sesión nueva.

- **Repositorios que Claude nunca toca, y un guardia que Claude no puede aflojar.** Una
  lista nueva de **repositorios intocables** (`untouchable_repos` en un fichero nuevo,
  `guard.toml`) donde el guardia deniega commit, push y fusionar una pull request, digan
  lo que digan `git_allowed_repos` y `git_ask_repos`. Una página **Guardia** nueva en el
  panel muestra y cambia todas las listas a las que responde el guardia (repositorios
  intocables y permitidos, excepciones de root con su fecha de fin, perfiles de
  producción, máquinas intocables), respetando tus comentarios; quitar un repositorio
  intocable o añadir una excepción de root te pide escribir su nombre. Para que esas
  listas sigan siendo tuyas: el guardia ahora también pregunta antes de escribir en
  `guard.toml`, `secrets.toml` y `remote.toml`; deniega que Claude lea `panel.json` (la
  clave del panel) o llame al panel desde un comando; y guarda un sello de sus listas, de
  modo que si algo que no es el panel ni el inicio de una sesión las cambió, un push o
  merge que las listas permiten pregunta antes, y `doctor` y la página Guardia lo dicen
  hasta que las aceptes. Las preguntas de un push o un merge ahora nombran la rama y
  adónde lleva el remoto (sin contraseñas). `doctor` avisa de un `guard.toml` ilegible y
  de un repositorio que es intocable y está también en otra lista. Una sesión que aún
  ejecuta una versión anterior no hace cumplir `guard.toml`. Un script que Claude escriba
  en línea todavía puede editar los ficheros: se nota, no se impide. El hook del plugin
  ahora también escucha `Read` y `Grep`: actualiza el plugin junto con el programa.

- **Personas compartidas entre espacios, desde el panel.** La misma persona puede estar
  ahora en varios espacios (un cliente que también es amigo). Cada espacio guarda su
  propia nota de ella, con el mismo id, y solo tiene lo que quieres que se vea allí; en
  disco no cambia nada, así que las versiones anteriores leen los ficheros como siempre.
  El panel lista a cada persona una vez, con una etiqueta por espacio, y su página es un
  solo formulario: un papel y otros nombres por espacio, y una lista de detalles con una
  casilla por espacio. Un detalle que no marcas para un espacio no se escribe nunca allí,
  así que algo personal no llega a un fichero de trabajo ni a su copia de seguridad. La
  herramienta `person_save` de Claude tiene un parámetro nuevo, `spaces`: con varios
  espacios y ninguno indicado, te pregunta dónde guardar en vez de adivinar. Dos notas
  escritas hoy con el mismo id (un párrafo cada una) salen como una sola ficha, cada
  párrafo un detalle marcado en su propio espacio.

- **Un aviso antes de que una ventana se quede sin memoria.** A veces el proceso que
  lleva las sesiones de Claude de una ventana (el host de extensiones de VS Code, o el
  propio Claude en una terminal) crece sin parar, de su medio gigabyte de siempre a
  muchos, hasta que el sistema lo mata con todas las sesiones de la ventana. Ahora,
  después de cada respuesta, el hook Stop mira su memoria y, a partir de 2 GB (luego 4 y
  8 GB, una vez cada uno), Claude te avisa y te propone aparcar la tarea y seguir en una
  ventana nueva. `doctor` también lo dice, para cada ventana de Claude del ordenador. En
  Linux y macOS; añade una fracción de milisegundo. Mira «Si algo falla», «La ventana usa
  mucha memoria».
- Las páginas de inicio enseñan el panel: una imagen de su página Hoy, para qué sirve y
  un enlace a su guía, con un enlace Panel en el menú de arriba.
- El panel dice «1 aparcada» en español, en singular, en vez de «1 aparcadas».
- **Acceso remoto: Claude accesible desde otro ordenador, también tras reiniciar.**
  `augmented-brain remote install` prepara un servicio por espacio que mantiene en marcha
  `claude remote-control`, para que puedas conectarte a esta máquina desde claude.ai/code o
  Claude Desktop (elige el entorno `<nombre del ordenador>-<espacio>`). Cada sesión empieza
  en una carpeta de su espacio, así que sus notas y reglas son las de ese espacio. `remote
  status` y `doctor` dicen si funciona, si Claude confía en su carpeta y si el «linger»
  está activado; `remote uninstall` lo quita y no borra nada más. Claude tiene que confiar
  en cada carpeta (ábrela una vez con `claude`) y el linger necesita un comando como
  administrador: `install` escribe los dos, no los lanza. Los ajustes, en el nuevo
  `remote.toml`. Solo en Linux por ahora. Mira Acceso remoto.

## 0.8.0-alpha

Publicada el 2026-11-04.

- **`space add` ya no acepta `--language`.** Nunca hizo nada: el idioma es el mismo
  para todos los espacios de un ordenador, el ajuste `language` que pone `init`. Un
  script que aún lo pase recibe ahora un error que lo nombra.
- Un sitio de documentación, en inglés y español, en `guide/` de la web: veinte páginas,
  de los primeros pasos a qué hacer si algo falla, con una referencia de cada comando y
  opción, herramienta MCP y ajuste de `config.toml`. Los tests fallan si falta alguno en
  la referencia de cualquiera de los dos idiomas.
- Una sola lista de comandos, la que usan la ayuda y esos tests. Todos los comandos
  funcionan como antes.
- **Todos los mensajes salen en tu idioma.** «Ajustes desconocidos», «lo escribió un
  augmented brain más nuevo», lo que está mal en `config.toml`, un paso fallido a un
  formato nuevo, el uso del comando `hook` y los errores del servidor MCP ahora salen
  también en español: en el `language` de la configuración, o en el del sistema mientras
  no se pueda leer la configuración.
- Los motivos del guardia, que Claude lee y tú ves cuando pregunta, siguen todos tu
  `language`. Hasta ahora solo lo hacían los de fusionar una pull request, junto a los
  demás en inglés.
- El guardia ya no toma el texto que se pasa a `gh pr merge --body` o `--subject` (o a
  `glab mr merge --message`) como parte del comando: una dirección o un `--admin`
  escritos ahí no cambian lo que es la fusión. Un `gh pr merge` escrito en el cuerpo de
  una pull request o en un mensaje de commit ya no era una fusión; ahora los tests lo
  comprueban.
- **Un agujero del guardia, cerrado.** `gh pr merge -m` (`--merge`, que no lleva valor)
  hacía que el guardia se saltara la palabra siguiente, así que `gh pr merge -m <pull
  request de otro repositorio>` pasaba en un repositorio donde fusionar está permitido.
  Ahora se rechaza, como cualquier fusión que nombre un repositorio distinto de aquel en
  el que se lanza.
- CI para una ejecución antigua cuando un push más nuevo a la misma rama o pull request
  la sustituye (nunca en `main`), y lanza las comprobaciones del instalador de dos en
  dos, así que los trabajos de macOS ya no esperan máquinas hasta que se cancelan.
- `compat-check.sh` lanza las versiones anteriores en inglés, así que las palabras que
  busca están ahí sea cual sea el idioma de la máquina.

## 0.7.0-alpha

Publicada el 2026-11-03.

- El panel dice «1 fichero cambiado» y «1 commit sin subir», no «1 ficheros», «1
  commits».
- El panel tiene una página **Repositorios**, un mapa de tus repositorios: cada
  repositorio git de las carpetas de trabajo de cada espacio (hasta tres carpetas más
  abajo), agrupados por espacio, primero los que tienen trabajo pendiente. Cada uno dice
  su rama, adónde sube (sin usuario ni contraseña), los ficheros cambiados, los commits
  sin subir, las tareas abiertas que lo nombran y una línea tuya sobre qué es, que
  escribes ahí mismo.
- Esa línea se guarda en las notas del espacio, en la referencia «Repositorios»
  (`knowledge/ref-repositories.md`), así que la copia de seguridad la guarda y las
  versiones anteriores la leen como cualquier otra referencia. La nueva herramienta MCP
  `repo_describe` deja que Claude también la escriba.
- El bloque Repositorios de Hoy enlaza con la página nueva, y pide describir un
  repositorio que aún no tiene línea.
- El panel tiene una página **Ayuda**: enlaces a las preguntas y las guías de la web, en
  tu idioma, y enlaces para avisar de un problema o proponer una idea en GitHub. El
  enlace de problema lanza la comprobación de salud al pulsarlo y abre el formulario de
  GitHub con la versión, el sistema y esa comprobación ya puestos, sin lo personal
  (carpeta de inicio, carpetas de notas y de trabajo, correos, nombres de espacios,
  máquinas intocables, perfiles de AWS de producción, líneas que parecen un secreto). No
  se envía nada hasta que pulsas el botón de enviar de GitHub, aunque el texto llega a
  GitHub en la dirección en cuanto se abre el formulario.
- Formularios de incidencia en GitHub para un problema y para una idea, y un enlace a
  las preguntas.
- **Fusionar una pull request es un push.** `gh pr merge`, `glab mr merge` y `glab mr
  accept` siguen ahora `git_allowed_repos` y `git_ask_repos`, como `git push`: pasan en
  un repositorio donde Claude puede subir, preguntan en uno donde pregunta y se bloquean
  en el resto, como antes. Con `main` protegida para que los cambios solo entren por una
  pull request, ya no hace falta lanzar la fusión a mano. gh y glab no tienen `-C`, así
  que el comando nombra el repositorio con un `cd`, igual que un push lo hace con `git
  -C`: `cd <repo> && gh pr merge 12`. La carpeta de la sesión por sí sola no cuenta. Un
  repositorio que nombre el comando (`-R`, `GH_REPO`, la dirección de la pull request)
  tiene que ser uno de los remotos de ese repositorio, o la fusión se bloquea. `gh pr
  merge --admin`, que se salta la protección de la rama, siempre pregunta. Las versiones
  (`gh release create`, …) siguen siendo cosa tuya.

## 0.6.1-alpha

Publicada el 2026-11-03.

De la 0.6.0 en una máquina real: los programas anteriores a la 0.6.0 rechazan un ajuste
de `config.toml` que no conocen, y la 0.6.0 añadió uno. Cada sesión de Claude abierta
desde antes de actualizar se quedó con el programa viejo y perdió sus herramientas de
augmented brain.

- Los nombres de los secretos viven en un fichero propio, `secrets.toml`, que los
  programas anteriores nunca leen. La lista que la 0.6.0 dejó en `config.toml` pasa ahí
  al empezar una sesión o con `check`, y la copia de seguridad lleva el fichero, como
  lleva el perfil.
- Una configuración de un programa más nuevo, con ajustes que este no conoce, dice que
  actualices, no que el fichero está mal.
- `doctor` y el inicio de sesión dicen cuántas sesiones de Claude de este ordenador
  siguen con un augmented brain anterior, y que las cierres y las vuelvas a abrir. El
  servidor de cada sesión apunta su versión al arrancar; en Linux también se encuentran
  las de versiones anteriores.
- Una restauración nombra los secretos que no tiene el llavero de la máquina nueva, cada
  uno con el comando que lo guarda; la página Secretos del panel también enseña ese
  comando.
- CI comprueba que las dos últimas versiones leen lo que escribe esta
  (`compat-check.sh`): su `doctor`, `check`, herramientas MCP, inicio de sesión y
  restauración. Habría pillado la 0.6.0.

Además, de la revisión de la 0.6.0:

- En una tabla, un `|` dentro de código ya no parte la celda.
- El panel puede vaciar las notas de una persona y el resumen de un área.

## 0.6.0-alpha

Publicada el 2026-11-03.

El panel crece y pasa a ser el sitio donde verlo todo de un vistazo:

- **Hoy** es su primera página: todos los espacios a la vez, con lo que vence en la
  próxima semana, las tareas que te esperan, el buzón, si toca la revisión semanal y las
  sesiones cortadas. Debajo, **Repositorios**: los que tus tareas abiertas nombran en
  `repos:` y tienen cambios sin commit o commits sin subir, marcados «¿olvidado?» cuando
  todas las tareas que los nombran están aparcadas o para algún día. Solo lectura; git
  se lanza sin coger bloqueos y nunca pide contraseña.
- **Las notas se leen como texto**, no como Markdown en crudo: títulos, listas, tablas,
  código y enlaces, y los `[[enlaces]]` llevan a su nota. Una tarea enseña primero lo
  esencial, el resto plegado, y su diario con lo más nuevo arriba. Un renderizador
  propio, sin dependencias: una nota nunca puede meter HTML ni scripts en la página.
- **Tareas por área**, con filtros (te esperan, en marcha, aparcadas, sin tocar, por
  persona) y una marca en las que llevan dos semanas sin tocar.
- **Personas** se pueden añadir y cambiar en el panel. La página de una persona enseña
  las tareas que la esperan y las que enlazan con ella; «espera a» lleva a la persona.
- **Buscar** en todas las notas del espacio y en las compartidas, con o sin acentos.
- **La revisión semanal** en una página: cada captura se convierte en tarea, referencia
  o lección, o se descarta; cada tarea sin tocar sigue o pasa a algún día. Lo decidido
  se guarda con la revisión. El buzón tiene un botón «Convertir en tarea».
- La página de una nota avisa cuando la nota cambió en otro sitio desde que se abrió.
  Las áreas se pueden renombrar y cambiar su resumen.
- **Secretos**, solo por nombre: los secretos que guardas en el llavero del sistema,
  para qué es cada uno, qué tareas lo nombran y, si lo pides, si el llavero de este
  ordenador lo tiene. Nunca un valor: si llega uno, se rechaza. Se guardan en
  `config.toml` como `secrets`; Claude añade uno con la nueva herramienta MCP
  `secret_name_save`; la lista viaja en la copia de seguridad del espacio por defecto, y
  una restauración la lleva a una máquina que no tiene ninguna.

Además:

- `import` nombra el conocimiento que lista personas (una sección cada una), para que
  cada una se pueda guardar como persona: en la primera migración real, las personas se
  quedaron como una referencia y la página Personas del panel salía vacía.

Del ensayo de la 0.5.10 en la máquina real:

- Las partes del inicio de sesión cuentan solo las que tienen algo: «parte 3 de 6», nunca
  «de 9» con tres que no llegan, lo que hacía pensar al asistente que se habían perdido
  algunas.
- `doctor` avisa cuando Claude Code guarda una memoria propia para una carpeta de trabajo
  (su memoria automática, una segunda memoria junto a la del espacio), y dice cómo
  quitarla.
- La nota de la restauración sobre los repositorios dice que algunos solo preguntaban
  antes de hacer commit.

## 0.5.10-alpha

Publicada el 2026-11-03.

Del ensayo de la 0.5.9:

- Una restauración deja las notas legibles solo por ti, sea cual sea la umask; `check`
  hace lo mismo con las notas escritas antes de la 0.5.9, y `doctor` avisa cuando otros
  usuarios pueden leerlas.
- Una restauración nombra los repositorios en los que la copia de seguridad dejaba hacer
  commit a Claude, que no recupera, y dónde volver a añadirlos; `doctor` y la primera
  sesión también lo dicen.

## 0.5.9-alpha

Publicada el 2026-11-03.

De una revisión a fondo del código (arquitectura, el guardia y el resto de la seguridad):

- **El guardia pilla más errores.** Una redirección pegada a una palabra (`git
  push>log`, `2>/dev/null sudo …`), `powershell -Command` o `cmd /c` desde Bash,
  `git.exe`, un script corto lanzado con `bash x.sh` o `./x.sh`, `ssh root@…`, `rm -rf
  "$DIR/"*` con una variable que puede estar vacía, `rm -rf ~/..`, `find ~ -delete`, `git
  submodule foreach`, `git subtree push`, llamadas a `gh api` que fusionan, `ssh -J`,
  `bash -o pipefail -c …`, y sudoedit, runuser, systemd-run y machinectl. Un comando
  anidado demasiado hondo pregunta en vez de pasar, y lo mismo un programa dado como
  variable. Más formas de token cuentan como secretos (Stripe, npm, Hugging Face, Docker
  Hub, SendGrid, más de GitLab).
- **Claude no puede apagar el guardia por su cuenta.** Cambiar la configuración de
  augmented brain o los ajustes de Claude Code te pregunta. `safety_save` solo añade a
  las listas del guardia, y `backup_setup` nunca mueve a otro sitio una copia de
  seguridad que ya existe.
- **Una copia de seguridad cambiada no puede salir de las notas.** Una copia que
  contiene un enlace simbólico ni se restaura ni se fusiona; una restauración ya no trae
  los repositorios en los que Claude puede hacer commit; git se lanza solo con los
  protocolos de siempre, y una dirección nunca es una opción.
- Las notas se escriben legibles solo por ti (0600, en carpetas 0700), y cada fichero
  que se reemplaza pasa por un fichero temporal con un nombre que nadie puede adivinar.
- install.sh no lanza nada si su descarga se corta; en Windows, el instalador de Git
  necesita su checksum y la firma del propio Git for Windows.
- El inicio de sesión: un plugin más nuevo que el programa recibe una parte vacía en vez
  de un error; la parte 1 espera a las notas como mucho 3 segundos, y las demás la
  esperan a ella; `check` coge el bloqueo de las notas; se nombra una excepción de root
  que no se puede leer; los recordatorios de hoy y de los próximos días conservan su
  sitio entre muchos atrasados.

## 0.5.8-alpha

Publicada el 2026-11-03.

Del ensayo de la 0.5.7:

- **Las fechas para revisar de una tarea cerrada siguen saliendo.** Al cerrar es cuando
  se apuntan las comprobaciones para más adelante, así que se mencionan al empezar una
  sesión hasta que se marcan como hechas, como las de una tarea viva. La tarea en sí ya
  no queda pendiente.
- «1 día de retraso», no «1 días».

## 0.5.7-alpha

Publicada el 2026-11-03.

Del ensayo de la 0.5.6:

- **Tus reglas llegan enteras.** En sesiones reales el asistente nunca abría el fichero
  de una regla antes de actuar, así que se perdían sus detalles (un `glab api` sin su
  `--hostname`). El inicio tiene ahora cinco partes para tus reglas, nueve partes en
  total, y cada regla va entera, sin su sección `History`. Solo una regla que no cabe va
  en una línea.
- **Nada de secretos por las herramientas.** Una tarea, una entrada del diario, una
  captura, el perfil o cualquier nota que escribe el asistente se rechaza si lleva un
  secreto (una clave de AWS, un token), para que nunca acabe en una nota que luego la
  copia de seguridad rechazaría. Una nota que ya tenía uno, como puede dejar una
  importación, se puede seguir cambiando, para arreglarla.
- **Dos máquinas, la misma tarea.** Cuando cada máquina solo añadió entradas al diario
  (líneas con fecha) de la misma nota, la copia de seguridad las junta sola, por orden de
  fecha. Cualquier otra cosa la sigue parando, con un mensaje en tu idioma.
- El inicio de sesión menciona también lo que vence en los próximos 7 días, después de
  lo atrasado.
- Una tarea se mantiene al día: `task_new` lleva el objetivo y el «hecho cuando» a la
  Definición, y aparcar o cerrar actualiza «dónde está» y «siguiente» en Lo esencial.
- `doctor`: una excepción de root ya vencida dice que la quites o le pongas otra fecha.
- Windows: borrar el fichero del panel espera a quien lo esté leyendo.

## 0.5.6-alpha

Publicada el 2026-11-03.

- **Excepciones de root temporales.** `root_ask = ["db01 until 2026-10-31"]` en la
  configuración: hasta esa fecha, un comando como root en esa máquina (aquí, o por
  `ssh`) te pregunta en vez de rechazarse, y el inicio de sesión nombra las excepciones
  vigentes. La fecha es obligatoria; pasada, root vuelve a rechazarse solo, y `doctor`
  dice que la entrada se puede quitar.
- La guía de instalación explica la pregunta de Claude Code sobre si te fías de una
  carpeta, y los acentos rotos en Windows PowerShell 5.1 (el texto está bien; es
  PowerShell el que lo lee mal).

## 0.5.5-alpha

Publicada el 2026-11-03.

Del ensayo de la 0.5.4:

- **El inicio de sesión cabe con el índice de un espacio grande.** Claude Code corta el
  texto de cada hook a los 10.000 caracteres, así que un espacio con 43 tareas empezaba
  sin ninguna en la lista. El plugin carga ahora el inicio en cinco partes, cada una
  dentro de ese límite: la cabecera con tu perfil y las reglas comunes, el índice en tres
  partes, y tus reglas.
- Un segundo `import` ya no vuelve a contar las capturas del buzón: si el buzón ya las
  tiene todas, el plan lista `inbox.md` con los ficheros que el espacio ya tiene.
- Una copia de seguridad parada por un secreto lo dice en tu idioma, con el tipo de
  secreto.
- El motivo del guardia para `rm -rf /c/` (o `/`) habla de un disco entero, no de la
  carpeta de inicio.

## 0.5.4-alpha

Publicada el 2026-11-03.

Del ensayo en Windows 11:

- **El guardia lee las rutas como las escribe Git Bash** (`/c/Users/ana`), que es donde
  Claude lanza los comandos en Windows. `rm -rf /c/Users/<tú>`, `rm -rf "$USERPROFILE"` y
  `rm -rf /c/` pasaban; ahora no se lanzan nunca. Y `git -C /c/…` de un repositorio de
  `git_allowed_repos` cuenta como ese repositorio.
- **El instalador de Windows consigue Git aunque winget esté roto** (un App Installer
  viejo cuyo origen no abre): descarga Git for Windows de su propia versión publicada,
  comprueba su checksum y su firma, y lo instala.
- Un segundo `import` ya no vuelve a copiar el archivo y `docs/`: los ficheros que el
  espacio ya tiene salen como tales, y el mensaje sobre ficheros que aparecieron después
  del plan sale en tu idioma.

## 0.5.3-alpha

Publicada el 2026-11-02.

Del segundo ensayo de una migración real:

- **Una máquina restaurada vuelve a ser la misma.** El espacio que era el de por defecto
  vuelve a serlo (antes, restaurar dos espacios no dejaba ninguno, y entonces ninguna
  copia de seguridad guardaba el perfil). Las listas del guardia siguen sin ir en ninguna
  copia, porque pueden nombrar máquinas del trabajo: `restore` y `doctor` ahora lo dicen,
  hasta que se las vuelvas a dar.
- **El instalador refresca las listas de paquetes antes de instalar git** (`apt-get
  update`): con listas viejas, apt fallaba y la instalación se paraba.
- **`import` vuelve a poner cada fichero donde está su nota.** Un segundo `--apply`
  mandaba el archivo y los documentos de notas importadas antes al espacio de `*`. Un
  secreto en un documento o en un fichero del archivo también se nombra en el informe, y
  `check` mira todos los ficheros que se lleva la copia de seguridad, no solo las notas.
- **El guardia sigue a `cd`.** `cd ~ && rm -rf .` no se lanza nunca, y `git -C` con una
  ruta relativa cuenta desde donde fue el `cd`. `rm -rf *` en una carpeta ya no se toma
  por el disco entero.
- **El guardia mira dentro de `vagrant ssh -c`, `docker exec`, `podman exec` y `kubectl
  exec`**, como hace dentro de `ssh`: hacerse root ahí es cosa tuya. Y una clave de API
  de Elasticsearch pegada sola, sin `ApiKey` delante, se pilla como secreto.
- **Las opciones van en cualquier sitio** (`import --map m carpeta --apply`), y un
  argumento de más es un error en vez de ignorarse.

## 0.5.2-alpha

Publicada el 2026-11-02.

Del primer ensayo de una migración real:

- **Se pilla una clave secreta que acaba en `/` o `+`.** El guardia dejaba pasar una
  clave secreta de AWS cuando su último carácter no era una letra ni un dígito (y una
  clave de Google acabada en `-`). Las escrituras y los comandos que llevan una se
  bloquean ahora como el resto.
- **Los repositorios en los que dejas hacer commit a Claude cuentan desde todos los
  espacios**, como los perfiles de producción: un repositorio listado en `personal` pasa
  también desde una sesión de `work`. Un repositorio que está en las dos listas pregunta.
- **Un push que reescribe el remoto pregunta, siempre** (`--force`, `--delete`,
  `--mirror`, `+rama`), incluso en un repositorio donde Claude puede subir. **`rm -r` de
  toda tu carpeta de inicio o del disco entero no se lanza nunca.**
- **Tus reglas llegan a todas las sesiones.** Cuando no caben enteras al inicio, cada una
  va con su título y su resumen, no solo con la ruta de su fichero.
- **`import` trae el resto:** las capturas de `inbox.md` van al buzón, y `docs/<tarea>/`
  se copia tal cual. Una nota con un secreto escrito se nombra en el informe, y `check`
  también la nombra.
- `docs/` en la carpeta de notas nunca se lee como notas (un documento sin cabecera salía
  como nota rota). El índice de las notas compartidas lista sus reglas y su conocimiento,
  no áreas ni tareas, que no puede tener. `init` avisa cuando el plugin no se instaló
  (sin git, por ejemplo), en vez de decir solo que está listo. `augmented-brain panel`
  se abre en el espacio de la carpeta en la que se lanza.

## 0.5.1-alpha

Publicada el 2026-11-02.

- **El panel enseña tus reglas y las notas compartidas.** Una nueva sección Reglas lista
  las reglas del espacio y las compartidas; Conocimiento lista también las referencias y
  lecciones compartidas. Cada nota compartida va marcada como tal.

## 0.5.0-alpha

Publicada el 2026-11-02.

- **Notas compartidas por todos los espacios.** Lo que aprendes que vale en todas partes
  (cómo se porta git, cómo te gustan las respuestas) se guarda una vez, en `shared/` junto
  a tu perfil, y todos los espacios lo ven: sus reglas se cargan al empezar cada sesión, y
  sus referencias y lecciones salen en la lista para que Claude las abra. Dile a Claude
  «esto vale para todo» y guarda ahí la nota. Solo se pueden compartir reglas,
  referencias y lecciones. Viajan en la copia de seguridad del espacio por defecto, como
  el perfil, e `import` puede mandar notas ahí (`lesson-x = shared` en el mapa).
- **Claude puede guardar una regla que le das** (`rule_new`), en el espacio o
  compartida, en vez de que escribas tú el fichero a mano.
- **Tus repositorios se quedan limpios.** Una nueva regla común: un repositorio solo
  recibe lo que necesita su equipo, por una rama. Los planes, análisis e informes de una
  tarea van a `docs/` en la carpeta de notas, junto a la tarea, y nunca se cargan al
  empezar.
- **Trae la memoria que Claude Code ya guarda.** `augmented-brain import <carpeta>` lee
  una memoria escrita por Claude Code (o con su misma forma) y enseña dónde iría cada
  nota en tus espacios, y lo que no ha podido decidir: ficheros que no son notas, notas
  sobre ti, enlaces que cruzarían espacios, ids ya cogidos. No se escribe nada hasta que
  lo vuelves a lanzar con `--apply`, y la carpeta de la que importas solo se lee. Con
  varios espacios, un fichero pequeño dice a qué espacio va cada área, qué notas van a
  otro sitio que no es su área y cuáles van a las notas compartidas (`--map`).
- **Al guardia se le escapa menos.** `terraform`, `tofu`, `pulumi`, `eksctl` y `copilot`
  se comprueban contra los perfiles de producción como `aws`, también el heredado. En un
  `find` con varios `-exec`, uno bloqueado ya no queda tapado por uno anterior que solo
  pregunta. `git -C a -C b` se lee como lo lee git, y un commit que nombra otro
  repositorio (`--git-dir`, `--work-tree`, `GIT_DIR`) nunca cuenta como uno permitido.
- **Un cambio en una tarea se guarda entero o no se guarda.** Actualizar una tarea con
  una fecha para revisar mal puesta guardaba el resto del cambio y luego fallaba.
- **La ayuda y los errores de los comandos hablan tu idioma**, como ya hacía el resto, y
  también el aviso del panel sobre ficheros que se quedan fuera de una copia de
  seguridad.
- Arreglos más pequeños: la configuración conserva su versión de formato al reescribirse;
  `import` se niega a escribir en notas de una versión más nueva e imprime un comando que
  se puede pegar; cada fichero pequeño que reescribe el programa (también el buzón) se
  reemplaza de una vez; un `AB_LANGUAGE` desconocido ya no para el instalador;
  `uninstall` ya no toma cualquier error que diga «not» por «ya no está».

## 0.4.0-alpha

Publicada el 2026-11-01.

- **Las notas dicen qué formato siguen.** Las notas de cada espacio llevan ahora su
  versión de formato (`.augmented-brain/format`), y también la carpeta de configuración
  (en `config.toml`, a partir de la versión 2). Cuando una versión futura escriba las
  notas de otra manera, la primera sesión después de actualizar las pone al día, tras
  una copia completa en `migrations/` de la carpeta de configuración, y Claude te lo
  dice; `augmented-brain check` hace lo mismo. Un programa más viejo que las notas se
  niega a abrirlas en vez de romperlas, y pide que lo actualices. Hoy no cambia nada en
  las notas: esto es el formato 1.

- **Commit y push donde tú digas, o después de preguntar.** Además de
  `git_allowed_repos`, un espacio puede listar repositorios en `git_ask_repos`: ahí, el
  `git -C <repo> commit` o `push` de Claude te pregunta cada vez en vez de bloquearse. En
  las dos listas, un worktree de git de un repositorio listado cuenta como él, y la
  última parte de una ruta puede llevar un `*` para una carpeta (`~/code/app-*`).

- **Más tipos de secretos.** El guardia, la comprobación de la copia de seguridad y los
  resúmenes conocen ahora también las claves de Google AI Studio, las claves personales
  de PostHog, las claves de API de Elasticsearch escritas como `ApiKey …` y los tokens de
  bot de Telegram de cualquier forma.

## 0.3.3-alpha

Publicada el 2026-11-01.

- **Repositorios que ya no están.** El `repos:` de una nota nombra carpetas dentro de la
  carpeta de trabajo del espacio. Cuando una ya no está (se movió, se renombró o se
  borró), `augmented-brain check` y la página Salud del panel ahora lo dicen, la página
  de la tarea en el panel lo enseña, y al leer la tarea se le dice a Claude que te
  pregunte dónde está ahora. No se cambia nada solo. Las tareas cerradas no se
  comprueban.

## 0.3.2-alpha

Publicada el 2026-11-01.

- **Sesiones en el panel.** Una nueva sección lista tus sesiones de Claude de cada
  espacio en este ordenador. Las que no terminaron enseñan lo que se dijo después de la
  última entrada del diario, y puedes guardarlo en las notas (en `archive/sessions/`, sin
  secretos, con una línea en el diario de la tarea) o marcarlo como revisado, sin abrir
  Claude. Las que están en marcha y las que terminaron enseñan cuánto disco ocupan sus
  transcripciones, y la transcripción de una sesión terminada se puede borrar, después
  de que confirmes que ya no se podrá retomar.

## 0.3.1-alpha

Publicada el 2026-11-01.

- **Si el guardia falla, bloquea.** Si `augmented-brain` no se puede lanzar cuando Claude
  va a lanzar un comando o cambiar un fichero (el programa no está en el PATH, se cae o
  tarda más de 10 segundos), Claude Code ahora para esa acción en vez de dejarla pasar
  sin comprobar. Usa el `onFailure: "block"` de Claude Code, desde la 2.1.295; las
  versiones anteriores lo ignoran y se portan como antes. Solo el guardia hace esto: los
  hooks que cargan el espacio, recuerdan, guardan el resumen y hacen la copia de
  seguridad nunca bloquean tu trabajo. `augmented-brain doctor` dice ahora cuál de los
  dos problemas ha encontrado: el guardia no se puede lanzar (todo se para) o se lanza
  pero deja pasar un comando arriesgado. `augmented-brain uninstall` conserva el
  programa cuando el plugin no se ha podido quitar del todo, para que Claude Code nunca
  se quede con un guardia que no puede lanzar.
- **Los comandos que se quedan en marcha también se vigilan.** La herramienta Monitor de
  Claude Code lanza un comando en segundo plano para seguir un log o una compilación;
  el guardia comprueba ahora ese comando igual que comprueba Bash. Las llamadas a
  herramientas de los subagentes y los workflows ya pasaban por el guardia.
- La comprobación de punta a punta del recordatorio de Stop ya no falla cuando el
  asistente añade una línea después de su respuesta, como «Nothing new happened on the
  task».

## 0.3.0-alpha

Publicada el 2026-11-01.

- **Subtareas y pasos.** Una parte de una tarea que espera a otra persona o va a su
  ritmo puede ser una subtarea: una tarea propia con `parent:` en su cabecera
  (`task_new` con `parent`). El índice, `pending` y el panel la listan bajo su madre;
  solo un nivel, y la madre no se puede cerrar mientras haya una subtarea abierta. Las
  partes más pequeñas son pasos: casillas (`- [ ] texto`) en el Plan de la tarea, que se
  añaden y se marcan con la nueva herramienta `task_step` o desde el panel, y se cuentan
  en el índice («2/5 pasos»). Cada cambio de un paso escribe una línea corta en el
  diario.
- **El panel**: `augmented-brain panel`, o `/brain:panel` en Claude, abre una página en
  tu navegador para ver y editar tus espacios sin el asistente: tareas (estado, a quién
  esperan, siguiente paso, diario, aparcar, cerrar, nueva), fechas para revisar y
  recordatorios, el buzón, áreas, conocimiento, personas y tu perfil, y la salud de cada
  espacio (notas no válidas, índice, última copia de seguridad, revisión semanal). Solo
  funciona en este ordenador, solo mientras lo usas (se para solo tras 30 minutos sin
  uso, o con `augmented-brain panel stop`), y solo para quien tenga la dirección que
  imprime: la dirección lleva una clave hecha para cada arranque, y no se pone ninguna
  cookie. No carga nada de internet. Cada cambio pasa por el mismo código y los mismos
  bloqueos que las herramientas de Claude, así que nunca se pisan: guardar una tarea
  guarda solo los campos que cambiaste, y un paso solo se marca si sigue diciendo lo que
  enseñaba la página. Lanzar el comando varias veces a la vez arranca un solo panel.

## 0.2.9-alpha

Publicada el 2026-11-01.

- Los perfiles de AWS de producción y las máquinas intocables son ahora para toda la
  máquina. Antes eran del espacio en el que se hizo la entrevista de la primera sesión (a
  menudo `personal`, en la app de escritorio), así que las sesiones de trabajo no
  estaban vigiladas. `safety_save` los escribe arriba del todo en la configuración; las
  listas que sigan dentro de un espacio siguen funcionando.
- El guardia comprueba el perfil de AWS que de verdad usa un comando `aws` cuando no da
  ninguno (`AWS_PROFILE`, `AWS_DEFAULT_PROFILE` o `default`); `cdk`, `sam`, `serverless`
  y `aws-vault exec` con un perfil de producción también preguntan; cuando podrían valer
  varios perfiles, pregunta si alguno es de producción. `gh pr merge`, `gh release
  create`, `glab mr merge` (y `accept`), `gh repo sync <repo>` y similares se bloquean
  como `git push`. Se comprueba lo que una tubería le pasa a un shell (`echo 'sudo …' |
  bash`, un heredoc a `bash` o a `ssh`). Los nombres de máquina coinciden en mayúsculas o
  minúsculas, y cortos o completos en cualquier sentido; `sftp host` y `mosh` quedan
  cubiertos.
- Cuando no se puede leer la configuración, el guardia pregunta antes de cada `aws`,
  `ssh`, `scp`, `rsync`, `sftp`, `mosh`, y `cdk`, `sam` o `serverless` con un perfil, en
  vez de dejarlos pasar sin comprobar. `augmented-brain doctor` pone a prueba el guardia
  de verdad y avisa si no bloquea, y enseña las listas del guardia.
- Una nota que no es válida ya no bloquea todas las herramientas: las demás siguen
  funcionando, el fichero roto nunca se sobrescribe, y al asistente se le dice qué
  fichero es y cómo arreglarlo. Una nota guardada con marca de orden de bytes (BOM, la
  ponen algunos editores de Windows) es válida.
- La copia de seguridad: el perfil viaja solo en la copia del espacio por defecto, nunca
  en un repositorio del trabajo (se quita una copia que haya dejado una versión
  anterior). `space add` pone el espacio por defecto cuando no había ninguno, para que
  siempre haya una copia que guarde el perfil, y `doctor` avisa cuando hay varios
  espacios y ninguno por defecto. Las listas del guardia no van en ninguna copia; después
  de una restauración, la siguiente sesión se ofrece a pedírtelas otra vez. Las capturas
  del buzón de dos máquinas se fusionan en vez de parar la copia. Los restos de una caída
  y los ficheros del sistema se quedan fuera (`.gitignore`), y también cualquier fichero
  de más de 50 MB, con un aviso en la siguiente sesión. Una copia nunca se hace a la vez
  que una escritura del asistente u otra copia. Las claves de ejemplo de la
  documentación de AWS ya no la paran.
- Una restauración que falla a medias deja como estaba el espacio que iba a reemplazar.
- Sin conexión, las sesiones ya no esperan cada vez a la comprobación de versión nueva.
- Las personas cuyos nombres no tienen letras latinas ya no se pisan unas a otras; a una
  persona se la encuentra por su nombre o por otro de sus nombres.
- `augmented-brain check` (y `space`, `backup`) fuera de la carpeta de cualquier espacio
  usan el espacio por defecto, como hace Claude. Las carpetas coinciden en mayúsculas o
  minúsculas en macOS y Windows.
- El trabajo se apunta mientras pasa, así que una sesión que acaba mal pierde poco. El
  método dice ahora que cada decisión o paso terminado vaya al diario en el momento. Un
  nuevo hook Stop se lo recuerda a Claude, una vez, cuando hay una tarea abierta y no se
  ha escrito nada en 20 minutos. Cuando Claude Code compacta una conversación, su
  resumen se guarda en `archive/sessions/` (sin secretos), el diario de la tarea apunta a
  él, y se le pide a Claude que apunte lo decidido. Una sesión que no terminó bien se
  ofrece para recuperar en el siguiente inicio: la nueva herramienta `session_recover`
  lee, de la transcripción de Claude Code en esta máquina, lo que se dijo después de la
  última entrada del diario de la tarea.

## 0.2.8-alpha

Publicada el 2026-10-19.

- `augmented-brain uninstall` no deja nada del plugin: también quita lo que Claude Code
  guarda de él después de desinstalarlo (su copia en caché, su carpeta de datos y los
  logs de su servidor MCP), que una desinstalación real dejaba en la máquina.
- `augmented-brain uninstall --all` empieza de cero: también se van la configuración, el
  perfil y las notas de todos los espacios, después de enseñar qué (con cuántas notas
  tiene cada carpeta) y preguntar. La carpeta de un espacio solo se va cuando no queda
  nada del usuario en ella. Las copias de seguridad en GitHub no se borran: dice cuáles y
  cómo. La comprobación de la instalación en Linux y macOS acaba con él y se asegura de
  que no queda nada.

## 0.2.7-alpha

Publicada el 2026-10-19.

- Instalar la app de escritorio ya no se queda callado ni se equivoca. Antes de pedir la
  contraseña (Linux), el instalador dice que no se verá mientras la escribes; la pide al
  principio y luego enseña un punto cada pocos segundos mientras se instala la app. Si
  ha funcionado se juzga por que la app esté ahí, no por el código de salida: en una
  máquina real, apt falló por unos paquetes del kernel a medio instalar después de
  instalar bien la app, y el instalador dijo que la app no se había instalado. Si algo
  falla, solo se enseñan las últimas líneas de la salida, con el fichero que la tiene
  entera. Lo mismo en macOS y en Windows (donde avisa de que Windows puede pedir permiso
  en una ventana), y al instalar git con sudo.
- Cuando ya hay una app de Claude abierta, el instalador lo dice (ciérrala y vuelve a
  abrirla, para que cargue augmented brain) en vez de hacer como que abre una: una
  segunda app de Claude solo le pasa el testigo a la que ya está en marcha y se cierra,
  así que no aparecía nada.

## 0.2.6-alpha

Publicada el 2026-10-19.

- El instalador, en Linux, macOS y Windows, comprueba un Claude Code que ya esté
  instalado: si es más viejo que la versión estable de Anthropic lo dice y se ofrece a
  actualizarlo con `claude update` (sí por defecto). A uno viejo le puede faltar lo que
  usa el plugin, como el hook de fin de sesión que lanza la copia de seguridad. Si la
  actualización falla, dice cómo hacerla más tarde y sigue. Las comprobaciones de la
  instalación cubren un Claude Code viejo y uno actual.

## 0.2.5-alpha

Publicada el 2026-10-18.

- Al final de la instalación, el mensaje sobre la app de Claude dice qué hacer: abrir la
  pestaña Code y pulsar + New, que empieza en el espacio personal; para el espacio de
  trabajo, elegir su carpeta con Choose…. Antes mandaba a elegir la carpeta de trabajo.

## 0.2.4-alpha

Publicada el 2026-10-18. La revisión semanal y los recordatorios con fecha, comprobados
de punta a punta con un Claude Code real (30 de 30).

- La revisión semanal, que el buzón siempre prometió: cuando la última tiene una semana
  y hay algo que repasar, el inicio de sesión la ofrece. La nueva herramienta
  `weekly_review` lista el buzón, las tareas que llevan dos semanas sin tocar y las
  fechas que vencen esta semana; `review_done` guarda lo decidido en `reviews/` y vacía
  del buzón las capturas procesadas.
- Recordatorios: «recuérdamelo el jueves» es una captura con fecha (`capture` acepta
  `remind_on`), y `task_update` puede ahora añadir a una tarea una fecha para revisar o
  marcarla como hecha. Lo que vence hoy o mañana, o va con retraso, se dice al empezar la
  sesión.
- El instalador en Linux y macOS dice, antes de instalar Claude Code, que necesita un
  plan de pago, como ya hacía el de Windows, con un enlace a los planes, y pregunta si
  tienes uno. Un «no» no lo para: Claude te pide que inicies sesión la primera vez que lo
  abres. Sin terminal, o con `AB_YES=1`, solo informa.

## 0.2.3-alpha

- En un móvil, el menú de la web enseña todos los enlaces, que bajan de línea bajo el
  nombre en vez de esconder las secciones, y los comandos del guardia bajan de línea en
  vez de cortarse.
- Una guía, «Instalación», que dice lo que hace el comando de instalación en Linux, macOS
  y Windows, dónde pone las cosas, qué cambia en cada uno y cómo actualizar y
  desinstalar. El README, la web y «Primeros pasos» dan también el comando de Windows, y
  ya no dicen que Windows no está soportado. install.sh, lanzado desde Git Bash en
  Windows, remite a install.ps1.
- El instalador en un Mac: avisa al principio cuando macOS es anterior a la 13 (Ventura),
  que Claude Code necesita, en vez de instalar lo que no arrancaría. Sin las herramientas
  de desarrollo de Apple ya no toma el /usr/bin/git de pega por git; abre su instalador
  y, con terminal, lo espera y sigue, sin tener que lanzarlo otra vez. Con bash, la línea
  del PATH va a ~/.bash_profile (o al .bash_login o .profile que ya haya), que es el que
  lee el Terminal del Mac, no a ~/.bashrc.
- `scripts/install-check-mac.sh` comprueba esas tres cosas en cada fila de Mac de CI, y
  CI tiene ahora también un Mac Intel (macos-15-intel).
- El guardia bloquea los comandos de la herramienta PowerShell de Claude Code, la
  principal en Windows, y le pide al asistente que use Bash (Git Bash) en su lugar. El
  guardia solo lee shell POSIX: en Windows, un `git push` por PowerShell pasaba sin
  comprobar.
- En Windows, desinstalar quita también el programa, y la consola enseña bien los
  acentos.
- Un instalador para Windows, `install.ps1`, y archivos de Windows en cada versión. En
  Windows, `update` lo lanza, e init dice `cd …; claude`.
- El idioma se detecta también en Windows (su idioma de pantalla), y `AB_LANGUAGE` manda
  sobre el locale.
- En Windows funciona ya el bloqueo que mantiene separados a dos escritores, y la copia
  de seguridad al final de una sesión se hace sola.
- El plugin arranca el programa directamente, con `~/.local/bin` añadido al PATH que
  recibe, en vez de a través de `sh`, que Windows no tiene: ahí el servidor no
  arrancaba.
- Una guía de «Primeros pasos» para quien nunca ha abierto una terminal: qué necesitas,
  cómo abrir la terminal, las preguntas del instalador, iniciar sesión, la entrevista,
  frases para la primera semana, las palabras que vas a oír y qué hacer cuando algo
  falla.
- La web, el README y la guía dicen desde el principio que Claude Code necesita un plan
  de Claude de pago (Pro o superior). «¿Es gratis?» solo decía que augmented brain lo es.
- Las guías tienen un botón Copiar en cada bloque de código.
- La página de inicio reproduce una conversación recreada y corta, dos días de trabajo en
  cuarenta segundos: retomar una tarea, aparcarla, recogerla en una sesión nueva y el
  guardia preguntando antes de tocar producción. Tiene un botón de pausa, y se ve quieta
  con movimiento reducido o sin JavaScript. El aviso de alfa va centrado.

## 0.2.2-alpha

Publicada el 2026-10-16. Más fácil de tener al día, de copiar y de quitar. Comprobada con
el instalador en macOS y Ubuntu, y de punta a punta con un Claude Code real (26 de 26).

- `augmented-brain update`: actualiza el programa, con el instalador publicado, y luego
  el plugin de Claude Code, que hasta ahora se quedaba en la versión que se instaló la
  primera vez. Lanzar otra vez el instalador también actualiza el plugin.
- La copia de seguridad se hace sola: cuando termina una sesión de Claude, un hook nuevo
  hace la copia de su espacio en segundo plano, si tiene una configurada. Ahí git nunca
  espera una contraseña; si falla, la siguiente sesión te lo dice, con el motivo de git.
  Las copias se hacen de una en una. `augmented-brain backup --space NOMBRE` hace la
  copia de un espacio desde cualquier sitio. `AB_NO_AUTO_BACKUP=1` la apaga.
- Configura la copia de seguridad pidiéndoselo a Claude: la nueva herramienta
  `backup_setup` crea un repositorio privado `augmented-brain-<espacio>` en la cuenta de
  GitHub del usuario con `gh`, deja que git use el inicio de sesión de gh y hace la
  primera copia; sin gh, devuelve los pasos para que Claude guíe al usuario. La
  entrevista de la primera sesión termina ofreciéndola.
- `restore` funciona en una máquina recién instalada: reemplaza un espacio que sigue tal
  como lo dejó el instalador (y un perfil en blanco) en vez de negarse; un espacio con
  notas del usuario nunca se reemplaza. La guía explica la restauración paso a paso.
- `augmented-brain uninstall`: quita el plugin de Claude Code y el programa, después de
  preguntar (`--yes` no pregunta). Las notas se quedan siempre, y la configuración
  también salvo con `--config`; Claude Code, su app, git y la línea del PATH (Claude Code
  vive en la misma carpeta) no se tocan. Instalar otra vez lo encuentra todo como estaba:
  el instalador ahora instala el plugin cuando falta en vez de intentar actualizarlo.
- Como mucho una vez al día, la primera sesión te avisa cuando hay una versión más
  nueva, y Claude se ofrece a hacer la actualización por ti. `AB_NO_UPDATE_CHECK=1` lo
  apaga.

## 0.2.1-alpha

Publicada el 2026-10-16. La probó una persona en un Mac real (macOS 26, Apple M1, sin
Homebrew): un comando instaló Claude Code, la app de escritorio y augmented brain, y la
primera sesión empezó en el espacio personal con la entrevista, en español.

- En un Mac sin Homebrew, lo normal, el instalador instala ahora también la app de
  escritorio de Claude: la última versión del canal de actualizaciones de Anthropic (el
  que lee Homebrew), con su firma comprobada, en /Applications (o ~/Applications).
- La comprobación de la instalación en GitHub se hace también en un Mac sin Homebrew.

## 0.2.0-alpha

Publicada el 2026-10-15. **Alfa:** un primer arranque que puede seguir alguien que
empieza, encontrado probándolo en un escritorio Ubuntu limpio. Lo probó una persona en
Ubuntu 24.04; en macOS, la instalación se prueba sin intervención en las máquinas de
GitHub, y la parte visual (la app de escritorio, iniciar sesión) aún tiene que probarla
una persona.

- El instalador pregunta primero el idioma (el del sistema por defecto; `AB_LANGUAGE`
  lo responde), y todo lo que viene después lo sigue: sus mensajes, los nombres de los
  espacios, el programa y la entrevista de la primera sesión. Luego la entrevista sigue
  el idioma en el que escribe el usuario.
- El instalador comprueba primero git y Claude Code y, si falta alguno, da el comando
  exacto para instalarlo. Añade `~/.local/bin` al PATH en el fichero de arranque del
  shell, lanza `init` y acaba con un único paso siguiente.
- `init` no pregunta nada: el idioma sale del sistema, y crea dos espacios, `work` y
  `personal` (`trabajo` y `personal` en español), cada uno en
  `~/augmented-brain/<espacio>` con sus notas dentro. `init --custom` pregunta, como
  antes.
- Una carpeta de trabajo que no existe se crea en vez de rechazarse.
- El instalador se ofrece a instalar lo que falta (git con el gestor de paquetes del
  sistema, Claude Code con su instalador oficial y la app de escritorio), enseñando solo
  una línea mientras trabaja y un ✓ al acabar (su propia salida solo si fallan), y, al
  final, a abrir Claude en el espacio de trabajo, con el PATH bien puesto: un comando de
  la nada a la primera sesión.
- Una primera sesión guiada: mientras el perfil está en blanco, Claude hace seis
  preguntas rápidas, diciendo por qué pregunta cada una, y con las respuestas guarda el
  perfil (`profile_save`), crea áreas, configura el guardia (`safety_save`: perfiles de
  AWS de producción y máquinas que no se tocan) y recuerda a las personas
  (`person_save`).
- Un espacio por defecto, `default_space` (`init` lo pone en `personal`): una sesión
  fuera de todas las carpetas de trabajo, como la carpeta temporal donde la app de
  escritorio de Claude empieza una sesión nueva, lo usa, y Claude lo dice en una línea.
  Sin él, Claude dice enseguida que no hay memoria cargada y qué carpetas abrir.
- Personas: un nuevo tipo de nota en `people/`, listado en el índice con quiénes son y
  los nombres con los que las llama el usuario, para que «Marcos» lleve a la persona
  correcta.
- `doctor` falla cuando faltan git, Claude Code o el plugin, con el comando para
  arreglarlo, y enseña lo que solo es información (un perfil en blanco, una carpeta fuera
  de tus espacios) con `·` en vez de un aviso.
- `restore` vuelve a poner las notas en el mismo sitio dentro de la carpeta de trabajo,
  instala el plugin cuando falta y acaba con el paso siguiente.
- El idioma se lee de `LC_ALL`, `LC_MESSAGES` y `LANG`, en ese orden.

## 0.1.0-alpha

Publicada el 2026-10-15. **Alfa:** la primera versión que se puede usar, probada solo en
Linux. Puede tener fallos y su formato puede cambiar; lee
[DISCLAIMER.md](DISCLAIMER.md).

- Formato de la memoria v0.1 (`docs/spec/memory-format.md`): una carpeta por tipo, un
  perfil para la persona y otro opcional por espacio; importar otros formatos está
  previsto para la 0.2.
- Núcleo en Go: `internal/config` (espacios, elegidos por la carpeta en la que trabajas)
  e `internal/memory` (lee y comprueba la cabecera de cada nota; el cuerpo puede ir en
  cualquier idioma).
- `augmented-brain version`, `space` y `check`.
- `augmented-brain init` y `space add`: crean la configuración, el perfil y los espacios
  a partir de plantillas en inglés o español. No se sobrescribe nada, y no se tocan los
  ajustes propios del asistente.
- `augmented-brain doctor`: dice lo que falta y cómo arreglarlo.
- El índice de la sesión, `MEMORY.md`, se genera: las tareas vivas agrupadas por área.
- Servidor MCP (`augmented-brain mcp`), para cualquier asistente que hable MCP: abrir,
  actualizar, apuntar en el diario, aparcar y cerrar tareas; ver lo pendiente; capturar
  al buzón; crear áreas, referencias y lecciones. Las llamadas van de una en una, también
  entre sesiones.
- Plugin de Claude Code `brain` (con su marketplace en este repositorio): carga el
  perfil, las reglas y el índice del espacio al empezar una sesión, vigila los comandos y
  las escrituras de ficheros (nada de commit ni push, nada de root, nada de secretos; los
  perfiles de AWS de producción y las máquinas intocables preguntan antes) y registra el
  servidor MCP. Comprobado de punta a punta con un Claude Code limpio: abrir una tarea,
  apuntar una decisión, aparcarla, retomarla en una sesión nueva, cerrarla.
- `init` se ofrece a instalar el plugin de Claude Code; `doctor` lo comprueba.
- Copia de seguridad y restauración: `augmented-brain backup setup <url>`, `backup` (o
  `backup --all`) y `restore <url>`. Cada espacio va a su propio repositorio privado con
  su configuración y el perfil; una copia se rechaza mientras una nota tenga un secreto.
- Versiones publicadas: `install.sh` (Linux y macOS, sin root, con el checksum
  comprobado) y archivos para amd64 y arm64, compilados y publicados por GitHub Actions
  con una etiqueta de versión.
- Una revisión del código antes de esta versión: el guardia entiende los comandos
  compuestos y lo que leen los shells; aparcar nunca pierde un diario; editar la
  configuración conserva los comentarios; las copias de seguridad se fusionan entre dos
  máquinas. `scripts/e2e-claude.sh` comprueba toda la historia con un Claude real.
- La web: una página de producto en inglés y español, con un aviso legal y este aviso de
  alfa.

## 0.0.1

Primera instantánea pública: el objetivo, el diseño y la marca del proyecto. Aún no hay
nada que instalar.

- README en inglés y español.
- Borrador del formato de la memoria (`docs/spec/memory-format.md`).
- Marca: logo, símbolo, iconos, cabecera del README, tarjeta para redes y paleta, con los
  scripts que los generan (`assets/brand/`) y una hoja que los enseña en su sitio
  (`docs/brand.html`). `logo-dark` y `symbol-dark` añaden un borde claro para fondos
  oscuros. La cabecera del README es el logo sobre una tarjeta blanca redondeada, para
  que se lea en los temas claro y oscuro de GitHub.
- `scripts/privacy-check.sh` y un hook de pre-commit que bloquean datos personales y
  secretos.
- Licencia MIT.
