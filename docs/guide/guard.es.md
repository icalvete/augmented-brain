# El guardia

[Read in English](guard.md)

Claude va a ejecutar `git push origin main`. Antes, augmented brain lee el comando y lo
para: subir código es cosa tuya. Claude te dice que el cambio está listo, y lo subes tú.

Quien hace esa comprobación es el **guardia**. Lee cada comando que ejecuta Claude, y
cada fichero que escribe, antes de que pase, y da una de tres respuestas: adelante, te
pregunta o lo para. Cuando lo para, Claude recibe el motivo y qué hacer en su lugar.

La versión corta, junto a los permisos propios de Claude Code, es
[Lo que Claude puede hacer sin preguntarte](what-claude-may-do.es.md). Esta página cuenta
la historia entera; las listas de comandos, uno a uno, están al final, en
[En detalle](#en-detalle).

Los motivos salen en tu idioma, el `language` de tu
[configuración](configuration.es.md) (el del sistema mientras no se puede leer).

**El guardia es una red contra despistes, no un muro de seguridad.** Lee los comandos
como texto. Pilla los errores que comete un asistente, también escondidos dentro de otros
comandos. Un programa empeñado en saltárselo podría hacerlo. Lee el
[aviso legal](../../DISCLAIMER.md#aviso-legal).

## En un minuto

**Lo para**, y Claude te da el comando para que lo lances tú:

- un commit o un push, en cualquier repositorio que no hayas puesto en una lista (más
  abajo);
- cualquier cosa en un repositorio que marcaste como intocable: commit, push y merge;
- hacerse root (el administrador de la máquina), salvo que abras una excepción;
- una contraseña, un token o una clave escritos en un comando o en un fichero;
- borrar tu carpeta personal o el disco entero;
- en PowerShell, todo lo que no sea leer: Claude lee el sistema con él, y lo demás lo hace
  en Bash.

**Te pregunta antes**, y nada se ejecuta sin tu sí:

- un commit, push o merge en un repositorio de tu lista «preguntar»;
- un push que sobrescribe lo que hay en el servidor, incluso donde Claude puede hacer
  push, o uno a una dirección que no es uno de los remotos del repositorio;
- un comando `aws` con un perfil que marcaste como producción;
- `ssh` y similares a una máquina que marcaste como intocable;
- lanzar una publicación (sacar una versión);
- root en una máquina con excepción, en cada comando, hasta su fecha;
- un comando que no sabe leer hasta el final, o uno que cambia sus propios ajustes;
- guardar una regla, tu perfil o una lista del guardia, si elegiste «preguntarte antes».

**Deja pasar lo demás**: leer, escribir tus notas, compilar, probar, los comandos de
siempre. Después deciden los permisos propios de Claude Code.

## Dónde vigila

Como viene, en todas partes. El guardia lee cada comando de cada sesión de Claude Code
de este ordenador, dentro de tus espacios o no, y sus listas valen para todo el
ordenador. Un repositorio que no está en ellas queda cerrado a commit y push, en
cualquier proyecto.

Si eliges en la página Guardia del panel que augmented brain actúe **solo en tus
espacios**, fuera de ellos el guardia se queda en sus propios ficheros, tu carpeta
personal y lo que nombran tus listas: perfiles de producción, máquinas intocables y los
repositorios de tus listas. Root, secretos y commits en otros sitios dependen entonces de
los permisos de Claude Code. Una orden que entra en un espacio se mira con todas las
reglas. La tabla está en [Espacios](spaces.es.md#fuera-de-todos-los-espacios).

## Deja que Claude haga commit en un repositorio

Por defecto, Claude nunca hace commit ni push. Si tienes un repositorio donde quieres que
lo haga, ponlo en la configuración, en cualquier espacio:

```toml
[spaces.trabajo]
git_allowed_repos = ["~/code/blog", "~/code/blog-*"]   # commit y push sin preguntar
git_ask_repos = ["~/code/tienda"]                      # pregúntame cada vez
```

- Claude tiene que nombrar el repositorio en el comando: `git -C ~/code/blog push`.
- Un worktree de git (una segunda carpeta de trabajo del mismo repositorio) cuenta como
  su repositorio.
- `~/code/blog-*` vale para cada carpeta `blog-<nombre>` junto a `blog`.
- Un repositorio que está en las dos listas pregunta.
- Las listas de todos los espacios cuentan juntas: un repositorio es tuyo, no del espacio.

Lo más fácil es la página **Guardia** del panel. Al añadir un repositorio a la lista
donde Claude hace commit y push sin preguntar, sale un aviso y tienes que marcar una
casilla que dice que lo entiendes. Añade solo repositorios donde un error se pueda
deshacer.

La página también puede apuntar por qué añades un repositorio: rellena «Por qué» y se
escribe a su lado en `config.toml`, con el día (`"~/code/shop",  # 2026-11-28, la tienda
online`). Una lista que llevas a mano en varias líneas, con tus comentarios, se queda
como está: la página añade el repositorio nuevo antes del `]` de cierre, y quitar uno
quita solo su línea.

Cuando el guardia para un commit, Claude te lo dice y te cuenta dónde permitirlo: esta
página, que se abre al escribir `/brain:panel`. En la entrevista de la primera sesión, si
programas, Claude te pregunta qué repositorios son y se ofrece a abrírtela.

**Fusionar una pull request también es un push.** `gh pr merge`, `glab mr merge` y `glab
mr accept` van por las mismas listas. gh y glab no tienen `-C`, así que el comando tiene
que decir qué repositorio es:

- `cd ~/code/blog && gh pr merge 12`: la carpeta del `cd` es el repositorio.
- En la carpeta del propio repositorio, Claude Code quita ese `cd` antes de que lo vea el
  guardia. Ahí Claude nombra el repositorio: `gh pr merge 12 -R dueño/nombre`, o la
  dirección de la pull request.
- Un repositorio nombrado así tiene que ser uno de los remotos de la carpeta, o la fusión
  se para.
- La carpeta de la sesión, sola, no cuenta.

`gh pr merge --admin`, que se salta la protección de la rama, pregunta
siempre. Solo cuenta el comando en sí: `gh pr merge` escrito en el cuerpo de una pull
request o en un mensaje de commit no es una fusión, y tampoco lo son una dirección o un
`--admin` dentro del texto de `--body` o `--subject`.

## Repositorios que Claude nunca debe tocar

Hay repositorios que no son solo tuyos, o que están a un push equivocado de producción.
Ponlos como **intocables** y el guardia deniega `git commit`, `git push` y fusionar una
pull request ahí, digan lo que digan las demás listas: gana a `git_allowed_repos` y a
`git_ask_repos`. También los comandos que hacen un commit sin decirlo: `merge`,
`cherry-pick`, `revert`, `am`, `pull` y `commit-tree` (`pull --ff-only` y `merge
--ff-only` no hacen ninguno, y pasan). Viven en `guard.toml`, una lista para todo el ordenador:

```toml
untouchable_repos = ["~/work/core", "~/work/cli-*"]
```

- Misma forma que las otras listas: `~`, un `*` en la última parte, y un worktree cuenta
  como su repositorio.
- La respuesta dice que el repositorio es intocable y que solo tú puedes cambiarlo. A
  Claude se le dice que no busque otra vía.
- Se añaden y se quitan en la página **Guardia** del panel. Quitar uno te pide escribir
  el nombre de la carpeta, y te avisa: desde ese momento deciden las otras listas, así que
  si el repositorio está en `git_allowed_repos`, Claude hará commit y push ahí.

## Preguntas que dicen de qué van

Cuando un repositorio está en `git_ask_repos`, la pregunta nombra el repositorio, la rama
y adónde lleva el remoto (la dirección, nunca una contraseña): `Rama: feat/x. Remoto:
git.example.com/acme/app`. Igual al fusionar una pull request.

## Perfiles de producción y máquinas intocables

Se los das en la entrevista de la primera sesión, o cuando quieras: "el perfil de AWS
`tienda-prod` es producción", "no toques nunca `db01` sin preguntarme". Claude los guarda
con la herramienta `safety_save`. Valen en toda la máquina, en todos los espacios.

Claude solo puede añadir a estas listas. Para quitar uno, usa la página **Guardia** del
panel, o edita tú `production_aws_profiles` y `untouchable_hosts`
([Configuración](configuration.es.md)). Añadir no deja las listas esperando a que las
aceptes: si ya las habías aceptado, siguen aceptadas, y los commits y los push no empiezan
a preguntar. Si otra cosa las había cambiado antes, siguen esperándote.

Estas listas no van en ninguna copia de seguridad, porque pueden nombrar máquinas de tu
trabajo. Después de restaurar en una máquina nueva, la siguiente sesión te ofrece volver
a pedírtelas.

## Root en una máquina, durante un tiempo

A veces Claude necesita de verdad ser root en una máquina, para una migración, por
ejemplo. Lo más rápido es pedírselo a Claude en una sesión: «date root en db01 hasta el
viernes». Usa la herramienta `root_exception_save`, y Claude Code siempre te pregunta
antes, con la máquina, la fecha y para qué es. Di que sí solo si lo has pedido tú. Vale
también desde una sesión que sigues en otro dispositivo. También puedes escribir la
excepción, con su fecha de fin, en la configuración:

```toml
root_ask = ["db01 until 2026-12-31"]
```

Hasta esa fecha, root en `db01` te pregunta cada vez en vez de pararse. El comando que
ejecuta se sigue mirando. Pasada la fecha, root vuelve a pararse solo, y
`augmented-brain doctor` te dice que puedes quitar la línea. La fecha es obligatoria, así
que ninguna excepción se queda olvidada.

También puedes añadirla en la página **Guardia** del panel, en este ordenador (desde otro
dispositivo la página solo enseña). Te pide escribir otra vez el nombre de la máquina y
te recuerda que hasta esa fecha Claude podrá lanzar comandos como root allí, después de
que confirmes cada uno.

**En Windows** la excepción es para el administrador. Claude se hace administrador un
comando cada vez, con `gsudo <comando>` (o el `sudo` del propio Windows): cada uno te
pregunta, y el comando se sigue mirando. Windows saca además su propio aviso (UAC) en la
pantalla de ese ordenador, así que solo funciona si estás delante: desde una sesión que
sigues en otro dispositivo no lo puedes aceptar. Nada se queda elevado: la caché de
gsudo, un shell elevado, SYSTEM, `runas` y `Start-Process -Verb RunAs` se paran incluso
con la excepción. `augmented-brain doctor` avisa si gsudo guarda su elevación
(`CacheMode Auto`) o si arrancaste desde un terminal abierto como administrador, porque
entonces el guardia no lo puede ver.

Por cualquiera de los dos caminos, la fecha no puede haber pasado y queda como mucho a 30
días: ponla cercana, y vuelve a añadir la excepción si el trabajo se alarga. Una máquina
tiene una sola excepción: añadirla otra vez cambia su fecha. Para quitarla, pídeselo a
Claude o usa el panel. Claude Code te avisa, después de la siguiente respuesta, de cada
excepción que Claude añada o quite.

## Preguntar antes de que Claude guarde una regla

Parte de lo que Claude guarda cambia cómo trabajan todas las sesiones desde entonces: una
regla, tu perfil y lo que añade a las listas del guardia. Tú eliges cuánto hace por su
cuenta:

- **Guardar y avisarte.** Claude lo guarda, y Claude Code te dice en una línea propia qué
  se ha guardado. Si no se lo has pedido, dile a Claude que lo deshaga. Así funciona si no
  eliges otra cosa.
- **Preguntarte antes.** Antes de guardar, cambiar o retirar una regla, antes de cambiar
  tu perfil y antes de añadir nada a las listas del guardia, Claude Code te enseña lo que
  se guardaría y dices sí o no. Si dices que no, no se escribe nada.

Lo eliges en la página Guardia del panel, en «Lo que el asistente guarda solo»
(`memory_trust` en [`session.toml`](configuration.es.md#sessiontoml)). Claude no puede
cambiarlo por su cuenta: el guardia pregunta antes de escribir en ese fichero. Las
sesiones ya abiertas siguen la nueva elección desde lo siguiente que guarden.

Las tareas, el buzón, las referencias y las lecciones se guardan siempre sin preguntar:
son el trabajo en sí, y no le dicen a Claude cómo comportarse.

En una sesión que se salta las preguntas de Claude Code (mira
[más abajo](#sesiones-que-se-saltan-las-preguntas-de-claude-code)), «preguntarte antes»
no puede preguntar: el guardia deniega ahí el guardado, y Claude te dice lo que quería
guardar para que lo guardes desde otra sesión.

## Solo tú cambias las listas del guardia

El asistente trabaja en la misma cuenta que tú, así que el guardia no puede ser un muro.
Hace cuatro cosas para que las listas sigan siendo tuyas:

- **Pregunta antes de escribir en los ficheros del guardia** (`config.toml`,
  `guard.toml`, `secrets.toml`, `remote.toml`, `session.toml`, el sello de abajo, los
  ajustes de Claude Code y de Codex, y `~/.claude.json`, donde Claude guarda en qué
  carpetas confía), o en lo que hace funcionar al guardia: el plugin tal como lo
  guarda Claude Code (`~/.claude/plugins/cache/augmented-brain/`,
  `installed_plugins.json`) y el programa `augmented-brain`. Copiar, desempaquetar o
  sincronizar en la carpeta que guarda uno de ellos también pregunta (`cp -t`, `tar
  -C`, `rsync`).
- **Deniega llegar al panel.** Leer `panel.json` (la llave del panel) con una herramienta
  o un comando, también con un patrón o copiando, archivando o buscando en su carpeta, y
  llamar a una página del panel desde un comando, se deniega, se escriba
  como se escriba la dirección: la página Guardia del panel es como tú cambias las
  listas, y funciona con esa llave. `augmented-brain panel` tampoco escribe nunca la
  llave: escribe un enlace que sirve una vez, y lanzado por Claude no escribe ninguno, ni
  tampoco `augmented-brain panel remote`: te piden que los lances en una terminal tuya.
  Saben que los lanza Claude por la variable `CLAUDECODE`, o por un proceso `claude`
  entre los programas que los arrancaron; quitar, cambiar o vaciar esa variable
  (`env -u CLAUDECODE`, `unset`, `env -i`) se deniega.
- **Deniega contestar por ti.** Tu respuesta a la pregunta que un programa hace en la
  sesión de una tarea entra por `augmented-brain hook post-tool-use`, que lanza Claude
  Code. Un comando que lo lance a mano se deniega: podría apuntar un sí que no has dado.
  Mira [Cuando un programa hace una pregunta](task-sessions.es.md#cuando-un-programa-hace-una-pregunta).
- **Se da cuenta de un cambio que no vio.** El guardia guarda un sello de sus listas: se
  toma cuando empiezas una sesión y al guardar en el panel. Una sesión que arranca un
  programa (`augmented-brain session start`, cualquier `claude --bg`) no lo toma. Cuando Claude solo añade un
  perfil de producción o una máquina a listas que ya habías aceptado, el sello las sigue:
  añadir solo hace que el guardia pregunte más. Si las listas difieren del
  sello, algo más las cambió, y un commit, push o merge que las listas dejarían pasar
  pregunta antes, y la página Guardia y `doctor` lo dicen, hasta que las aceptes en la
  página Guardia o empieces una sesión nueva. Mientras tanto, las listas no pueden
  ablandar el guardia: la excepción de root de esta máquina no cuenta, y todo comando
  `aws` y todo `ssh`, `scp` o `rsync` a otra máquina pregunta, porque un perfil o un
  host quitado puede ser justo lo que cambió. Una sesión nueva toma las listas como
  están, y el propio Claude Code te lo dice. Cuando Claude Code compacta una
  conversación, o después de `/clear`, el sello se queda: eso no eres tú mirando. Si el
  sello no se puede leer, el guardia también pregunta, y `doctor` dice por qué. La
  página Guardia enseña qué se ha añadido y quitado desde entonces.
- **Te dice lo que cambió el panel.** Un cambio de las listas hecho en el panel, o unas
  listas aceptadas allí, te llega como una línea del propio Claude Code, no de Claude,
  después de la siguiente respuesta o mensaje en tus sesiones abiertas.

Lo que esto no para: un script que Claude escriba en línea (`python -c`, o un script
escrito dentro del propio comando) todavía puede editar los ficheros, como puede hacer cualquier cosa que tu cuenta pueda.
El guardia nota entonces el cambio y pregunta antes de un push, pero no lo impidió. Es
una red contra despistes, no un muro de seguridad.

## Aceptar desde otro dispositivo

En un ordenador al que llegas desde fuera (un servidor, una máquina sin pantalla), abre
el panel desde el móvil con `augmented-brain panel remote` y acepta allí las listas.
Desde otro dispositivo la página Guardia solo enseña, salvo que sea uno que autorizaste:

1. Una vez, en el panel de este ordenador, abre la página Guardia y, en **Dispositivos
   que pueden cambiar el guardia**, autoriza tu móvil. En un ordenador sin pantalla,
   llega a ese panel una vez por un túnel SSH (`augmented-brain panel --no-browser` dice
   cómo). O a mano: la página Guardia remota del móvil enseña su id; añádelo a
   `remote_devices` en `guard.toml` y abre tú una sesión de Claude en un terminal de allí
   (`claude`, no una de fondo): la sesión que abres tú toma las listas.
2. Desde entonces, el panel remoto del móvil puede cambiar y aceptar las listas. Al
   aceptar, enseña lo que se ha añadido y quitado, y te pide marcar que esos cambios los
   hiciste o los pediste tú.

En cada petición, el panel comprueba tres cosas, y si alguna falla la página solo
enseña: que la petición llegó por Tailscale (en Linux, el kernel dice que la conexión es
de Tailscale, no de un programa de tu cuenta, como el asistente); que Tailscale dice qué
dispositivo la mandó, y es tuyo y está en la lista; y que no es este ordenador.

Autoriza solo dispositivos a los que el asistente no llega: tu móvil, no un ordenador en
el que trabaja Claude o al que llega por `ssh`. Desde ahí podría cambiar el guardia como
si fueras tú. Para una red más fuerte, activa
[Tailnet Lock](https://tailscale.com/kb/1226/tailnet-lock): sin él, los propios
servidores de Tailscale podrían añadir un dispositivo a tu red.

## Sesiones que se saltan las preguntas de Claude Code

Claude Code tiene un modo que se salta sus preguntas de permiso: `bypassPermissions`
(«saltarse los permisos»). No lo uses con el guardia. La documentación de Anthropic no
garantiza que en ese modo Claude Code te siga enseñando las preguntas del guardia, y en
una prueba con Claude Code 2.1.325 ejecutó un comando por el que el guardia preguntaba
sin enseñar la pregunta. Por eso, en ese modo el guardia para todo lo que en otro modo te
preguntaría: producción, máquinas intocables, la lista «preguntar», un push que
sobrescribe, una publicación, guardar una regla con «preguntarte antes». Claude te dice
qué quería hacer y por qué. Entonces puedes hacerlo tú, o abrir una sesión en otro modo y
permitirlo allí.

## En Codex (experimental)

El guardia también funciona en [Codex](https://developers.openai.com/codex/hooks), el
asistente de programación de OpenAI, como su hook `PreToolUse`. Se ha probado con Codex
CLI 0.170.0. Se configura con `augmented-brain codex install`, junto con el resto de
augmented brain en Codex: mira [Seguir en Codex](codex.es.md).

Codex no puede enseñarte una pregunta del guardia: cuando un hook pregunta, Codex ejecuta
el comando de todas formas. Por eso en Codex el guardia nunca pregunta. Todo lo que en
Claude Code te preguntaría se rechaza: producción, máquinas intocables, la lista
«preguntar», root en una máquina con excepción, una publicación, guardar una regla con
«preguntarte antes». El asistente te dice qué quería hacer. Entonces lo haces tú, o desde
una sesión de Claude Code.

Revisa lo mismo que en Claude Code: los comandos, los cambios de ficheros (el
`apply_patch` de Codex, también cuando va dentro de un comando) y las herramientas que
guardan una regla, el perfil o las listas del guardia.

`codex install` también apaga un ajuste de Codex, `unified_exec_tty`. Si está encendido,
el asistente puede abrir una terminal y escribir comandos en ella. Lo que escribe ahí no
pasa por el hook, así que el guardia no lo ve nunca. Y da por ti la confianza al hook del
guardia: Codex solo ejecuta un hook en el que confías.

Lo que conviene saber antes de fiarse de él:

- **Si el guardia falla, el comando pasa.** Claude Code para un comando cuando su hook se
  rompe. Codex no: un hook que acaba con un error distinto de `2`, tarda más que su
  `timeout` o contesta algo que Codex no entiende deja que el comando se ejecute.
  augmented brain contesta en unos milisegundos y acaba con `2` cuando no puede
  contestar. En Linux y macOS también se para si falta el programa; en Windows, no.
- **Deja puestas las protecciones de Codex.** Usa su aislamiento (`sandbox_mode =
  "workspace-write"`) y sus aprobaciones. El guardia es una red más, no las sustituye.
- **Una versión nueva necesita volver a confiar en sus hooks.** Codex confía en un hook
  tal como era: si una actualización lo cambia, Codex deja de ejecutarlo. `augmented-brain
  update` vuelve a confiar en él; `augmented-brain codex status` y `doctor` dicen cuándo
  hace falta.
- El guardia protege el `config.toml` y el `hooks.json` de Codex (en `~/.codex`, en la
  carpeta que diga `CODEX_HOME` y en el `.codex/` del proyecto), igual que los ajustes de
  Claude Code.

## Cuando algo le pasa

- **No se puede leer la configuración.** Entonces el guardia no puede saber tus listas.
  Te pregunta antes de cada `aws` y de cada `ssh` y similares (`scp`, `rsync`, `sftp`,
  `mosh`, `sshfs`, `autossh`), y antes de las herramientas que llaman a AWS. Para volver a una versión que funcionaba, lanza
  `augmented-brain config history` y después `augmented-brain config restore <número>`
  ([Versiones de la configuración](config-history.es.md)).
- **Falta el programa o está roto.** Claude Code para cada comando y cada cambio de
  fichero en vez de dejarlos pasar (Claude Code 2.1.295 o posterior; `doctor` avisa si
  es anterior). Si el propio guardia falla al revisar, rechaza esa acción y Claude te lo
  dice: es un error de augmented brain, del que puedes informar desde la página Ayuda del
  panel.
- **No se sabe cuál es la carpeta de configuración** (sin `HOME`, como en algunos
  servicios y contenedores), **o falta `config.toml` pero queda lo demás.** El guardia
  pregunta, como cuando no se puede leer la configuración.
- **`guard.toml` no se puede leer.** El guardia pregunta antes de cada commit y push
  hasta que se arregle o se quite.
- `augmented-brain doctor` prueba el guardia de verdad y te dice si no está funcionando.

## En detalle

Las listas de abajo dicen, comando a comando, qué para el guardia, qué pregunta y qué
lee dentro de otros comandos. No las necesitas para usarlo; están para cuando quieras
saber por qué se paró o se preguntó por un comando.

### Lo que para

- **Commits y pushes.** `git commit`, `git push`, y lo que publica como un push:
  `git subtree push`, `git send-pack`, `gh release create`, `glab release create`, y
  lo mismo por la API de GitHub (`gh api` escribiendo un fichero con `contents`, o una
  petición GraphQL, la otra API de GitHub, que fusiona o mueve una rama). Salvo que dejes a Claude en un repositorio ([más arriba](#deja-que-claude-haga-commit-en-un-repositorio)). Pedir ayuda sí pasa: `git
  commit --help`, `gh pr merge --help`, `su --version`.
- **Hacerse root.** `sudo`, `su` (y `sudo-rs`, `su-rs`), `doas`, `pkexec`, `run0`, `sudoedit`, `systemd-run`
  sin `--user`, `ssh root@…` (también `-o User=root`), un contenedor al que se le da la
  máquina entera (`docker run --privileged`, `-v /:/host`, `--pid=host`, el socket de
  Docker o uno de los discos de la máquina; también con `podman` y `nerdctl`, y `kubectl
  debug node/…`), y en Windows `gsudo`, `sudo`, `runas`, `Start-Process -Verb RunAs` y los
  comandos que cambian Windows como lo hace su administrador (`schtasks … /RL HIGHEST`,
  `sc create`, `reg add HKLM\…`). Claude te da el comando exacto para que lo ejecutes tú. Ejecutar como otro usuario (`sudo -u www-data …`) sí
  vale.
- **Secretos.** Un token o una clave escritos en un comando o en un fichero que escribe
  Claude. Los secretos se leen del llavero del sistema, de una variable de entorno o de un
  gestor de secretos. Nunca se escriben a mano.
- **Borrar tu carpeta personal o el disco entero.** `rm -r` de `~` o de `/`, también
  después de un `cd` (`cd ~ && rm -rf .`) o con un patrón que se lleva todo lo de dentro
  (`rm -rf ~/*`, `~/.*`), y en Windows se escriba como se escriba la ruta. También
  llevársela a otro sitio (`mv ~ …`) o vaciarla con `rsync --delete`.
- **PowerShell, salvo leer.** El guardia lee una parte pequeña de PowerShell: los cmdlets
  que solo leen (`Get-ChildItem`, `Get-Content`, `Get-CimInstance`, `Select-Object`,
  `Where-Object`, `Format-Table`…), unidos con `|`, con palabras, texto entre comillas y
  parámetros. Lo demás en PowerShell se para, sobre todo lo que podría esconder un comando
  dentro de uno que lee: `$( )`, `$variables`, bloques `{ }`, llamadas `[IO.File]::`, `&`,
  redirecciones, el escape `` ` ``. También un cmdlet que llega a otra máquina
  (`-ComputerName`), el entorno (`Env:`, donde suele haber secretos) y `cmd` desde Bash.
  `powershell -Command "…"` desde Bash se lee igual que la herramienta PowerShell. Lo que se
  para, Claude lo hace en Bash (Git Bash en Windows).

### Lo que te pregunta antes

- **Producción.** Un comando `aws` con un perfil que marcaste como producción. Mira todos
  los perfiles que puede usar el comando: `--profile`, `AWS_PROFILE`,
  `AWS_DEFAULT_PROFILE`, o `default` si no hay ninguno. Un comando `aws` que solo lee
  pasa sin preguntar: `describe-*`, `list-*` y `get-*`, `wait`, `help`, `logs tail`,
  `logs filter-log-events`, `cloudformation validate-template` y `s3 ls`. Salvo las
  lecturas que sacan un secreto o una credencial: `secretsmanager get-secret-value`,
  `ssm get-parameter*` con `--with-decryption`, los tokens de entrada de `ecr`, `eks` y
  `codeartifact`, las credenciales de `sts`, `sso` y `cognito-identity`,
  `lambda get-function*` (enseña las variables de entorno), `s3api get-object` y alguna
  más: esas preguntan. También pregunta ante una opción o un servicio que no reconoce, o
  que solo se sabe al ejecutar el comando. Igual con las herramientas que
  llaman a AWS por su cuenta: `cdk`, `sam`, `serverless`, `terraform`, `tofu`, `pulumi`,
  `eksctl`, `copilot`. Y cualquier otro programa con un perfil de producción puesto en el
  propio comando (`AWS_PROFILE=prod bash deploy.sh`): lo que ejecute puede llegar a AWS
  con él.
- **Máquinas que no se tocan.** `ssh`, `scp`, `rsync`, `sftp`, `mosh`, `sshfs` y
  `autossh` a una máquina que marcaste como intocable, también cuando solo pasan por ella
  (`-J`, `ProxyJump`, que llegan a una máquina a través de otra) o la nombran en `-o HostName`. `db01` y `db01.example.com` cuentan como la misma máquina.
- **Lanzar a mano un flujo de publicación** (`gh workflow run release`, o lo mismo por
  `gh api`). Saca una versión, así que decides tú, pero sin ir a un terminal: di que sí
  solo si has pedido tú esa versión ahora. Si dices que no, o nadie contesta, no se lanza
  nada. En una sesión que
  [se salta las preguntas de Claude Code](#sesiones-que-se-saltan-las-preguntas-de-claude-code)
  se para. Los demás flujos pasan; uno nombrado solo por su número también pregunta.
- **Pushes que reescriben la historia**, incluso donde Claude puede hacer push:
  `--force`, `--delete`, `--mirror`, `--prune`, o un nombre de rama escrito con
  `+` o `:` delante (la forma de git de decir «sobrescribe» o «borra»).
- **Pushes a otro sitio.** Un push desde un repositorio donde Claude puede hacer push, a
  una dirección que no es uno de sus remotos (una URL, otra carpeta). Si esa carpeta es
  un repositorio de tus listas, cuenta su propia respuesta.
- **git y gh con algo que el comando no enseña.** Ajustes de git que ejecutan un
  comando, traen un alias o apuntan a otro remoto u otro fichero de ajustes, se den como
  se den (`-c`, `GIT_CONFIG_PARAMETERS`, `git config`, `GIT_CONFIG_GLOBAL`); un cambio
  hecho con `gh api graphql`; volver a lanzar un flujo (`gh run rerun`) o lanzarlo
  con `repository_dispatch`; guardar un alias de gh o glab.
- **Lo que no puede leer.** Un programa dado como variable (`$TOOL deploy`), comandos
  anidados demasiado hondo (más de cuatro comandos, uno dentro de otro: `sudo`, `ssh`,
  `bash -c`, `find -exec`, un alias de git), un comando de más de 256 KB,
  `rm -rf "$DIR/"*` con una variable que puede estar vacía, un `rm -r .` después de un
  `cd` que no puede seguir, un script que no puede leer o de más de 64 KB, un script que
  el mismo comando escribe de una forma que no puede leer y luego ejecuta
  (`curl -o x.sh … && sh x.sh`). Y una shell que ejecuta lo que escribe un programa
  (`curl … | sh`: guárdalo en un fichero y ejecuta el fichero, y se lee), un script que
  es la salida de un comando (`source <(…)`), git, gh o glab cuando una variable dice
  qué hacen (`git $cmd`), `xargs` pasándole a git o a una shell las palabras que lee, y
  `rm -r "$(…)"`.
- **Los ajustes del propio guardia.** Claude nunca cambia por su cuenta la configuración
  de augmented brain ni los ajustes de Claude Code o de Codex, porque una línea ahí podría
  apagar una comprobación.

### Mira por dentro

El guardia lee lo que se ejecuta dentro de otros comandos: `ssh máquina '…'`,
`vagrant ssh -c` (y tras `--`), `docker exec`, `podman exec`, `kubectl exec`, `bash -c`, los bucles, lo
que una tubería le pasa a una shell (`echo 'sudo …' | bash`), los scripts cortos que
lanza Claude (`bash deploy.sh`, `./deploy.sh`), también cuando el mismo comando los
escribe antes (`echo '…' > x.sh && bash x.sh`), un fichero que lee una shell
(`bash < x.sh`, `cat x.sh | bash`), `env -S '…'`, las llaves y `$IFS` como los expande la
shell, los programas que ejecutan el resto de su línea (`strace`, `screen`, `tmux`,
`setpriv`, `sg`, `at`, y las shells `fish`, `tcsh`, `csh` y `mksh`), tus alias de git
(`git ci` cuando `ci` quiere decir `commit`) y los de gh y glab, y los comandos que git
lanza desde sus opciones y variables (`--upload-pack`, `difftool -x`, `GIT_SSH_COMMAND`,
`GIT_EDITOR`). Una shell que solo comprueba la sintaxis de un script
(`sh -n install.sh`, `bash -o noexec`) no ejecuta nada, así que pasa. Mira los comandos que Claude deja en
marcha para vigilar algo, y los de los ayudantes que Claude lanza (subagentes y flujos de
trabajo).

## Por dónde seguir

- [Configuración](configuration.es.md): cada lista, con un ejemplo.
- [Si algo falla](troubleshooting.es.md): cuando el guardia para algo que no debería.
