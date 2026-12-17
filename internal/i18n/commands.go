package i18n

// The other commands: check, space, backup, restore, update, uninstall.
var commandMessages = map[string]msg{
	"notes.1": {
		en: "1 note",
		es: "1 nota",
	},
	"notes.n": {
		en: "%d notes",
		es: "%d notas",
	},
	"problems.1": {
		en: "1 problem",
		es: "1 problema",
	},
	"problems.n": {
		en: "%d problems",
		es: "%d problemas",
	},
	"space.show": {
		en: "space:  %s\nmemory: %s",
		es: "espacio: %s\nmemoria: %s",
	},
	"computer.show": {
		en: "This computer is called %s for augmented brain: its backups and its remote sessions are known by that name.",
		es: "Este ordenador se llama %s para augmented brain: sus copias y sus sesiones remotas se conocen por ese nombre.",
	},
	"computer.system": {
		en: "This computer has no name of its own for augmented brain yet: it uses the system's, %s. If another computer of yours has the same one, give it its own: augmented-brain computer name %s",
		es: "Este ordenador aún no tiene nombre propio para augmented brain: usa el del sistema, %s. Si otro ordenador tuyo se llama igual, dale uno propio: augmented-brain computer name %s",
	},
	"computer.bad": {
		en: "%q cannot be a computer's name: use lowercase letters, digits and dashes, 30 at most, such as %s",
		es: "%q no puede ser el nombre de un ordenador: usa minúsculas, cifras y guiones, 30 como mucho, como %s",
	},
	"computer.saved": {
		en: "This computer is now called %s for augmented brain. New backups and remote sessions take that name; the backups you already have stay where they are.",
		es: "Este ordenador se llama ahora %s para augmented brain. Las copias y las sesiones remotas nuevas llevan ese nombre; las copias que ya tienes siguen donde están.",
	},
	"computer.remote": {
		en: "Remote access is set up: run `augmented-brain remote install` again so its sessions take the new name.",
		es: "El acceso remoto está instalado: vuelve a lanzar `augmented-brain remote install` para que sus sesiones lleven el nombre nuevo.",
	},
	"usage.computer": {
		en: "Usage: augmented-brain computer (this computer's name and role), augmented-brain computer name NAME (give it one) or augmented-brain computer primary (make it the primary computer)",
		es: "Uso: augmented-brain computer (el nombre y el papel de este ordenador), augmented-brain computer name NOMBRE (darle uno) o augmented-brain computer primary (hacerlo el ordenador principal)",
	},
	"computer.role.none": {
		en: "None of your computers is the primary one: any of them changes your profile and the rules for every space. To have only one do it: augmented-brain computer primary, on that one.",
		es: "Ninguno de tus ordenadores es el principal: cualquiera cambia tu perfil y las reglas de todos los espacios. Para que solo lo haga uno: augmented-brain computer primary, en ese.",
	},
	"computer.role.primary": {
		en: "This is your primary computer: the only one that changes your profile and the rules for every space.",
		es: "Este es tu ordenador principal: el único que cambia tu perfil y las reglas de todos los espacios.",
	},
	"computer.role.secondary": {
		en: "Your primary computer is %s: your profile and the rules for every space change there, not here.",
		es: "Tu ordenador principal es %s: tu perfil y las reglas de todos los espacios se cambian allí, no aquí.",
	},
	"computer.role.unnamed": {
		en: "another computer",
		es: "otro ordenador",
	},
	"computer.role.unreadable": {
		en: "Which computer is the primary one cannot be read (%v): until it is fixed, this one does not change your profile or the rules for every space. Running augmented-brain computer primary on the computer that should be it writes it again.",
		es: "No se puede leer cuál es el ordenador principal (%v): hasta arreglarlo, este no cambia tu perfil ni las reglas de todos los espacios. Lanzar augmented-brain computer primary en el ordenador que deba serlo lo escribe de nuevo.",
	},
	"computer.primary.noshared": {
		en: "Your shared notes are not kept in step with other computers, so there is no other computer to hold back. Connect them first: augmented-brain backup setup --shared",
		es: "Tus notas compartidas no se mantienen al día con otros ordenadores, así que no hay otro ordenador al que frenar. Conéctalas primero: augmented-brain backup setup --shared",
	},
	"computer.primary.nopull": {
		en: "What your other computers pushed could not be brought (%v), so this computer was not made the primary one: it could undo a choice made on another. Try again when there is a connection.",
		es: "No se ha podido traer lo que subieron tus otros ordenadores (%v), así que este no se ha hecho el principal: podría deshacer lo elegido en otro. Vuelve a probar cuando haya conexión.",
	},
	"computer.primary.nopush": {
		en: "This computer is the primary one here, but it could not be pushed to your other computers (%v). The next backup sends it: augmented-brain backup",
		es: "Este ordenador ya es el principal aquí, pero no se ha podido subir para tus otros ordenadores (%v). La próxima copia lo manda: augmented-brain backup",
	},
	"computer.primary.already": {
		en: "This is already your primary computer.",
		es: "Este ya es tu ordenador principal.",
	},
	"computer.primary.saved": {
		en: "%s is now your primary computer: from now on, your profile and the rules for every space change only here. Your other computers see it at their next session.",
		es: "%s es ahora tu ordenador principal: desde ahora, tu perfil y las reglas de todos los espacios solo se cambian aquí. Tus otros ordenadores lo verán en su próxima sesión.",
	},
	"computer.primary.taken": {
		en: "%s is now your primary computer, instead of %s: from now on, your profile and the rules for every space change only here. Your other computers see it at their next session.",
		es: "%s es ahora tu ordenador principal, en lugar de %s: desde ahora, tu perfil y las reglas de todos los espacios solo se cambian aquí. Tus otros ordenadores lo verán en su próxima sesión.",
	},
	"space.none": {
		en: "%s is not inside any space's work folder.\nSpaces: %s",
		es: "%s no está dentro de la carpeta de trabajo de ningún espacio.\nEspacios: %s",
	},
	"config.missing": {
		en: "%v.\nRun `augmented-brain init` to create one.",
		es: "%v.\nLanza `augmented-brain init` para crearla.",
	},
	"config.unknown": {
		en: "%s: unknown settings: %s",
		es: "%s: ajustes desconocidos: %s",
	},
	// One unknown setting of guard.toml or session.toml, with the known one it looks like.
	"config.unknown.near": {
		en: "%s (did you mean %s?)",
		es: "%s (¿querías decir %s?)",
	},
	// What is wrong with the configuration file (config.toml).
	"config.nodir": {
		en: "the configuration folder is unknown: HOME is not set, nor AB_CONFIG_DIR",
		es: "no se sabe cuál es la carpeta de configuración: no están puestas ni HOME ni AB_CONFIG_DIR",
	},
	"config.notfound": {
		en: "no configuration found in %s",
		es: "no hay ninguna configuración en %s",
	},
	"config.language": {
		en: "language %q is not one of %s",
		es: "language %q no es ninguno de estos: %s",
	},
	"config.nospaces": {
		en: "no spaces declared",
		es: "no hay ningún espacio declarado",
	},
	"config.defaultspace": {
		en: "default_space %q is not one of the spaces (%s)",
		es: "default_space %q no es ninguno de los espacios (%s)",
	},
	"config.nomemory": {
		en: "space %q: memory folder is missing",
		es: "espacio %q: falta la carpeta de memoria (memory)",
	},
	"config.badspacename": {
		en: "the space %q has a name that cannot be used: a space's name holds only letters, digits, dots, dashes and underscores, and starts with a letter or a digit. Rename it in %s: change its line [spaces.…] to a plain name, such as [spaces.work], and write the same name in default_space and in remote.toml if they name it. Its notes stay where they are",
		es: "el espacio %q tiene un nombre que no se puede usar: el nombre de un espacio solo lleva letras, cifras, puntos, guiones y guiones bajos, y empieza por una letra o una cifra. Cámbialo en %s: pon en su línea [spaces.…] un nombre sencillo, como [spaces.trabajo], y escribe el mismo nombre en default_space y en remote.toml si lo nombran. Sus notas siguen donde están",
	},
	"config.nospace": {
		en: "%s has no space %q",
		es: "%s no tiene ningún espacio %q",
	},
	"config.wouldbreak": {
		en: "the change would break %s, so it was not made",
		es: "el cambio estropearía %s, así que no se ha hecho",
	},
	"config.rootask.form": {
		en: "%q is not \"<host> until <date>\"",
		es: "%q no tiene la forma \"<host> until <fecha>\"",
	},
	"config.rootask.date": {
		en: "%q: the date %q is neither a day (2026-10-31) nor a time (2026-10-31T23:59Z)",
		es: "%q: la fecha %q no es ni un día (2026-10-31) ni una hora (2026-10-31T23:59Z)",
	},
	"config.rootask.past": {
		en: "the date %s has already passed: an exception must end later than now",
		es: "la fecha %s ya ha pasado: una excepción tiene que acabar después de ahora",
	},
	"config.rootask.far": {
		en: "the date %s is too far: an exception ends within %d days, and is added again if it is still needed",
		es: "la fecha %s queda demasiado lejos: una excepción acaba en %d días como mucho, y se vuelve a añadir si aún hace falta",
	},
	"format.newer": {
		en: "%s was written by a newer augmented brain (format %d; this one knows up to %d): run `augmented-brain update` before using it here",
		es: "%s lo escribió un augmented brain más nuevo (formato %d; este conoce hasta el %d): lanza `augmented-brain update` antes de usarlo aquí",
	},
	// Moving notes to a new format: the folder, the format numbers, what the step does,
	// what went wrong and where the copy from before is.
	"format.notversion": {
		en: "%s: %q is not a format version",
		es: "%s: %q no es una versión de formato",
	},
	"format.copying": {
		en: "copying %s before moving it to format %d: %v",
		es: "al copiar %s antes de pasarlo al formato %d: %v",
	},
	"format.noway": {
		en: "no way from format %d to %d",
		es: "no hay forma de pasar del formato %d al %d",
	},
	"format.moving": {
		en: "moving %s from format %d to %d (%s): %v; a copy from before is in %s",
		es: "al pasar %s del formato %d al %d (%s): %v; hay una copia de antes en %s",
	},
	"check.newer": {
		en: "%s: the field %q is not one this version knows. A newer augmented brain wrote it: update with `augmented-brain update`. If it is a typo, fix it in the note's header.",
		es: "%s: este programa no conoce el campo %q. Lo escribió una versión más nueva de augmented brain: actualiza con `augmented-brain update`. Si es una errata, corrígela en la cabecera de la nota.",
	},
	"check.summary": {
		en: "space %s: %s, %s",
		es: "espacio %s: %s, %s",
	},
	"secret.an AWS access key": {
		en: "an AWS access key",
		es: "una clave de acceso de AWS",
	},
	"secret.an AWS temporary access key": {
		en: "an AWS temporary access key",
		es: "una clave temporal de AWS",
	},
	"secret.an AWS secret key": {
		en: "an AWS secret key",
		es: "una clave secreta de AWS",
	},
	"secret.a GitHub token": {
		en: "a GitHub token",
		es: "un token de GitHub",
	},
	"secret.a GitLab token": {
		en: "a GitLab token",
		es: "un token de GitLab",
	},
	"secret.an Anthropic API key": {
		en: "an Anthropic API key",
		es: "una clave de la API de Anthropic",
	},
	"secret.an OpenAI API key": {
		en: "an OpenAI API key",
		es: "una clave de la API de OpenAI",
	},
	"secret.a Google API key": {
		en: "a Google API key",
		es: "una clave de la API de Google",
	},
	"secret.a Slack token": {
		en: "a Slack token",
		es: "un token de Slack",
	},
	"secret.a Google AI Studio API key": {
		en: "a Google AI Studio API key",
		es: "una clave de Google AI Studio",
	},
	"secret.a PostHog personal API key": {
		en: "a PostHog personal API key",
		es: "una clave personal de PostHog",
	},
	"secret.an Elasticsearch API key": {
		en: "an Elasticsearch API key",
		es: "una clave de la API de Elasticsearch",
	},
	"secret.a Telegram bot token": {
		en: "a Telegram bot token",
		es: "un token de bot de Telegram",
	},
	"secret.a Stripe secret key": {
		en: "a Stripe secret key",
		es: "una clave secreta de Stripe",
	},
	"secret.an npm token": {
		en: "an npm token",
		es: "un token de npm",
	},
	"secret.a Hugging Face token": {
		en: "a Hugging Face token",
		es: "un token de Hugging Face",
	},
	"secret.a Docker Hub token": {
		en: "a Docker Hub token",
		es: "un token de Docker Hub",
	},
	"secret.a SendGrid API key": {
		en: "a SendGrid API key",
		es: "una clave de API de SendGrid",
	},
	"secret.a private key": {
		en: "a private key",
		es: "una clave privada",
	},
	"check.private": {
		en: "  ✓ %s is now readable by you only (it was readable by other users of this computer)",
		es: "  ✓ %s ya solo lo puedes leer tú (lo podían leer otros usuarios de este ordenador)",
	},
	"check.secret": {
		en: "%s has a secret written in it (%s). The backup refuses to upload it until it is taken out: keep it in your keychain or a secrets manager.",
		es: "%s tiene un secreto escrito (%s). La copia de seguridad no lo sube hasta que se quite: guárdalo en tu llavero o en un gestor de secretos.",
	},
	"check.shared": {
		en: "shared notes (%s): %s, %s",
		es: "notas compartidas (%s): %s, %s",
	},
	"check.journal": {
		en: "Moved the oldest journal entries of a long task to %s (a line in its journal says so).",
		es: "Movidas las entradas más antiguas del diario de una tarea larga a %s (una línea de su diario lo dice).",
	},
	"check.rebuilt": {
		en: "%s rebuilt",
		es: "%s rehecho",
	},
	"check.format": {
		en: "notes moved from format %d to %d (%s); a copy from before is in %s",
		es: "notas pasadas del formato %d al %d (%s); hay una copia de antes en %s",
	},
	"check.repo": {
		en: "%s: repository %s is in none of the work folders (%s). Was it moved, renamed or deleted? Fix repos: in the note.",
		es: "%s: el repositorio %s no está en ninguna carpeta de trabajo (%s). ¿Se movió, cambió de nombre o se borró? Corrige repos: en la nota.",
	},
	"holdback.deleted": {
		en: "deleted by hand on %s",
		es: "borrada a mano en %s",
	},
	"backup.setup": {
		en: "Space %s will back up to %s. Run `augmented-brain backup` to make the first copy.",
		es: "El espacio %s hará sus copias en %s. Lanza `augmented-brain backup` para hacer la primera.",
	},
	"backup.shared.nogh": {
		en: "Without an address, this needs gh, GitHub's program, signed in. Run the installer again and say yes to gh, or give the address of a private git repository: augmented-brain backup setup --shared <url>",
		es: "Sin dirección, esto necesita gh, el programa de GitHub, con la sesión iniciada. Vuelve a lanzar el instalador y di que sí a gh, o da la dirección de un repositorio git privado: augmented-brain backup setup --shared <url>",
	},
	"backup.shared.primary": {
		en: "%s is the primary computer of your shared notes: the only one that changes your profile and the rules for every space. Your other computers propose changes, and it shows them to you. To move the role: augmented-brain computer primary, on another computer.",
		es: "%s es el ordenador principal de tus notas compartidas: el único que cambia tu perfil y las reglas de todos los espacios. Tus otros ordenadores proponen cambios, y él te los enseña. Para pasar el papel: augmented-brain computer primary, en otro ordenador.",
	},
	"backup.shared.primary.later": {
		en: "This computer could not be made the primary one of your shared notes yet (%s). Run augmented-brain computer primary when there is a connection.",
		es: "Este ordenador aún no se ha podido hacer el principal de tus notas compartidas (%s). Lanza augmented-brain computer primary cuando haya conexión.",
	},
	"backup.shared.found": {
		en: "Your other computers keep your shared notes in %s: this one joins them.",
		es: "Tus otros ordenadores guardan tus notas compartidas en %s: este se une a ellos.",
	},
	"backup.shared.setup": {
		en: "Your shared notes, your profile and the names of your secrets will be kept in step through %s. Run `augmented-brain backup` to make the first copy, or to join what is already there.",
		es: "Tus notas compartidas, tu perfil y los nombres de tus secretos se mantendrán al día a través de %s. Lanza `augmented-brain backup` para hacer la primera copia, o para unirte a lo que ya hay allí.",
	},
	"backup.shared.name": {
		en: "shared notes",
		es: "notas compartidas",
	},
	"backup.saved": {
		en: "✓ %s: changes saved and pushed to %s",
		es: "✓ %s: cambios guardados y subidos a %s",
	},
	"backup.same": {
		en: "✓ %s: nothing new; %s is up to date",
		es: "✓ %s: nada nuevo; %s está al día",
	},
	"backup.failed": {
		en: "✗ %s: %v",
		es: "✗ %s: %v",
	},
	"backup.secrets": {
		en: "✗ %s: nothing was backed up: these files hold secrets, remove them first: %s",
		es: "✗ %s: no se ha copiado nada: estos ficheros tienen secretos, quítalos primero: %s",
	},
	"backup.conflict": {
		en: "✗ %s: nothing was backed up: another machine changed the same notes (%s). Open %s, run `git merge origin/main`, keep the right version of each, commit, and back up again",
		es: "✗ %s: no se ha copiado nada: otra máquina cambió las mismas notas (%s). Abre %s, lanza `git merge origin/main`, quédate con la versión buena de cada una, haz commit y vuelve a copiar",
	},
	"backup.leftout": {
		en: "! %s: left out of the backup, bigger than %[3]d MB: %[2]s. Move them out of the notes folder.",
		es: "! %s: fuera de la copia, de más de %[3]d MB: %[2]s. Sácalos de la carpeta de notas.",
	},
	"restore.done": {
		en: "✓ Space %s restored: its notes are in %s",
		es: "✓ Espacio %s recuperado: sus notas están en %s",
	},
	"restore.unsafe": {
		en: "The backup asked for %s, a place a backup may not choose (outside your home folder, or in its hidden or system folders, where the computer runs what it finds). The space went to the usual place instead. If you want it elsewhere, restore again with --memory and --work.",
		es: "La copia pedía %s, un sitio que una copia no puede elegir (fuera de tu carpeta personal, o en sus carpetas ocultas o del sistema, donde el ordenador ejecuta lo que encuentra). El espacio ha ido al sitio de siempre. Si lo quieres en otro, recupéralo otra vez con --memory y --work.",
	},
	"restore.where": {
		en: "  Notes: %s\n  Work folder: %s",
		es: "  Notas: %s\n  Carpeta de trabajo: %s",
	},
	"restore.secrets": {
		en: "The backup names %d secrets this computer's keychain does not have (only their names travel, never their values). Store each one with the command under it, which asks for the value:",
		es: "La copia nombra %d secretos que el llavero de este ordenador no tiene (solo viajan sus nombres, nunca su valor). Guarda cada uno con el comando que va debajo, que te pide el valor:",
	},
	"restore.secrets.locked": {
		en: "The backup names %d secrets, and whether this computer has them cannot be known yet: %s",
		es: "La copia nombra %d secretos, y aún no se puede saber si este ordenador los tiene: %s",
	},
	"restore.secrets.unknown": {
		en: "The backup names %d secrets whose place in this computer's keychain could not be checked (only their names travel, never their values). If they are not there, store them:",
		es: "La copia nombra %d secretos que no se ha podido comprobar si están en el llavero de este ordenador (solo viajan sus nombres, nunca su valor). Si no están, guárdalos:",
	},
	"restore.norepos": {
		en: "The backup let Claude commit and push (or ask you first) in %s. A restore never brings that back, since someone else may have changed the backup: if you still want it, add them to git_allowed_repos (or git_ask_repos) of the space in %s.",
		es: "La copia dejaba a Claude hacer commit y push (o preguntarte antes) en %s. Un restore nunca lo trae, porque alguien podría haber cambiado la copia: si lo sigues queriendo, añádelos a git_allowed_repos (o git_ask_repos) del espacio en %s.",
	},
	"restore.nolists": {
		en: "The guard's lists (production AWS profiles, untouchable hosts) and the repositories Claude may commit in are not in any backup: your first Claude session offers to ask for the lists again. Until then, nothing asks before touching production.",
		es: "Las listas del guardia (perfiles de AWS de producción, máquinas intocables) y los repositorios donde Claude puede hacer commit no van en ninguna copia: tu primera sesión de Claude se ofrece a preguntarte las listas otra vez. Hasta entonces, nada pregunta antes de tocar producción.",
	},
	"restore.next": {
		en: "Now open Claude in it:\n  cd %s && claude",
		es: "Ahora abre Claude en él:\n  cd %s && claude",
	},
	"update.current": {
		en: "✓ augmented brain %s is the latest version.",
		es: "✓ augmented brain %s es la última versión.",
	},
	"update.found": {
		en: "augmented brain %s → %s: updating…",
		es: "augmented brain %s → %s: actualizando…",
	},
	"update.noreach": {
		en: "cannot reach GitHub to see the latest version: %v",
		es: "no puedo llegar a GitHub para ver la última versión: %v",
	},
	"update.failed": {
		en: "the update did not finish: %v",
		es: "la actualización no ha terminado: %v",
	},
	"update.notdone": {
		en: "the update did not finish: the program is still %s, not %s. Nothing else changed; run `augmented-brain update` again later.",
		es: "la actualización no ha terminado: el programa sigue siendo la %s, no la %s. No ha cambiado nada más; vuelve a lanzar `augmented-brain update` más tarde.",
	},
	"update.envignored": {
		en: "%s is set, but `update` ignores it: a program setting it should not decide where the update comes from. It updates from GitHub (`--from <address>` is for tests).",
		es: "%s está puesta, pero `update` no le hace caso: no debe decidir de dónde viene la actualización un programa que la haya puesto. Actualiza desde GitHub (`--from <dirección>` es para pruebas).",
	},
	"update.from": {
		en: "Updating from %s, not from GitHub.",
		es: "Actualizando desde %s, no desde GitHub.",
	},
	"update.badfrom": {
		en: "--from %s: the address must be https://, file:// or http:// to this computer (127.0.0.1, localhost) or to the host of a test VM (10.0.2.2). Nothing was updated.",
		es: "--from %s: la dirección tiene que ser https://, file:// o http:// a este ordenador (127.0.0.1, localhost) o al anfitrión de una máquina virtual de pruebas (10.0.2.2). No se ha actualizado nada.",
	},
	"update.broken": {
		en: "the update did not finish: the program in place does not start (`augmented-brain version` fails). Install it again with the installer: https://icalvete.github.io/augmented-brain/",
		es: "la actualización no ha terminado: el programa instalado no arranca (`augmented-brain version` falla). Vuelve a instalarlo con el instalador: https://icalvete.github.io/augmented-brain/es/",
	},
	"update.before.check": {
		en: "Before updating, the health check found this (it was there before the new version):",
		es: "Antes de actualizar, la revisión ha encontrado esto (ya estaba antes de la versión nueva):",
	},
	"update.before.stop": {
		en: "The backup failed, so nothing was updated: that copy is the way back. Fix it and run `augmented-brain update` again (or `augmented-brain update --force` to update anyway).",
		es: "La copia de seguridad ha fallado, así que no se ha actualizado nada: esa copia es la vuelta atrás. Arréglalo y vuelve a lanzar `augmented-brain update` (o `augmented-brain update --force` para actualizar igualmente).",
	},
	"update.before.ok": {
		en: "✓ Health check before updating: nothing wrong.",
		es: "✓ Revisión antes de actualizar: todo bien.",
	},
	"update.before.backup": {
		en: "Backing up every space before updating…",
		es: "Copia de seguridad de todos los espacios antes de actualizar…",
	},
	"update.after.none": {
		en: "✓ No Claude session is still running the old version.",
		es: "✓ Ninguna sesión de Claude sigue con la versión vieja.",
	},
	"update.after.old": {
		en: "%d open Claude sessions still run the old version: their augmented brain tools may fail until they are restarted.",
		es: "%d sesiones de Claude abiertas siguen con la versión vieja: sus herramientas de augmented brain pueden fallar hasta que las reinicies.",
	},
	"update.after.again": {
		en: "Run `augmented-brain session restart --old` again when the sessions above have finished their answer. `augmented-brain doctor` says whether any is left.",
		es: "Vuelve a lanzar `augmented-brain session restart --old` cuando las sesiones de arriba terminen su respuesta. `augmented-brain doctor` dice si queda alguna.",
	},
	"update.after.restart": {
		en: "Run `augmented-brain session restart --old`: it updates the idle ones without restarting them (each stays open, only its augmented brain restarts). One busy answering waits: run it again when it has finished. `augmented-brain doctor` says whether any is left.",
		es: "Lanza `augmented-brain session restart --old`: pone al día las que están quietas sin reiniciarlas (cada una sigue abierta, solo se reinicia su augmented brain). Una que está respondiendo espera: vuelve a lanzarlo cuando termine. `augmented-brain doctor` dice si queda alguna.",
	},
	"update.codex": {
		en: "✓ augmented brain in Codex up to date, its hooks trusted again. Open a new Codex session to use it.",
		es: "✓ augmented brain en Codex al día, con sus hooks de nuevo de confianza. Abre una sesión nueva de Codex para usarlo.",
	},
	"update.plugin": {
		en: "✓ Claude Code plugin up to date. Restart Claude (close and open the app or the session) to use it.",
		es: "✓ Plugin de Claude Code al día. Reinicia Claude (cierra y abre la app o la sesión) para usarlo.",
	},
	"uninstall.plan": {
		en: "This removes augmented brain:",
		es: "Esto quita augmented brain:",
	},
	"uninstall.plugin": {
		en: "its Claude Code plugin",
		es: "su plugin de Claude Code",
	},
	"uninstall.leftovers": {
		en: "what Claude Code keeps of the plugin: its cache, its data and its server's logs",
		es: "lo que Claude Code guarda del plugin: su caché, sus datos y los registros de su servidor",
	},
	"uninstall.notes": {
		en: "%s (%d notes)",
		es: "%s (%d notas)",
	},
	"uninstall.notes.other": {
		en: "%s (%d notes; the %d other files or folders in it stay)",
		es: "%s (%d notas; los otros %d ficheros o carpetas que hay dentro se quedan)",
	},
	"uninstall.notes.stay": {
		en: "⚠ %s stays as it is: %s.",
		es: "⚠ %s se queda como está: %s.",
	},
	"uninstall.why.home": {
		en: "it is your home folder, or holds it",
		es: "es tu carpeta personal, o la contiene",
	},
	"uninstall.why.work": {
		en: "it holds the work folder %s, not only notes",
		es: "contiene la carpeta de trabajo %s, no solo notas",
	},
	"uninstall.why.notnotes": {
		en: "it does not look like a notes folder (it has no MEMORY.md and no .augmented-brain/format)",
		es: "no parece una carpeta de notas (no tiene MEMORY.md ni .augmented-brain/format)",
	},
	"uninstall.why.git": {
		en: "it is a git repository, and not this space's backup",
		es: "es un repositorio de git, y no es la copia de seguridad del espacio",
	},
	"uninstall.config.stay": {
		en: "⚠ %s stays as it is: it has no %s, so it may not be augmented brain's configuration folder.",
		es: "⚠ %s se queda como está: no tiene %s, así que puede que no sea la carpeta de configuración de augmented brain.",
	},
	"uninstall.remote": {
		en: "the remote access, stopped first: %s",
		es: "el acceso remoto, parado antes que nada: %s",
	},
	"uninstall.sessions": {
		en: "the sessions opened for tasks, closed first: %s",
		es: "las sesiones abiertas para tareas, cerradas antes que nada: %s",
	},
	"uninstall.sessions.unknown": {
		en: "Could not see whether sessions opened for tasks are running: %v",
		es: "No he podido ver si siguen abiertas sesiones de tareas: %v",
	},
	"uninstall.ownsession": {
		en: "This session, opened for task %s, stays open: close it yourself when this ends.",
		es: "Esta sesión, abierta para la tarea %s, sigue abierta: ciérrala tú cuando esto acabe.",
	},
	"uninstall.firstfailed": {
		en: "Nothing else was removed: the remote access or a task's session could not be stopped, and without the plugin it would go on with no guard, and with no program to take it away. Fix the error above and run `augmented-brain uninstall` again.",
		es: "No he quitado nada más: no he podido parar el acceso remoto o la sesión de una tarea, y sin el plugin seguiría funcionando sin guardia, y sin el programa que sabe quitarlo. Arregla el error de arriba y vuelve a lanzar `augmented-brain uninstall`.",
	},
	"uninstall.donekept": {
		en: "✓ augmented brain removed. The folders above marked ⚠ stay as they were: delete them yourself if you are sure.",
		es: "✓ augmented brain quitado. Las carpetas marcadas arriba con ⚠ se quedan como estaban: bórralas tú si estás seguro.",
	},
	"uninstall.keeptools": {
		en: "Claude Code, its app and git stay.",
		es: "Claude Code, su app y git se quedan.",
	},
	"uninstall.nobackup": {
		en: "⚠ These notes have no backup, so they will be gone for good: %s. To keep them, answer no and set up the backup first (augmented-brain backup setup), or copy the folders somewhere else.",
		es: "⚠ Estas notas no tienen copia de seguridad, así que se perderán para siempre: %s. Para conservarlas, responde que no y configura antes la copia (augmented-brain backup setup), o copia las carpetas a otro sitio.",
	},
	"update.nobackup": {
		en: "No space has a backup: this update goes ahead without a copy to go back to. `augmented-brain doctor` says how to set one up.",
		es: "Ningún espacio tiene copia de seguridad: esta actualización sigue sin una copia a la que volver. `augmented-brain doctor` dice cómo configurarla.",
	},
	"uninstall.backups": {
		en: "Your backups are not deleted: %s. To delete one on GitHub: gh repo delete <owner/name>.",
		es: "Tus copias de seguridad no se borran: %s. Para borrar una en GitHub: gh repo delete <usuario/nombre>.",
	},
	"uninstall.doneall": {
		en: "✓ augmented brain removed, notes and configuration included. To start again: the same install command.",
		es: "✓ augmented brain quitado, con tus notas y tu configuración. Para empezar de nuevo: el mismo comando de instalación.",
	},
	"uninstall.keep": {
		en: "Your notes stay where they are: %s. Claude Code, its app and git stay too.",
		es: "Tus notas se quedan donde están: %s. Claude Code, su app y git también se quedan.",
	},
	"uninstall.ask": {
		en: "Go ahead? (yes, no)",
		es: "¿Sigo? (sí, no)",
	},
	"uninstall.nothing": {
		en: "Nothing removed.",
		es: "No he quitado nada.",
	},
	"uninstall.selfpath": {
		en: "The program stays at %s: its path holds a %% or a quote, which the cleanup cannot carry. Delete the file by hand.",
		es: "El programa se queda en %s: su ruta lleva un %% o unas comillas, que la limpieza no puede llevar. Borra el fichero a mano.",
	},
	"uninstall.keptself": {
		en: "The program stays at %s: the plugin could not be removed completely, and while it is there Claude Code needs the program to check commands (without it, it stops every command and file change). Fix the error above and run `augmented-brain uninstall` again.",
		es: "El programa se queda en %s: el plugin no se pudo quitar del todo, y mientras esté, Claude Code necesita el programa para revisar los comandos (sin él, para todos los comandos y cambios de ficheros). Arregla el error de arriba y vuelve a lanzar `augmented-brain uninstall`.",
	},
	"uninstall.done": {
		en: "✓ augmented brain removed. To have it back: the same install command; your notes are still there.",
		es: "✓ augmented brain quitado. Para volver a tenerlo: el mismo comando de instalación; tus notas siguen ahí.",
	},
	"args.extra": {
		en: "This command does not take: %s. Run `augmented-brain help` to see what it takes.",
		es: "Este comando no lleva: %s. Lanza `augmented-brain help` para ver qué lleva.",
	},
	"usage": {
		en: `augmented brain: memory, method and a guard for AI coding assistants.

Usage:
  augmented-brain init         set up augmented brain: the work and personal spaces and the plugin (--custom: choose them yourself)
  augmented-brain space        show which space this folder belongs to
  augmented-brain space add    add another space (work, personal…)
  augmented-brain computer     this computer's name, for its backups and remote sessions (computer name NAME: give it one) (computer primary: the only one that changes your profile and shared rules)
  augmented-brain check        check the notes of this folder's space and rebuild its index
  augmented-brain doctor       say what is missing, and how to fix it
  augmented-brain keychain     say whether the keychain is open, and how to open it
  augmented-brain secrets copy   how the encrypted copy of your secrets' values stands (secrets copy on: turn it on, with a passphrase) (secrets copy off: turn it off)
  augmented-brain secrets copy now   bring that copy up to date now (--mine: this computer's values win)
  augmented-brain secrets restore   put back in the keychain the secrets of the encrypted copy it lacks
  augmented-brain import DIR   bring in a memory of Claude Code (--map FILE, --repos-base DIR; --apply to write it)
  augmented-brain backup       save this folder's space to its private repository (--all: every space)
  augmented-brain backup setup URL   connect this folder's space to a private git repository
  augmented-brain restore URL  bring a space back from its backup, on a new machine
  augmented-brain panel        open the panel in your browser: see and edit your tasks, inbox, profile… (panel remote: from your other devices) (panel stop: stop it)
  augmented-brain remote install    keep Claude reachable from another computer, also after a reboot
  augmented-brain remote uninstall  stop that and remove it
  augmented-brain remote status     say whether it runs, and what is missing
  augmented-brain codex install     set augmented brain up in Codex, to carry on a task there (codex uninstall: remove it) (codex status: how it stands)
  augmented-brain telegram connect  let your assistant use your own Telegram account (telegram status: how it stands) (telegram disconnect: end it) (telegram waits: the replies your tasks wait for) (telegram check: look for them now)
  augmented-brain dispatch on       bring what comes in by mail and Jira to its task, every few minutes (dispatch off: stop it) (dispatch status: how it goes) (dispatch now: a pass now)
  augmented-brain session start TASK   open a remote session of its own for a task, in its folder (--folder DIR) (Linux, Windows)
  augmented-brain session stop TASK    close it (session list: the open ones)
  augmented-brain session restart SESSION  restart a Claude session with the program of now (--old: every one still on an earlier one)
  augmented-brain watch pr N   follow pull request N until it is merged, fails or passes, and say so (--task TASK: also in the task)
  augmented-brain watch question ID  wait until you answer in the panel a program's question in a task session, and say the answer (a session runs it)
  augmented-brain config history    the last versions of your configuration, and what changed in one (config history N)
  augmented-brain config restore N  go back to version N (the current one is kept as a version first)
  augmented-brain clean        remove what working with Claude Code leaves behind: worktrees of sessions that ended, old scratch folders (shows it first; --yes: do not ask)
  augmented-brain update       update augmented brain and its Claude Code plugin
  augmented-brain uninstall    remove the program and the plugin (your notes stay; --all: start from scratch)
  augmented-brain mcp          run the MCP server (your assistant starts it, not you)
  augmented-brain hook EVENT   answer an assistant hook: session-start, pre-tool-use, user-prompt-submit, stop, post-compact, session-end, pre-mcp-call, elicitation, post-tool-use, post-tool-use-failure, update-check
  augmented-brain version      show the version
  augmented-brain help COMMAND what a command does, its options and an example (also: COMMAND --help)
`,
		es: `augmented brain: memoria, método y un guardia para asistentes de programación con IA.

Uso:
  augmented-brain init         prepara augmented brain: los espacios trabajo y personal y el plugin (--custom: elígelos tú)
  augmented-brain space        dice de qué espacio es esta carpeta
  augmented-brain space add    añade otro espacio (trabajo, personal…)
  augmented-brain computer     el nombre de este ordenador, para sus copias y sesiones remotas (computer name NOMBRE: darle uno) (computer primary: el único que cambia tu perfil y las reglas comunes)
  augmented-brain check        revisa las notas del espacio de esta carpeta y rehace su índice
  augmented-brain doctor       dice qué falta y cómo arreglarlo
  augmented-brain keychain     dice si el llavero está abierto y cómo abrirlo
  augmented-brain secrets copy   cómo está la copia cifrada del valor de tus secretos (secrets copy on: activarla, con una frase de paso) (secrets copy off: desactivarla)
  augmented-brain secrets copy now   pone esa copia al día ahora (--mine: ganan los valores de este ordenador)
  augmented-brain secrets restore   devuelve al llavero los secretos de la copia cifrada que le falten
  augmented-brain import DIR   trae una memoria de Claude Code (--map FICHERO, --repos-base DIR; --apply para escribirla)
  augmented-brain backup       guarda el espacio de esta carpeta en su repositorio privado (--all: todos los espacios)
  augmented-brain backup setup URL   conecta el espacio de esta carpeta a un repositorio git privado
  augmented-brain restore URL  recupera un espacio de su copia, en una máquina nueva
  augmented-brain panel        abre el panel en el navegador: ve y cambia tus tareas, buzón, perfil… (panel remote: desde tus otros dispositivos) (panel stop: lo para)
  augmented-brain remote install    mantiene Claude accesible desde otro ordenador, también tras reiniciar
  augmented-brain remote uninstall  lo para y lo quita
  augmented-brain remote status     dice si funciona y qué falta
  augmented-brain codex install     prepara augmented brain en Codex, para seguir allí una tarea (codex uninstall: lo quita) (codex status: cómo está)
  augmented-brain telegram connect  deja que tu asistente use tu propia cuenta de Telegram (telegram status: cómo está) (telegram disconnect: la cierra) (telegram waits: las respuestas que esperan tus tareas) (telegram check: buscarlas ahora)
  augmented-brain dispatch on       lleva lo que llega por correo y Jira a su tarea, cada pocos minutos (dispatch off: lo apaga) (dispatch status: cómo va) (dispatch now: una pasada ahora)
  augmented-brain session start TAREA  abre una sesión remota propia para una tarea, en su carpeta (--folder DIR) (Linux, Windows)
  augmented-brain session stop TAREA   la cierra (session list: las abiertas)
  augmented-brain session restart SESIÓN  reinicia una sesión de Claude con el programa de ahora (--old: todas las que siguen con uno anterior)
  augmented-brain watch pr N   vigila la pull request N hasta que se mezcla, falla o pasa, y lo dice (--task TAREA: también en la tarea)
  augmented-brain watch question ID  espera a que contestes en el panel la pregunta de un programa en una sesión de tarea, y dice la respuesta (la lanza una sesión)
  augmented-brain config history    las últimas versiones de tu configuración, y qué cambió en una (config history N)
  augmented-brain config restore N  vuelve a la versión N (antes guarda la actual como una versión más)
  augmented-brain clean        quita lo que deja el trabajo con Claude Code: worktrees de sesiones terminadas, carpetas temporales viejas (antes lo enseña; --yes: sin preguntar)
  augmented-brain update       actualiza augmented brain y su plugin de Claude Code
  augmented-brain uninstall    quita el programa y el plugin (tus notas se quedan; --all: empezar de cero)
  augmented-brain mcp          arranca el servidor MCP (lo arranca tu asistente, no tú)
  augmented-brain hook EVENTO  responde a un hook del asistente: session-start, pre-tool-use, user-prompt-submit, stop, post-compact, session-end, pre-mcp-call, elicitation, post-tool-use, post-tool-use-failure, update-check
  augmented-brain version      muestra la versión
  augmented-brain help COMANDO qué hace un comando, sus opciones y un ejemplo (también: COMANDO --help)
`,
	},
	"cmdhelp.syntax": {
		en: "Syntax:",
		es: "Sintaxis:",
	},
	"cmdhelp.options": {
		en: "Options:",
		es: "Opciones:",
	},
	"cmdhelp.example": {
		en: "Example:",
		es: "Ejemplo:",
	},
	"cmdhelp.commands": {
		en: "Its commands (augmented-brain help <command> for each):",
		es: "Sus comandos (augmented-brain help <comando> para cada uno):",
	},
	"cmdhelp.more": {
		en: "More: %s",
		es: "Más: %s",
	},
	"usage.unknown": {
		en: "unknown command %q",
		es: "no conozco el comando %q",
	},
	// augmented-brain hook, which only the plugin runs: the number of parts, the hooks.
	"usage.hook.part": {
		en: "usage: augmented-brain hook session-start [1-%d]",
		es: "uso: augmented-brain hook session-start [1-%d]",
	},
	"usage.hook": {
		en: "usage: augmented-brain hook %s",
		es: "uso: augmented-brain hook %s",
	},
	"usage.hook.unknown": {
		en: "unknown hook %q",
		es: "no conozco el hook %q",
	},
	// What the MCP server answers when it cannot open a space.
	"mcp.init": {
		en: "run `augmented-brain init`",
		es: "lanza `augmented-brain init`",
	},
	"mcp.outside": {
		en: "%s is outside your spaces, and augmented brain keeps to them (reach = \"spaces\" on the panel's Guard page): no memory here. Tell the user; to use it, open the assistant inside a space's work folder (spaces: %s)",
		es: "%s está fuera de tus espacios, y augmented brain se queda en ellos (reach = \"spaces\" en la página Guardia del panel): aquí no hay memoria. Díselo al usuario; para usarla, abre el asistente dentro de la carpeta de trabajo de un espacio (espacios: %s)",
	},
	"mcp.tasks-only.space": {
		en: "this server only works with tasks in the current space",
		es: "este servidor solo trabaja con las tareas del espacio actual",
	},
	"mcp.nospace": {
		en: "%s belongs to no space (spaces: %s); open the assistant inside a space's work folder, or run `augmented-brain space add`",
		es: "%s no es de ningún espacio (espacios: %s); abre el asistente dentro de la carpeta de trabajo de un espacio, o lanza `augmented-brain space add`",
	},
	"usage.backup.setup": {
		en: "usage: augmented-brain backup setup <url of a private git repository>, or augmented-brain backup setup --shared [<url>] (without it, the one on GitHub, found or made)",
		es: "uso: augmented-brain backup setup <url de un repositorio git privado>, o augmented-brain backup setup --shared [<url>] (sin ella, el de GitHub, encontrado o creado)",
	},
	"usage.restore": {
		en: "usage: augmented-brain restore <url of the space's backup> [--memory dir] [--work dir]",
		es: "uso: augmented-brain restore <url de la copia del espacio> [--memory carpeta] [--work carpeta]",
	},
	"usage.panel": {
		en: "usage: augmented-brain panel [--no-browser] | panel remote | panel stop",
		es: "uso: augmented-brain panel [--no-browser] | panel remote | panel stop",
	},
	"space.unknown": {
		en: "there is no space called %q",
		es: "no hay ningún espacio llamado %q",
	},
	"init.language": {
		en: "language %q: use en or es",
		es: "idioma %q: usa en o es",
	},
	"backup.noanswer": {
		en: "stopped after %s without an answer: is the network or the repository down? (%v)",
		es: "parada tras %s sin respuesta: ¿falla la red o el repositorio? (%v)",
	},
	"backup.busy": {
		en: "another backup has been running for over %s and did not finish: try again later",
		es: "otra copia lleva más de %s en marcha y no ha terminado: vuelve a probar más tarde",
	},
	"backup.none": {
		en: "space %s has no backup",
		es: "el espacio %s no tiene copia de seguridad",
	},
	"backup.none.setup": {
		en: "space %s has no backup yet: run `augmented-brain backup setup <url of a private repository>`",
		es: "el espacio %s aún no tiene copia de seguridad: lanza `augmented-brain backup setup <dirección de un repositorio privado>`",
	},
	"backup.warning": {
		en: "these files are bigger than %d MB and were left out of the backup: %s. Move them out of the notes folder (or make them smaller); the rest is backed up",
		es: "estos ficheros pasan de %d MB y se han quedado fuera de la copia: %s. Sácalos de la carpeta de notas (o hazlos más pequeños); el resto está copiado",
	},
}
