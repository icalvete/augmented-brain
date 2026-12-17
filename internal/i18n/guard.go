package i18n

// What the guard says when it blocks a command or asks the user first. The assistant
// reads it, and the user too when asked: so it is in the user's language.
var guardMessages = map[string]msg{
	"guard.unreadable": {
		en: "the tool call could not be read, so it was not checked. Try once more; if it happens again, stop retrying and tell the user.",
		es: "no se pudo leer la llamada a la herramienta, así que no se ha revisado. Inténtalo una vez más; si vuelve a pasar, no insistas y díselo al usuario.",
	},
	"guard.powershell.bash": {
		en: "`%s` run from Bash is not checked by augmented brain this way, so it is blocked: it reads PowerShell only as `powershell -Command \"…\"` with cmdlets that read, and cmd not at all. Do the same in POSIX syntax with Bash itself, or with the PowerShell tool. If it can only be done in cmd or PowerShell, give the user the exact command to run themselves, and wait for its output.",
		es: "augmented brain no revisa `%s` lanzado así desde Bash, así que se bloquea: de PowerShell solo lee `powershell -Command \"…\"` con cmdlets que leen, y cmd nada. Haz lo mismo con sintaxis POSIX en el propio Bash, o con la herramienta PowerShell. Si solo se puede hacer en cmd o PowerShell, dale al usuario el comando exacto para que lo lance él, y espera a su salida.",
	},
	"guard.powershell.syntax": {
		en: "augmented brain reads only simple PowerShell: cmdlets that read, with words, quoted text and parameters, joined by |. This one has `%s`, which it does not read ($ variables and $( ), { } blocks, [Type]:: calls, & and redirections, the ` escape, typographic quotes), so it is blocked. Write it without that, or do it with the Bash tool in POSIX syntax. If it can only be done this way, give the user the exact command to run themselves, and wait for its output.",
		es: "augmented brain solo lee PowerShell sencillo: cmdlets que leen, con palabras, texto entre comillas y parámetros, unidos con |. Este lleva `%s`, que no lee (variables $ y $( ), bloques { }, llamadas [Tipo]::, & y redirecciones, el escape `, comillas tipográficas), así que se bloquea. Escríbelo sin eso, o hazlo con la herramienta Bash con sintaxis POSIX. Si solo se puede hacer así, dale al usuario el comando exacto para que lo lance él, y espera a su salida.",
	},
	"guard.powershell.cmdlet": {
		en: "`%s` is not one of the PowerShell cmdlets augmented brain lets through: only those that read (Get-ChildItem, Get-Content, Get-Item, Get-CimInstance, Select-Object, Where-Object, Format-Table…). Do it with the Bash tool in POSIX syntax, where every rule applies. If it can only be done in PowerShell, give the user the exact command to run themselves, and wait for its output.",
		es: "`%s` no es uno de los cmdlets de PowerShell que augmented brain deja pasar: solo los que leen (Get-ChildItem, Get-Content, Get-Item, Get-CimInstance, Select-Object, Where-Object, Format-Table…). Hazlo con la herramienta Bash con sintaxis POSIX, donde se aplican todas las reglas. Si solo se puede hacer en PowerShell, dale al usuario el comando exacto para que lo lance él, y espera a su salida.",
	},
	"guard.powershell.remote": {
		en: "`%s` makes the cmdlet act on another machine or as another user, which augmented brain does not let through in PowerShell. Read this machine only; for another one, give the user the exact command to run themselves.",
		es: "`%s` hace que el cmdlet actúe en otra máquina o como otro usuario, y augmented brain no lo deja pasar en PowerShell. Lee solo esta máquina; para otra, dale al usuario el comando exacto para que lo lance él.",
	},
	"guard.powershell.provider": {
		en: "`%s` is not a file: the environment, the session's variables and functions may hold secrets, so augmented brain does not let PowerShell read them. If you need one value, use the Bash tool, or ask the user.",
		es: "`%s` no es un fichero: el entorno y las variables y funciones de la sesión pueden guardar secretos, así que augmented brain no deja que PowerShell los lea. Si necesitas un valor, usa la herramienta Bash, o pregunta al usuario.",
	},
	"guard.secret.command": {
		en: "the command has %s written in it. Read secrets from the system keychain, an environment variable or a secrets manager, never from the command line, and never ask the user to paste one in the chat.",
		es: "el comando contiene %s. Lee los secretos del llavero del sistema, de una variable de entorno o de un gestor de secretos, nunca de la línea de comandos, y nunca pidas al usuario que pegue uno en el chat.",
	},
	"guard.secret.inner": {
		en: "the command has %s written in it.",
		es: "el comando contiene %s.",
	},
	"guard.secret.write": {
		en: "the text has %s in it. Secrets never go into files: the code reads them from an environment variable, the system keychain or a secrets manager.",
		es: "el texto contiene %s. Los secretos nunca van en ficheros: el código los lee de una variable de entorno, del llavero del sistema o de un gestor de secretos.",
	},
	"guard.awskey": {
		en: "the command sets %s with a value written in it. Use an AWS profile (--profile or AWS_PROFILE) instead of keys on the command line.",
		es: "el comando da a %s un valor escrito en él. Usa un perfil de AWS (--profile o AWS_PROFILE) en vez de claves en la línea de comandos.",
	},
	"guard.depth": {
		en: "the command runs commands nested too deep, or makes too many words, for augmented brain to check; the user confirms it.",
		es: "el comando ejecuta comandos anidados demasiado hondo, o forma demasiadas palabras, para que augmented brain los revise; el usuario lo confirma.",
	},
	"guard.unknownsub": {
		en: "what %s does here is only known when it runs (`%s`), so augmented brain cannot check it; the user confirms it.",
		es: "lo que hace %s aquí solo se sabe al ejecutarlo (`%s`), así que augmented brain no puede revisarlo; el usuario lo confirma.",
	},
	"guard.stdin": {
		en: "%s runs the commands another program writes to it, which augmented brain cannot see beforehand; the user confirms it. To have it checked, save them to a file first and run that file.",
		es: "%s ejecuta las órdenes que le escribe otro programa, y augmented brain no puede verlas antes; el usuario lo confirma. Para que se revisen, guárdalas antes en un fichero y ejecuta ese fichero.",
	},
	"guard.procsubst": {
		en: "%s runs what a command writes (<(…)), which augmented brain cannot see beforehand; the user confirms it.",
		es: "%s ejecuta lo que escribe un comando (<(…)), y augmented brain no puede verlo antes; el usuario lo confirma.",
	},
	"guard.xargs": {
		en: "xargs gives %s words it reads, which here say what it runs; augmented brain cannot see them beforehand, so the user confirms it.",
		es: "xargs le pasa a %s palabras que lee, y aquí dicen qué ejecuta; augmented brain no puede verlas antes, así que el usuario lo confirma.",
	},
	"guard.toolong": {
		en: "the command is %d KB long, too long for augmented brain to check; the user confirms it.",
		es: "el comando mide %d KB, demasiado para que augmented brain lo revise; el usuario lo confirma.",
	},
	"guard.unknownprogram": {
		en: "the program this runs is only known when it runs (`%s`), so augmented brain cannot check it; the user confirms it.",
		es: "el programa que esto ejecuta solo se sabe al ejecutarlo (`%s`), así que augmented brain no puede revisarlo; el usuario lo confirma.",
	},
	"guard.script": {
		en: "the script %s runs a command that needs it: %s",
		es: "el script %s ejecuta un comando que lo necesita: %s",
	},
	"guard.script.unread": {
		en: "augmented brain cannot read the script %s (%s), so it cannot check what it runs; the user confirms it.",
		es: "augmented brain no puede leer el script %s (%s), así que no puede revisar lo que ejecuta; el usuario lo confirma.",
	},
	"guard.script.big": {
		en: "larger than %d KB",
		es: "pasa de %d KB",
	},
	"guard.script.written": {
		en: "the script %s is written by this same command, so augmented brain cannot read it before it runs; the user confirms it. Write the script first (with the Write tool), or download it in a command of its own, then run it in another.",
		es: "el script %s lo escribe este mismo comando, así que augmented brain no puede leerlo antes de que se ejecute; el usuario lo confirma. Escribe primero el script (con la herramienta Write), o descárgalo en un comando propio, y luego ejecútalo en otro.",
	},
	"guard.protected": {
		en: "%s holds the guard's settings (or Claude Code's): changing it can switch a check off. Only the user changes it; ask them, showing the change.",
		es: "%s guarda los ajustes del guardia (o los de Claude Code): cambiarlo puede apagar una comprobación. Solo lo cambia el usuario; pregúntale, enseñándole el cambio.",
	},

	// Root. The reason why comes last, in guard.root.
	"guard.root": {
		en: "this would run as root. Never become root: give the user the exact command to run themselves, and wait for its output. Running as another user (sudo -u <user>) is fine.",
		es: "esto se ejecutaría como root. Nunca te hagas root: dale al usuario el comando exacto para que lo lance él, y espera a su salida. Ejecutar como otro usuario (sudo -u <usuario>) sí vale.",
	},
	"guard.root.admin": {
		en: "`%s` runs as root (or as the administrator). %s",
		es: "`%s` se ejecuta como root (o como administrador). %s",
	},
	"guard.root.gsudo": {
		en: "`%s` would leave something elevated after the command (gsudo's cache, an elevated shell), go past the administrator (SYSTEM, TrustedInstaller) or run what augmented brain does not read, so it is blocked. Elevate one command at a time: `gsudo <command>`. If it must be done this way, give the user the exact command to run themselves, and wait for its output.",
		es: "`%s` dejaría algo elevado después del comando (la caché de gsudo, un shell elevado), iría más allá del administrador (SYSTEM, TrustedInstaller) o ejecutaría lo que augmented brain no lee, así que se bloquea. Eleva un comando cada vez: `gsudo <comando>`. Si hay que hacerlo así, dale al usuario el comando exacto para que lo lance él, y espera a su salida.",
	},
	"guard.root.runas": {
		en: "`%s` runs as the administrator in a way augmented brain does not read, so it is blocked. The one way it reads is `gsudo <command>`, which asks the user when this machine has a root exception. Otherwise give the user the exact command to run themselves, and wait for its output.",
		es: "`%s` se ejecuta como administrador de una forma que augmented brain no lee, así que se bloquea. La única que lee es `gsudo <comando>`, que pregunta al usuario cuando esta máquina tiene una excepción de root. Si no, dale al usuario el comando exacto para que lo lance él, y espera a su salida.",
	},
	"guard.root.windows": {
		en: "`%s` changes Windows as the administrator does (a task with the highest privileges, a service, the machine's registry). %s",
		es: "`%s` cambia Windows como lo hace el administrador (una tarea con privilegios máximos, un servicio, el registro de la máquina). %s",
	},
	"guard.root.runuser": {
		en: "`runuser` runs as root unless given another user. %s",
		es: "`runuser` se ejecuta como root si no se le da otro usuario. %s",
	},
	"guard.root.systemdrun": {
		en: "`systemd-run` starts the command as a system service, as root unless --user. %s",
		es: "`systemd-run` arranca el comando como un servicio del sistema, como root salvo con --user. %s",
	},
	"guard.root.container": {
		en: "`%s` gives the container the whole machine (%s): whatever runs in it runs as root here. %s",
		es: "`%s` le da al contenedor la máquina entera (%s): lo que se ejecute dentro se ejecuta como root aquí. %s",
	},
	"guard.root.machinectl": {
		en: "`machinectl %s` opens a shell as root unless given another user. %s",
		es: "`machinectl %s` abre una shell como root si no se le da otro usuario. %s",
	},
	"guard.root.su": {
		en: "`%s` switches to another user, root by default. %s",
		es: "`%s` cambia a otro usuario, root si no se le dice otro. %s",
	},
	"guard.root.ssh": {
		en: "this logs in to %s as root. %s",
		es: "esto entra en %s como root. %s",
	},
	// The machine, then the date and time the exception ends.
	// The reason root is denied comes first.
	"guard.root.changed": {
		en: "%s This machine's root exception does not count now: the guard's lists are not the ones the user last saw (something changed them outside the panel), and the exception may be what changed. It counts again once the user accepts the lists in the panel's Guard page.",
		es: "%s La excepción de root de esta máquina no cuenta ahora: las listas del guardia no son las que el usuario vio por última vez (algo las cambió fuera del panel) y la excepción puede ser lo que cambió. Vuelve a contar cuando el usuario acepte las listas en la página Guardia del panel.",
	},
	"guard.root.exception": {
		en: "this would run as root on %s, which has a temporary root exception until %s UTC (root_ask). The user confirms each command: say first what it does and why.",
		es: "esto se ejecutaría como root en %s, que tiene una excepción temporal para root hasta el %s UTC (root_ask). El usuario confirma cada comando: di antes qué hace y por qué.",
	},
	"guard.root.thismachine": {
		en: "this machine",
		es: "esta máquina",
	},

	// git, gh and glab.
	"guard.git.config": {
		en: "the git setting `%s` (given with -c, git config or git's variables) makes git run a command of its own, or take an alias, settings or a remote augmented brain cannot check; the user confirms it.",
		es: "el ajuste de git `%s` (con -c, git config o las variables de git) hace que git ejecute un comando propio, o tome un alias, ajustes o un remoto que augmented brain no puede revisar; el usuario lo confirma.",
	},
	"guard.git.configfile": {
		en: "`%s` has git read settings from a file augmented brain does not read, where an alias or a command may hide; the user confirms it.",
		es: "`%s` hace que git lea sus ajustes de un fichero que augmented brain no lee, donde puede esconderse un alias o un comando; el usuario lo confirma.",
	},
	"guard.git.pushto": {
		en: "this push goes to `%s`, a repository the assistant may not push to, even from one where it may. Leave the change ready and checked, and give the user the exact command to run themselves.",
		es: "este push va a `%s`, un repositorio donde el asistente no puede hacer push, aunque salga de uno donde sí. Deja el cambio listo y comprobado, y dale al usuario el comando exacto para que lo lance él.",
	},
	"guard.git.pushelsewhere": {
		en: "this push goes to `%s`, which is not a remote of the repository, so the repository lists say nothing of it. The user confirms where it goes. To push to a remote of the repository, name it (origin).",
		es: "este push va a `%s`, que no es un remoto del repositorio, así que las listas de repositorios no dicen nada de él. El usuario confirma adónde va. Para subir a un remoto del repositorio, nómbralo (origin).",
	},
	"guard.api.graphql": {
		en: "`%s api graphql` with a mutation, or with a query augmented brain cannot read (a file, a variable), changes things on the server. The user confirms it.",
		es: "`%s api graphql` con una mutación, o con una consulta que augmented brain no puede leer (un fichero, una variable), cambia cosas en el servidor. El usuario lo confirma.",
	},
	"guard.api.dispatch": {
		en: "`%s` starts workflows of the repository (repository_dispatch), and the guard cannot tell whether one publishes a version. The user confirms it.",
		es: "`%s` lanza flujos del repositorio (repository_dispatch), y el guardia no sabe si alguno saca una versión. El usuario lo confirma.",
	},
	"guard.gh.rerun": {
		en: "`%s` runs a workflow again, and the guard cannot tell whether it publishes a version. The user confirms it.",
		es: "`%s` vuelve a lanzar un flujo, y el guardia no sabe si saca una versión. El usuario lo confirma.",
	},
	"guard.gh.alias": {
		en: "`%s` keeps a command under another name, and later the guard may not see what it is. The user confirms it.",
		es: "`%s` guarda un comando con otro nombre, y luego el guardia puede no ver qué es. El usuario lo confirma.",
	},
	"guard.git.publish": {
		en: "`git %s` publishes like a git push, so it is for the user. Leave the change ready and checked, and give the user the exact command to run themselves.",
		es: "`git %s` publica como un git push, así que es cosa del usuario. Deja el cambio listo y comprobado, y dale al usuario el comando exacto para que lo lance él.",
	},
	// git commit or push, then the repository.
	"guard.git.ask": {
		en: "`git %s` in %s needs the user's go-ahead each time. %s Before asking, show them what would be committed or pushed.",
		es: "`git %s` en %s necesita el visto bueno del usuario cada vez. %s Antes de preguntar, enséñale lo que entraría en el commit o lo que se subiría.",
	},
	"guard.git.rewrite": {
		en: "this push rewrites or deletes what is on the remote (force, delete or mirror). The user confirms it each time, even in a repository the assistant may push to.",
		es: "este push reescribe o borra lo que hay en el remoto (force, delete o mirror). El usuario lo confirma cada vez, también en un repositorio donde el asistente puede hacer push.",
	},
	"guard.panel": {
		en: "the panel's token and pages are for the user: with them anyone could change the lists the guard answers to. Do not read panel.json or call the panel from a command. If a setting needs changing, tell the user what and why; they do it in the panel.",
		es: "el token y las páginas del panel son del usuario: con ellos se podrían cambiar las listas que el guardia respeta. No leas panel.json ni llames al panel desde un comando. Si hay que cambiar un ajuste, dile al usuario qué y por qué; lo hace él en el panel.",
	},
	"guard.claudecode": {
		en: "CLAUDECODE tells augmented brain that the assistant is running it, so the panel does not show you its address. Do not remove, change or empty it (env -u, unset, env -i). If the user needs the panel, they run augmented-brain panel in a terminal of their own.",
		es: "CLAUDECODE le dice a augmented brain que lo lanza el asistente, para que el panel no le enseñe su dirección. No la quites, cambies ni vacíes (env -u, unset, env -i). Si el usuario necesita el panel, lanza augmented-brain panel en un terminal suyo.",
	},
	"guard.hookbyhand": {
		en: "The hook that runs after a tool is Claude Code's to run: it is where the user's answer to an MCP server's question comes in, and run by hand it could record a yes nobody gave. To try it, use the tests (go test ./internal/hook/).",
		es: "El hook que corre después de una herramienta lo lanza Claude Code: por ahí entra la respuesta del usuario a la pregunta de un servidor MCP, y lanzado a mano podría apuntar un sí que nadie ha dado. Para probarlo, usa los tests (go test ./internal/hook/).",
	},
	"guard.changed": {
		en: "`%s` in %s would go through, but the guard's lists (repositories, root exceptions, profiles, hosts) are not the ones the user last saw: something changed them outside the panel. Say so, show what changed if you know, and ask the user to confirm. %s",
		es: "`%s` en %s pasaría, pero las listas del guardia (repositorios, excepciones de root, perfiles, hosts) no son las que el usuario vio por última vez: algo las cambió fuera del panel. Dilo, enseña qué cambió si lo sabes y pide al usuario que lo confirme. %s",
	},
	"guard.sealunread": {
		en: "`%s` in %s would go through, but the record of the guard's lists the user last saw cannot be read (%s), so the guard cannot tell whether something changed them. Say so and ask the user to confirm; `augmented-brain doctor` shows the problem. %s",
		es: "`%s` en %s pasaría, pero no se puede leer el registro de las listas del guardia que el usuario vio por última vez (%s), así que el guardia no sabe si algo las cambió. Dilo y pide al usuario que lo confirme; `augmented-brain doctor` enseña el problema. %s",
	},
	"guard.facts": {
		en: "Branch: %s. Remote: %s.",
		es: "Rama: %s. Remoto: %s.",
	},
	"guard.facts.nobranch": {en: "none (detached HEAD)", es: "ninguna (HEAD suelto)"},
	"guard.facts.noremote": {en: "none", es: "ninguno"},
	"guard.untouchable": {
		en: "%s is an untouchable repository: `%s` there is never allowed, whatever the other lists say. Do not look for another way. Tell the user what you wanted to do; only the user can change it, from the panel's Guard page.",
		es: "%s es un repositorio intocable: `%s` ahí nunca se permite, digan lo que digan las demás listas. No busques otra vía. Cuenta al usuario qué querías hacer; solo él puede cambiarlo, desde la página Guardia del panel.",
	},
	"guard.git.deny": {
		en: "`git %s` is for the user. Leave the change ready and checked, show what would be committed, and tell the user it is ready. If the user wants you to commit and push in this repository from now on, tell them where: the Guard page of the panel, which they open with /brain:panel. There they add it to the repositories where you commit freely, or to those where they are asked each time. Only the user can do it, not you; afterwards, use `git -C <repo>`.",
		es: "`git %s` es cosa del usuario. Deja el cambio listo y comprobado, enseña lo que entraría en el commit y dile al usuario que está listo. Si el usuario quiere que hagas commit y push en este repositorio a partir de ahora, dile dónde: la página Guardia del panel, que abre con /brain:panel. Allí lo añade a los repositorios donde haces commit libremente, o a aquellos donde se le pregunta cada vez. Solo puede hacerlo el usuario, no tú; después, usa `git -C <repo>`.",
	},
	"guard.git.named": {
		en: "`git %[1]s` was refused only because of how it is written: %[2]s is in the repository lists, but they go only by the repository the command names with `git -C` and its path written out, never by the folder a `cd` or the session leaves. Write it as `git -C %[3]s %[1]s …` and run it again. Do not ask the user to add the repository: it is already there.",
		es: "`git %[1]s` se ha negado solo por cómo está escrito: %[2]s está en las listas de repositorios, pero estas solo valen para el repositorio que el comando nombra con `git -C` y su ruta escrita entera, nunca para la carpeta en la que deja un `cd` o la sesión. Escríbelo como `git -C %[3]s %[1]s …` y lánzalo otra vez. No le pidas al usuario que añada el repositorio: ya está.",
	},
	"guard.git.unknown": {
		en: "`git %s`: the guard cannot tell which repository this is, because a `cd` or a `git -C` names it through a variable or a command, or a `cd` goes to a folder that is not there. The repository lists go only by `git -C` with the path written out: if the repository is in them, write it as `git -C <full path> …`, with no variable, and run it again. If it is not, it is for the user: leave the change ready and checked and tell the user.",
		es: "`git %s`: el guardia no puede saber qué repositorio es, porque un `cd` o un `git -C` lo nombra con una variable o un comando, o un `cd` va a una carpeta que no existe. Las listas de repositorios solo valen para `git -C` con la ruta escrita entera: si el repositorio está en ellas, escríbelo como `git -C <ruta entera> …`, sin variables, y lánzalo otra vez. Si no está, es cosa del usuario: deja el cambio listo y comprobado y díselo.",
	},
	"guard.api": {
		en: "`%s api` with this call merges, releases or moves a branch, like a git push, so it is for the user. Give the user the exact command to run themselves.",
		es: "`%s api` con esta llamada fusiona, publica una versión o mueve una rama, como un git push, así que es cosa del usuario. Dale al usuario el comando exacto para que lo lance él.",
	},
	"guard.dispatch": {
		en: "Starting the workflow `%s` by hand publishes a version (it is a release workflow). Allow it only if you asked for this release now. If you say no, nothing starts: you can run it yourself later, or press Run workflow on GitHub.",
		es: "Lanzar a mano el flujo `%s` saca una versión (es un flujo de publicación). Permítelo solo si has pedido tú esta versión ahora. Si dices que no, no se lanza nada: puedes lanzarlo tú más tarde, o pulsar Run workflow en GitHub.",
	},
	"guard.codex.noprompt": {
		en: "Codex cannot show the user a question from augmented brain's guard, so the guard refuses what it would ask about in Claude Code. What it would have asked: %s Do not look for another way to do it. Tell the user what you wanted to do and why: they can do it themselves, or from a Claude Code session.",
		es: "Codex no puede enseñar al usuario una pregunta del guardia de augmented brain, así que el guardia rechaza lo que en Claude Code preguntaría. Lo que habría preguntado: %s No busques otra forma de hacerlo. Dile al usuario qué querías hacer y por qué: puede hacerlo él, o desde una sesión de Claude Code.",
	},
	"guard.noprompt": {
		en: "This session runs in bypassPermissions mode, where Claude Code may not show the user a permission question, so the guard refuses what it would otherwise ask about. What it would have asked: %s Do not look for another way to do it. Tell the user what you wanted to do and why: they can do it themselves, or allow it from a session that is not in bypassPermissions.",
		es: "Esta sesión está en modo bypassPermissions, donde Claude Code puede no enseñar al usuario una pregunta de permiso, así que el guardia rechaza lo que en otro modo preguntaría. Lo que habría preguntado: %s No busques otra forma de hacerlo. Dile al usuario qué querías hacer y por qué: puede hacerlo él, o permitirlo desde una sesión que no esté en bypassPermissions.",
	},
	"guard.dispatch.bypass": {
		en: "Starting the workflow `%s` by hand publishes a version (it is a release workflow), and this session runs in bypassPermissions mode, where the user may never see the permission dialog. Leave the release ready and checked, and give the user the exact command to run themselves, or tell them to press Run workflow on GitHub.",
		es: "Lanzar a mano el flujo `%s` saca una versión (es un flujo de publicación), y esta sesión está en modo bypassPermissions, donde el usuario puede no ver nunca el diálogo de permiso. Deja la versión lista y comprobada, y dale al usuario el comando exacto para que lo lance él, o dile que pulse Run workflow en GitHub.",
	},
	"guard.dispatch.id": {
		en: "This starts the workflow `%s` by hand, named by its number, so the guard cannot tell whether it publishes a version. Name it by its file instead, or ask the user.",
		es: "Esto lanza a mano el flujo `%s`, nombrado por su número, así que el guardia no sabe si publica una versión. Nómbralo por su fichero, o pregunta al usuario.",
	},
	"guard.publish": {
		en: "`%s` publishes or merges, like a git push, so it is for the user. Leave the change ready and checked, and give the user the exact command to run themselves.",
		es: "`%s` publica o fusiona, como un git push, así que es cosa del usuario. Deja el cambio listo y comprobado, y dale al usuario el comando exacto para que lo lance él.",
	},
	// Merging a pull request: the command, then the repository.
	"guard.merge.ask": {
		en: "`%s` merges a pull request in %s, a repository where that needs the user's go-ahead each time (git_ask_repos). %s Before asking, show them which pull request it merges and what it changes.",
		es: "`%s` fusiona una pull request en %s, un repositorio donde eso necesita el visto bueno del usuario cada vez (git_ask_repos). %s Antes de preguntar, enséñale qué pull request fusiona y qué cambia.",
	},
	"guard.merge.cd": {
		en: "`%s` merges a pull request, and goes by git_allowed_repos and git_ask_repos only when the command names the repository, as `git -C` does for a push: write it as `cd <repo> && %s …`, with the repository's path, or, in the repository's own folder, name it with `-R owner/name`. As it is, it is for the user.",
		es: "`%s` fusiona una pull request, y va por git_allowed_repos y git_ask_repos solo cuando el comando nombra el repositorio, como `git -C` en un push: escríbelo como `cd <repo> && %s …`, con la ruta del repositorio, o, en la carpeta del propio repositorio, nómbralo con `-R dueño/nombre`. Tal como está, es para el usuario.",
	},
	"guard.merge.admin": {
		en: "`%s --admin` merges a pull request in %s skipping the branch's protection (its required checks and reviews). The user confirms it each time, even in a repository the assistant may merge in.",
		es: "`%s --admin` fusiona una pull request en %s saltándose la protección de la rama (sus comprobaciones y revisiones obligatorias). El usuario lo confirma cada vez, también en un repositorio donde el asistente puede fusionar.",
	},
	"guard.merge.unread": {
		en: "`%s` names its pull request in a way augmented brain cannot read, so it cannot tell which repository it merges in. Use the number of the pull request, run from the repository's folder.",
		es: "`%s` nombra su pull request de una forma que augmented brain no sabe leer, así que no puede saber en qué repositorio fusiona. Usa el número de la pull request, desde la carpeta del repositorio.",
	},
	// The command, the repository it names, then the folder it runs in.
	"guard.merge.remote": {
		en: "`%s` names %s, which is not a remote of %s, the repository the command runs in. Merging there is for the user: give them the exact command to run themselves.",
		es: "`%s` nombra %s, que no es un remoto de %s, el repositorio donde se ejecuta el comando. Fusionar ahí es cosa del usuario: dale el comando exacto para que lo lance él.",
	},

	// rm -r and find -delete.
	"guard.rm.var": {
		en: "`rm -r %s`: if %s is empty or unset, this deletes from the disk root or the current folder. Check the variable first (for example ${VAR:?}), or the user confirms it.",
		es: "`rm -r %s`: si %s está vacía o sin definir, esto borra desde la raíz del disco o desde la carpeta actual. Comprueba antes la variable (por ejemplo ${VAR:?}), o el usuario lo confirma.",
	},
	"guard.rm.subst": {
		en: "`rm -r` of a folder only known when the command runs ($(…)): if it comes out empty or as the home folder, this deletes far more than meant. The user confirms it.",
		es: "`rm -r` de una carpeta que solo se sabe al ejecutar ($(…)): si sale vacía o es la carpeta personal, esto borra mucho más de lo pensado. El usuario lo confirma.",
	},
	"guard.mv.home": {
		en: "`mv` of %s would take the user's home folder away with it; it is never run.",
		es: "`mv` de %s se llevaría con ella la carpeta personal del usuario; nunca se ejecuta.",
	},
	"guard.rsync.delete": {
		en: "`rsync --delete` into %s would delete what the user's home folder holds; it is never run.",
		es: "`rsync --delete` hacia %s borraría lo que guarda la carpeta personal del usuario; nunca se ejecuta.",
	},
	"guard.rm.all": {
		en: "`rm -r` of the whole disk is never run.",
		es: "`rm -r` de todo el disco nunca se ejecuta.",
	},
	"guard.rm.lost": {
		en: "`rm -r %s` after a cd the guard cannot follow: it cannot tell which folder this deletes. The user confirms it.",
		es: "`rm -r %s` después de un cd que el guardia no puede seguir: no sabe qué carpeta borra. El usuario lo confirma.",
	},
	"guard.rm.disk": {
		en: "`rm -r` of a whole disk (%s) is never run.",
		es: "`rm -r` de un disco entero (%s) nunca se ejecuta.",
	},
	"guard.rm.abovehome": {
		en: "`rm -r` of %s would delete the user's home folder with it; it is never run.",
		es: "`rm -r` de %s borraría con ella la carpeta personal del usuario; nunca se ejecuta.",
	},
	"guard.rm.home": {
		en: "`rm -r` of the user's whole home folder (%s) is never run. Delete the files or folders inside it that need to go, one by one.",
		es: "`rm -r` de toda la carpeta personal del usuario (%s) nunca se ejecuta. Borra uno a uno los ficheros o carpetas de dentro que sobren.",
	},
	"guard.find": {
		en: "`find` deletes everything it finds there: %s",
		es: "`find` borra todo lo que encuentra ahí: %s",
	},

	// Production AWS profiles and untouchable hosts.
	"guard.aws.env": {
		en: "this runs with the production AWS profile %s; the user confirms first.",
		es: "esto se ejecuta con el perfil de AWS de producción %s; el usuario lo confirma antes.",
	},
	"guard.aws.unknown": {
		en: "the AWS profile (%s) is only known when the command runs, and it may be a production one; the user confirms first.",
		es: "el perfil de AWS (%s) solo se sabe al ejecutar el comando, y puede ser uno de producción; el usuario lo confirma antes.",
	},
	"guard.aws.cli": {
		en: "this AWS command may use the production profile %s; the user confirms first.",
		es: "este comando de AWS puede usar el perfil de producción %s; el usuario lo confirma antes.",
	},
	// The tool (cdk, terraform…), then the profile.
	"guard.aws.tool": {
		en: "%s may run with the production AWS profile %s; the user confirms first.",
		es: "%s puede ejecutarse con el perfil de AWS de producción %s; el usuario lo confirma antes.",
	},
	"guard.aws.vault": {
		en: "aws-vault runs this with the production AWS profile %s; the user confirms first.",
		es: "aws-vault ejecuta esto con el perfil de AWS de producción %s; el usuario lo confirma antes.",
	},
	// The program, then the host.
	"guard.host": {
		en: "%s reaches %s, marked as untouchable; the user confirms first.",
		es: "%s llega a %s, marcado como intocable; el usuario lo confirma antes.",
	},
	// What may reach production (the next two), then why the configuration could not be read.
	"guard.guardfile": {
		en: "`%s` in %s would go through, but augmented brain cannot read guard.toml (%s), so it cannot tell whether this repository is one nothing may touch. The user confirms first; `augmented-brain doctor` shows how to fix the file.",
		es: "`%s` en %s pasaría, pero augmented brain no puede leer guard.toml (%s), así que no puede saber si este repositorio es uno que nada puede tocar. El usuario lo confirma antes; `augmented-brain doctor` enseña cómo arreglar el fichero.",
	},
	"guard.config": {
		en: "%s may reach production or an untouchable host, and augmented brain cannot tell: it cannot read its configuration (%s). The user confirms first; `augmented-brain doctor` shows how to fix the configuration.",
		es: "%s puede llegar a producción o a un host intocable, y augmented brain no puede saberlo: no puede leer su configuración (%s). El usuario lo confirma antes; `augmented-brain doctor` enseña cómo arreglar la configuración.",
	},
	"guard.config.changed": {
		en: "%s may reach production or an untouchable host, and the guard's lists are not the ones the user last saw: something changed them outside the panel, perhaps to take a profile or a host out. The user confirms first; say so, and that they can accept the lists in the panel's Guard page.",
		es: "%s puede llegar a producción o a un host intocable, y las listas del guardia no son las que el usuario vio por última vez: algo las cambió fuera del panel, quizá para quitar un perfil o un host. El usuario lo confirma antes; díselo, y que puede aceptar las listas en la página Guardia del panel.",
	},
	"guard.config.aws": {
		en: "this AWS command",
		es: "este comando de AWS",
	},
	// The program, then the host.
	"guard.config.to": {
		en: "%s to %s",
		es: "%s a %s",
	},
	// memory_trust = "ask": what is about to be saved (guard.trust.what.<tool>).
	"guard.trust.ask": {
		en: "this %s, which every session follows from now on. You chose to be asked first (memory_trust = \"ask\" in session.toml; the panel's Guard page changes it).",
		es: "esto %s, y todas las sesiones lo siguen desde ahora. Elegiste que se te pregunte antes (memory_trust = \"ask\" en session.toml; se cambia en la página Guardia del panel).",
	},
	"guard.trust.deny": {
		en: "this %s, and the user wants to be asked first (memory_trust = \"ask\" in session.toml). This session skips permission questions, so nothing was saved. Tell the user, word for word, what you were going to save: they can save it from a session that asks.",
		es: "esto %s, y el usuario quiere que se le pregunte antes (memory_trust = \"ask\" en session.toml). Esta sesión se salta las preguntas de permiso, así que no se ha guardado nada. Dile al usuario, palabra por palabra, lo que ibas a guardar: puede guardarlo desde una sesión que pregunte.",
	},
	"guard.trust.what.rule_new": {
		en: "saves a rule",
		es: "guarda una regla",
	},
	"guard.trust.what.note_retire": {
		en: "retires a rule",
		es: "retira una regla",
	},
	"guard.trust.what.profile_save": {
		en: "changes your profile",
		es: "cambia tu perfil",
	},
	// The machine, the date it ends, and what it is for as the assistant says it.
	"guard.rootsave.ask": {
		en: "the assistant wants to add a root exception: on %s, until %s (UTC). Until then, on that machine, it may run commands as root, the most powerful user, after you confirm each one. What for, in its words: %s. Say yes only if you asked for it.",
		es: "el asistente quiere añadir una excepción de root: en %s, hasta %s (UTC). Hasta entonces, en esa máquina, podrá lanzar comandos como root, el usuario con más poder, después de que confirmes cada uno. Para qué, en sus palabras: %s. Di que sí solo si lo has pedido tú.",
	},
	"guard.rootsave.deny": {
		en: "adding a root exception (on %s, until %s) always asks the user, and this session skips permission questions, so nothing was saved. Tell the user: they can add it from a session that asks, or in the panel's Guard page on this computer.",
		es: "añadir una excepción de root (en %s, hasta %s) siempre pregunta al usuario, y esta sesión se salta las preguntas de permiso, así que no se ha guardado nada. Díselo al usuario: puede añadirla desde una sesión que pregunte, o en la página Guardia del panel de este ordenador.",
	},
	"guard.trust.what.root_exception_save": {
		en: "adds a root exception",
		es: "añade una excepción de root",
	},
	"guard.trust.what.safety_save": {
		en: "adds to the guard's lists",
		es: "añade a las listas del guardia",
	},
}
