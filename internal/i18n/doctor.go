package i18n

// `augmented-brain doctor`, the health check.
var doctorMessages = map[string]msg{
	"doctor.unknownsettings": {
		en: "%s has settings this version does not know, and ignores them: %s",
		es: "%s tiene ajustes que esta versión no conoce, y no los tiene en cuenta: %s",
	},
	"doctor.unknownsettings.fix": {
		en: "correct the name in %s; if a newer augmented brain wrote it, update this one (augmented-brain update)",
		es: "corrige el nombre en %s; si lo escribió un augmented brain más nuevo, actualiza este (augmented-brain update)",
	},
	"doctor.noconfig": {
		en: "no configuration in %s",
		es: "no hay configuración en %s",
	},
	"doctor.noconfig.fix": {
		en: "run `augmented-brain init`",
		es: "lanza `augmented-brain init`",
	},
	"doctor.nobackup": {
		en: "space %s has no backup: if this computer is lost, so are its notes",
		es: "el espacio %s no tiene copia de seguridad: si pierdes este ordenador, pierdes sus notas",
	},
	"doctor.backupcut": {
		en: "a backup of space %s began at %s and never ended (the computer went off or it was stopped half way)",
		es: "una copia del espacio %s empezó el %s y no terminó (se apagó el ordenador o se paró a medias)",
	},
	"doctor.backupbehind": {
		en: "the last backup of space %s that went through was at %s, and its notes changed since: the automatic backup is not running",
		es: "la última copia buena del espacio %s fue el %s, y sus notas han cambiado desde entonces: la copia automática no se está haciendo",
	},
	"doctor.backupcheck.fix": {
		en: "run `augmented-brain backup` in a folder of the space: it backs up now, or says what stops it. If AB_NO_AUTO_BACKUP is set in your environment, the automatic backup is off",
		es: "lanza `augmented-brain backup` en una carpeta del espacio: hace la copia ahora, o dice qué lo impide. Si tienes AB_NO_AUTO_BACKUP en tu entorno, la copia automática está apagada",
	},
	"doctor.backuppassword": {
		en: "the address of space %s's backup holds a password or a token: it is kept in the configuration and in the backup itself",
		es: "la dirección de la copia del espacio %s lleva una contraseña o un token: queda guardada en la configuración y dentro de la propia copia",
	},
	"doctor.backuppassword.fix": {
		en: "let git keep the login instead (for GitHub, `gh auth setup-git`; or an ssh address), then run `augmented-brain backup setup %s` in a folder of the space. Change that password or token too: earlier copies still hold it",
		es: "deja que git guarde el acceso (en GitHub, `gh auth setup-git`; o usa una dirección ssh) y después lanza `augmented-brain backup setup %s` en una carpeta del espacio. Cambia también esa contraseña o token: las copias anteriores la siguen teniendo",
	},
	"doctor.nobackup.fix": {
		en: "ask Claude \"set up the backup\" in a folder of the space: it guides you step by step (you need a private repository, a place for your files on GitHub or similar, which it helps you create). Or, if you have one, run `augmented-brain backup setup <its address>` there",
		es: "pide a Claude «configura la copia de seguridad» en una carpeta del espacio: te guía paso a paso (hace falta un repositorio privado, un sitio para tus ficheros en GitHub o parecido, y te ayuda a crearlo). O, si ya tienes uno, lanza allí `augmented-brain backup setup <su dirección>`",
	},
	"doctor.badconfig.fix": {
		en: "go back to a version that worked: `augmented-brain config history`, then `augmented-brain config restore <number>`; or fix the file by hand",
		es: "vuelve a una versión que funcionaba: `augmented-brain config history` y después `augmented-brain config restore <número>`; o arregla el fichero a mano",
	},
	"doctor.config": {
		en: "configuration: %s",
		es: "configuración: %s",
	},
	"doctor.blankprofile": {
		en: "profile: not filled in yet; Claude will ask you in your first session",
		es: "perfil: aún sin rellenar; Claude te lo preguntará en tu primera sesión",
	},
	"doctor.profile": {
		en: "profile: %s",
		es: "perfil: %s",
	},
	"doctor.inspace": {
		en: "this folder belongs to space %q",
		es: "esta carpeta es del espacio %q",
	},
	"doctor.default": {
		en: "this folder is outside your spaces' folders: Claude uses the default space, %s",
		es: "esta carpeta está fuera de las de tus espacios: Claude usa el espacio por defecto, %s",
	},
	"doctor.nospace": {
		en: "this folder is outside your spaces; open Claude in one of them: %s",
		es: "esta carpeta está fuera de tus espacios; abre Claude en uno de ellos: %s",
	},
	"doctor.nomemory": {
		en: "space %s: memory folder %s: %v",
		es: "espacio %s: carpeta de la memoria %s: %v",
	},
	"doctor.nomemory.fix": {
		en: "create it, or fix the path in %s",
		es: "créala, o corrige la ruta en %s",
	},
	"doctor.invalid": {
		en: "space %s: %d notes are not valid",
		es: "espacio %s: %d notas no son válidas",
	},
	"doctor.invalid.newer": {
		en: "update with `augmented-brain update`: %d of them have a field only a newer version knows (or a typo); `augmented-brain check` inside the space lists them",
		es: "actualiza con `augmented-brain update`: %d tienen un campo que solo conoce una versión más nueva (o una errata); `augmented-brain check` dentro del espacio las lista",
	},
	"doctor.invalid.fix": {
		en: "run `augmented-brain check` inside the space to see them",
		es: "lanza `augmented-brain check` dentro del espacio para verlas",
	},
	"doctor.valid": {
		en: "space %s: %s, all valid",
		es: "espacio %s: %s, todas válidas",
	},
	"doctor.stale": {
		en: "space %s: %s is out of date",
		es: "espacio %s: %s está desfasado",
	},
	"doctor.journals": {
		en: "%s: %d tasks are over %d KB, too long to read in one go: %s",
		es: "%s: %d tareas pasan de %d KB, demasiado largas para leerlas de una vez: %s",
	},
	"doctor.rules": {
		en: "%s: the user's rules (%d, shared and of the space) take %d characters of every session start, about %d tokens; the longest: %s",
		es: "%s: las reglas del usuario (%d, compartidas y del espacio) ocupan %d caracteres de cada arranque de sesión, unos %d tokens; las más largas: %s",
	},
	"doctor.links": {
		en: "%s: %s to notes that do not exist: %s",
		es: "%s: %s a notas que no existen: %s",
	},
	"doctor.links.1": {
		en: "1 link",
		es: "1 enlace",
	},
	"doctor.links.n": {
		en: "%d links",
		es: "%d enlaces",
	},
	"doctor.links.fix": {
		en: "a note retired, renamed or with its id cut short: correct the link in the note (in %s), or ask Claude to",
		es: "una nota retirada, renombrada o con su id cortado: corrige el enlace en la nota (en %s), o pídeselo a Claude",
	},
	"doctor.shared.unreadable": {
		en: "shared.toml cannot be read, so the shared notes are not kept in step with your other computers: %v",
		es: "no se puede leer shared.toml, así que las notas compartidas no se mantienen al día con tus otros ordenadores: %v",
	},
	"doctor.shared.unreadable.fix": {
		en: "correct the file in the configuration folder, or connect the repository again: augmented-brain backup setup --shared <address>",
		es: "corrige el fichero en la carpeta de configuración, o vuelve a conectar el repositorio: augmented-brain backup setup --shared <dirección>",
	},
	"doctor.shared.norepo": {
		en: "the shared notes have a repository of their own, but %s is not a git repository",
		es: "las notas compartidas tienen repositorio propio, pero %s no es un repositorio git",
	},
	"doctor.shared.norepo.fix": {
		en: "connect it again: augmented-brain backup setup --shared <address>",
		es: "vuelve a conectarlo: augmented-brain backup setup --shared <dirección>",
	},
	"doctor.shared.cut": {
		en: "a sync of the shared notes began at %s and never ended (the computer went off or it was stopped half way)",
		es: "una sincronización de las notas compartidas empezó el %s y no terminó (se apagó el ordenador o se paró a medias)",
	},
	"doctor.shared.never": {
		en: "the shared notes are connected to %s, but have not been kept in step yet",
		es: "las notas compartidas están conectadas a %s, pero aún no se han sincronizado",
	},
	"doctor.shared.failed": {
		en: "the last sync of the shared notes, at %s, failed: %s",
		es: "la última sincronización de las notas compartidas, el %s, falló: %s",
	},
	"doctor.shared.fix": {
		en: "run augmented-brain backup: it shows the problem, and what to do",
		es: "lanza augmented-brain backup: enseña el problema y qué hacer",
	},
	"doctor.shared.ok": {
		en: "shared notes kept in step with %s; last time %s",
		es: "notas compartidas al día con %s; la última vez, el %s",
	},
	"doctor.primary.here": {
		en: "this is the primary computer: the only one that changes your profile and the rules for every space",
		es: "este es el ordenador principal: el único que cambia tu perfil y las reglas de todos los espacios",
	},
	"doctor.primary.there": {
		en: "the primary computer is %s: your profile and the rules for every space change there",
		es: "el ordenador principal es %s: tu perfil y las reglas de todos los espacios se cambian allí",
	},
	"doctor.primary.none": {
		en: "no computer is the primary one: any of them changes your profile and the rules for every space",
		es: "ningún ordenador es el principal: cualquiera cambia tu perfil y las reglas de todos los espacios",
	},
	"doctor.primary.unreadable": {
		en: "which computer is the primary one cannot be read (%v): this one leaves your profile and the rules for every space alone",
		es: "no se puede leer cuál es el ordenador principal (%v): este no toca tu perfil ni las reglas de todos los espacios",
	},
	"doctor.primary.foreign": {
		en: "%s changed %s on %s without being the primary computer (an earlier program there, or a Claude session started before its update)",
		es: "%s cambió %s el %s sin ser el ordenador principal (un programa anterior allí, o una sesión de Claude abierta antes de actualizarlo)",
	},
	"doctor.primary.foreign.fix": {
		en: "the change is in your notes already: keep it, or undo it by hand (git -C %s show %s shows it); update that computer and restart its Claude sessions",
		es: "el cambio ya está en tus notas: déjalo, o deshazlo a mano (git -C %s show %s lo enseña); actualiza ese ordenador y reinicia sus sesiones de Claude",
	},
	"doctor.primary.foreign.profile": {
		en: "your profile",
		es: "tu perfil",
	},
	"doctor.primary.foreign.byhand": {
		en: "A commit made by hand",
		es: "Un commit hecho a mano",
	},
	"doctor.primary.fix": {
		en: "on the computer that should be the primary one: augmented-brain computer primary",
		es: "en el ordenador que deba ser el principal: augmented-brain computer primary",
	},
	"doctor.links.shared": {
		en: "shared notes",
		es: "notas compartidas",
	},
	"doctor.rules.one": {
		en: "%s (%d)",
		es: "%s (%d)",
	},
	"doctor.rules.fix": {
		en: "they go whole to every session: a shorter rule costs less each time, and a rule's History section stays in its file",
		es: "van enteras a cada sesión: una regla más corta cuesta menos cada vez, y la sección Historia de una regla se queda en su fichero",
	},
	"doctor.journals.fix": {
		en: "run `augmented-brain check` inside the space: it moves their oldest journal entries to archive/journals/, with a line in the journal saying where",
		es: "lanza `augmented-brain check` dentro del espacio: mueve las entradas más antiguas de su diario a archive/journals/, con una línea en el diario que dice dónde",
	},
	"doctor.stale.fix": {
		en: "run `augmented-brain check` inside the space to rebuild it",
		es: "lanza `augmented-brain check` dentro del espacio para rehacerlo",
	},
	"doctor.tool": {
		en: "%s: %s",
		es: "%s: %s",
	},
	"doctor.notool": {
		en: "%s: not found",
		es: "%s: no encontrado",
	},
	"doctor.claude": {
		en: "Claude Code",
		es: "Claude Code",
	},
	"doctor.claude.fix": {
		en: "install it with: curl -fsSL https://claude.ai/install.sh | bash",
		es: "instálalo con: curl -fsSL https://claude.ai/install.sh | bash",
	},
	"doctor.git": {
		en: "git",
		es: "git",
	},
	"doctor.git.fix": {
		en: "install it with: %s",
		es: "instálalo con: %s",
	},
	"doctor.noanswer": {
		en: "No answer in time from Claude Code or the system: %s not checked",
		es: "Ni Claude Code ni el sistema han contestado a tiempo: %s sin comprobar",
	},
	"doctor.noanswer.fix": {
		en: "run augmented-brain doctor again in a while; if it happens again, run claude plugin list to see what Claude Code is waiting for",
		es: "vuelve a lanzar augmented-brain doctor dentro de un rato; si se repite, lanza claude plugin list para ver a qué espera Claude Code",
	},
	"doctor.part.plugin": {
		en: "the plugin and the guard",
		es: "el plugin y el guardia",
	},
	"doctor.part.codex": {
		en: "Codex",
		es: "Codex",
	},
	"doctor.part.admin": {
		en: "the administrator on Windows",
		es: "el administrador en Windows",
	},
	"doctor.part.remote": {
		en: "remote access",
		es: "el acceso remoto",
	},
	"doctor.part.worktrees": {
		en: "the tasks' worktrees",
		es: "los worktrees de las tareas",
	},
	"doctor.part.lingering": {
		en: "the background sessions",
		es: "las sesiones de fondo",
	},
	"doctor.plugin.unknown": {
		en: "Claude Code plugin: cannot tell (%v)",
		es: "plugin de Claude Code: no se puede saber (%v)",
	},
	"doctor.plugin.missing": {
		en: "Claude Code plugin %s: not installed",
		es: "plugin de Claude Code %s: no instalado",
	},
	"doctor.plugin.ok": {
		en: "Claude Code plugin %s: installed",
		es: "plugin de Claude Code %s: instalado",
	},
	"doctor.reach.machine": {
		en: "augmented brain acts in every Claude Code session of this computer (reach on the panel's Guard page)",
		es: "augmented brain actúa en todas las sesiones de Claude Code de este ordenador (reach, en la página Guardia del panel)",
	},
	"doctor.reach.spaces": {
		en: "augmented brain keeps to the folders of your spaces: outside them, no memory, and the guard only protects its own files and what your lists name (reach on the panel's Guard page)",
		es: "augmented brain se queda en las carpetas de tus espacios: fuera de ellas, ni memoria, y el guardia solo protege sus propios ficheros y lo que nombran tus listas (reach, en la página Guardia del panel)",
	},
	"doctor.reach.unsealed": {
		en: "guard.toml says augmented brain keeps to your spaces, but nobody accepted that change: until you do, it acts on the whole computer",
		es: "guard.toml dice que augmented brain se queda en tus espacios, pero nadie ha aceptado ese cambio: hasta que lo hagas, actúa en todo el ordenador",
	},
	"doctor.guardfile.bad": {
		en: "guard.toml cannot be read, so the guard asks about every commit and push (%s)",
		es: "guard.toml no se puede leer, así que el guardia pregunta por cada commit y push (%s)",
	},
	"doctor.guardfile.fix": {
		en: "fix or remove %s, or open the panel's Guard page",
		es: "arregla o quita %s, o abre la página Guardia del panel",
	},
	"doctor.untouchable": {
		en: "guard: %d untouchable repositories (no commit, push or merge there)",
		es: "guardia: %d repositorios intocables (ni commit, ni push, ni merge ahí)",
	},
	"doctor.untouchable.both": {
		en: "%s is untouchable and also in git_allowed_repos or git_ask_repos: the untouchable list wins, so the other entry does nothing",
		es: "%s es intocable y también está en git_allowed_repos o git_ask_repos: gana la lista de intocables, así que la otra entrada no hace nada",
	},
	"doctor.untouchable.both.fix": {
		en: "take it out of the other list, in the panel's Guard page",
		es: "quítalo de la otra lista, en la página Guardia del panel",
	},
	"doctor.guardchanged": {
		en: "guard: its lists (repositories, root exceptions, profiles, hosts) are not the ones saved when you last started a session or used the panel; something changed them. Until you accept them, a push or merge that the lists allow asks first",
		es: "guardia: sus listas (repositorios, excepciones de root, perfiles, hosts) no son las que se guardaron la última vez que empezaste una sesión o usaste el panel; algo las cambió. Hasta que las aceptes, un push o merge que las listas permiten pregunta antes",
	},
	"doctor.guardchanged.fix": {
		en: "look at the Guard page of this computer's panel and accept them (with no screen: `augmented-brain panel --no-browser` says how to reach it through SSH, and there you can authorize your phone for next time), or open a new session yourself in a terminal",
		es: "mira la página Guardia del panel de este ordenador y acéptalas (sin pantalla: `augmented-brain panel --no-browser` dice cómo llegar a él por SSH, y allí puedes autorizar tu móvil para la próxima vez), o abre tú una sesión nueva en un terminal",
	},
	"doctor.guardchanged.fix.devices": {
		en: "on a device you authorized, open the remote panel (`augmented-brain panel remote`), look at the Guard page and accept them; or do it on this computer's panel",
		es: "en un dispositivo que autorizaste, abre el panel remoto (`augmented-brain panel remote`), mira la página Guardia y acéptalas; o hazlo en el panel de este ordenador",
	},
	"doctor.panelremote.nolock": {
		en: "remote panel: %d device(s) may change the guard from it, and Tailnet Lock is off in your Tailscale network: Tailscale's own servers could add a device to it",
		es: "panel remoto: %d dispositivo(s) pueden cambiar el guardia desde él, y Tailnet Lock está apagado en tu red de Tailscale: los propios servidores de Tailscale podrían añadirle un dispositivo",
	},
	"doctor.panelremote.nolock.fix": {
		en: "turn on Tailnet Lock (https://tailscale.com/kb/1226/tailnet-lock), or take the devices away on the Guard page",
		es: "activa Tailnet Lock (https://tailscale.com/kb/1226/tailnet-lock), o quita los dispositivos en la página Guardia",
	},
	"doctor.sealunread": {
		en: "guard: the record of the lists you last saw cannot be read (%v), so the guard cannot tell whether something changed them. Until it can, a push or merge that the lists allow asks first",
		es: "guardia: no se puede leer el registro de las listas que viste por última vez (%v), así que el guardia no sabe si algo las cambió. Hasta que pueda, un push o merge que las listas permiten pregunta antes",
	},
	"doctor.sealunread.fix": {
		en: "check the permissions of the state folder inside the configuration folder (it must belong to you), then look at the Guard page of the panel and press accept",
		es: "revisa los permisos de la carpeta state dentro de la carpeta de configuración (tiene que ser tuya) y después mira la página Guardia del panel y pulsa aceptar",
	},
	"doctor.claudeold": {
		en: "Claude Code %s is older than %s: when the guard fails (it hangs, crashes or is missing), this version lets every command and file change through unchecked instead of stopping them",
		es: "Claude Code %s es anterior a la %s: cuando el guardia falla (se cuelga, se cae o no está), esta versión deja pasar sin revisar todos los comandos y cambios de ficheros en vez de pararlos",
	},
	"doctor.claudeold.fix": {
		en: "update Claude Code (`claude update`)",
		es: "actualiza Claude Code (`claude update`)",
	},
	"doctor.guard.ok": {
		en: "guard: it blocks a risky command, as it should",
		es: "guardia: bloquea un comando arriesgado, como debe",
	},
	"doctor.guard.fail": {
		en: "guard: a test command that must be blocked was not (%s); risky commands go through unchecked",
		es: "guardia: un comando de prueba que debía bloquear no lo bloqueó (%s); los comandos arriesgados pasan sin revisar",
	},
	"doctor.guard.cannotrun": {
		en: "guard: the program could not check a test command (%s). Until this is fixed, Claude Code stops every command and file change the assistant tries (Claude Code 2.1.295 or later; older versions let them all through unchecked)",
		es: "guardia: el programa no pudo revisar un comando de prueba (%s). Hasta que se arregle, Claude Code para todos los comandos y cambios de ficheros que intente el asistente (Claude Code 2.1.295 o posterior; las versiones anteriores los dejan pasar todos sin revisar)",
	},
	"doctor.guard.fix": {
		en: "make sure `augmented-brain` is on your PATH or in ~/.local/bin (the installer puts it there), then run `augmented-brain doctor` again",
		es: "comprueba que `augmented-brain` está en tu PATH o en ~/.local/bin (el instalador lo pone ahí) y lanza otra vez `augmented-brain doctor`",
	},
	"doctor.lists": {
		en: "guard: %d production AWS profiles and %d untouchable hosts, for every space on this machine",
		es: "guardia: %d perfiles de AWS de producción y %d máquinas intocables, para todos los espacios de esta máquina",
	},
	"doctor.rootask": {
		en: "guard: root on %s asks you, until %s UTC (root_ask)",
		es: "guardia: root en %s te pregunta, hasta el %s UTC (root_ask)",
	},
	"doctor.elevated": {
		en: "guard: augmented brain runs as the administrator here, so Claude Code started the same way does everything as the administrator, and the guard cannot tell",
		es: "guardia: augmented brain se ejecuta aquí como administrador, así que Claude Code arrancado igual lo hace todo como administrador, y el guardia no lo puede saber",
	},
	"doctor.elevated.fix": {
		en: "close this terminal and open one without \"Run as administrator\"; for one command as the administrator, Claude uses gsudo, which asks you when the machine has a root exception",
		es: "cierra este terminal y abre uno sin «Ejecutar como administrador»; para un comando como administrador, Claude usa gsudo, que te pregunta cuando la máquina tiene una excepción de root",
	},
	"doctor.gsudocache": {
		en: "guard: gsudo keeps its elevation (CacheMode Auto), so a script the guard let through can become the administrator without a prompt",
		es: "guardia: gsudo guarda su elevación (CacheMode Auto), así que un script que el guardia dejó pasar puede hacerse administrador sin que se pregunte nada",
	},
	"doctor.gsudocache.fix": {
		en: "in a terminal of your own: gsudo config CacheMode Explicit",
		es: "en un terminal tuyo: gsudo config CacheMode Explicit",
	},
	"doctor.rootask.expired": {
		en: "guard: the root exception for %s ended on %s UTC: it no longer does anything",
		es: "guardia: la excepción de root de %s terminó el %s UTC: ya no hace nada",
	},
	"doctor.rootask.expired.fix": {
		en: "remove it from root_ask in %s, or give it a new date",
		es: "quítala de root_ask en %s, o ponle otra fecha",
	},
	"doctor.rootask.bad": {
		en: "guard: the root exception %q cannot be read, so it grants nothing",
		es: "guardia: la excepción de root %q no se puede leer, así que no permite nada",
	},
	"doctor.rootask.fix": {
		en: "remove it from root_ask in %s, or write it as \"<host> until <date>\" (2026-10-31, or 2026-10-31T23:59Z)",
		es: "quítala de root_ask en %s, o escríbela como \"<máquina> until <fecha>\" (2026-10-31, o 2026-10-31T23:59Z)",
	},
	"doctor.oldservers": {
		en: "%d Claude sessions open on this computer still run an earlier augmented brain (from before the update to %s): their augmented brain tools may fail",
		es: "%d sesiones de Claude abiertas en este ordenador siguen con un augmented brain anterior (de antes de actualizar a la %s): sus herramientas de augmented brain pueden fallar",
	},
	"doctor.oldservers.fix": {
		en: "augmented-brain session restart --old updates the idle ones without restarting them: each stays open, only its augmented brain restarts",
		es: "augmented-brain session restart --old pone al día las que están quietas sin reiniciarlas: cada una sigue abierta, solo se reinicia su augmented brain",
	},
	"doctor.memory": {
		en: "a Claude window on this computer is using %s GB of memory (%s, process %d); normal is about 0.5 GB, and if it keeps growing the system may close it, with every Claude session in it",
		es: "una ventana de Claude en este ordenador usa %s GB de memoria (%s, proceso %d); lo normal es unos 0,5 GB, y si sigue creciendo el sistema puede cerrarla, con todas sus sesiones de Claude",
	},
	"doctor.memory.fix": {
		en: "in that window, park the task in progress and go on in a new one",
		es: "en esa ventana, aparca la tarea en curso y sigue en una nueva",
	},
	"doctor.memory.vscode": {
		en: "VS Code's extension host",
		es: "el host de extensiones de VS Code",
	},
	"doctor.memory.claude": {
		en: "Claude in a terminal",
		es: "Claude en un terminal",
	},
	"doctor.automemory": {
		en: "Claude Code keeps a memory of its own for these folders too (%s): a second memory, next to the space's, that loads at the start and drifts from it",
		es: "Claude Code guarda además una memoria propia para estas carpetas (%s): una segunda memoria, junto a la del espacio, que se carga al empezar y se desvía de ella",
	},
	"doctor.automemory.fix": {
		en: "turn it off: add \"autoMemoryEnabled\": false to %s (what is already in it stays, and you can bring it into the space with `augmented-brain import`)",
		es: "apágala: añade \"autoMemoryEnabled\": false a %s (lo que ya tiene se queda, y puedes traerlo al espacio con `augmented-brain import`)",
	},
	"doctor.exposed": {
		en: "space %s: other users of this computer can read its notes (%s)",
		es: "espacio %s: otros usuarios de este ordenador pueden leer sus notas (%s)",
	},
	"doctor.exposed.fix": {
		en: "run `augmented-brain check` in a folder of the space: it makes them yours only",
		es: "lanza `augmented-brain check` en una carpeta del espacio: las deja solo para ti",
	},
	"doctor.nolists": {
		en: "guard: this machine was restored from a backup, and backups do not carry the guard's lists (production AWS profiles, untouchable hosts) nor the repositories Claude may commit in. Until you give them again, nothing asks before touching production, and Claude commits nowhere",
		es: "guardia: esta máquina se recuperó de una copia de seguridad, y las copias no llevan las listas del guardia (perfiles de AWS de producción, máquinas intocables) ni los repositorios donde Claude puede hacer commit. Hasta que los vuelvas a dar, nada pregunta antes de tocar producción, y Claude no hace commit en ninguno",
	},
	"doctor.nolists.fix": {
		en: "open a Claude session: it offers to ask for them. Or add `production_aws_profiles` and `untouchable_hosts` under `language`, and `git_allowed_repos` in each space, in %s",
		es: "abre una sesión de Claude: se ofrece a preguntártelas. O añade `production_aws_profiles` y `untouchable_hosts` bajo `language`, y `git_allowed_repos` en cada espacio, en %s",
	},
	"doctor.nodefault": {
		en: "no default space: no backup keeps your profile, and sessions outside every space's folder load none",
		es: "no hay espacio por defecto: ninguna copia de seguridad guarda tu perfil, y las sesiones fuera de las carpetas de los espacios no cargan ninguno",
	},
	"doctor.nodefault.fix": {
		en: "add `default_space = \"%s\"` (or another of your spaces) under `language` in %s",
		es: "añade `default_space = \"%s\"` (u otro de tus espacios) debajo de `language` en %s",
	},
}
