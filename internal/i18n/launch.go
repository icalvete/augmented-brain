package i18n

// `augmented-brain session`: a remote session of its own for one task, and what the
// session start tells the assistant in it.
var launchMessages = map[string]msg{
	"usage.session": {
		en: "usage: augmented-brain session start TASK [--folder DIR] [--model MODEL] | stop TASK [--when-idle] [--keep-worktrees] | restart SESSION [--when-idle] | restart --old | list",
		es: "uso: augmented-brain session start TAREA [--folder DIR] [--model MODELO] | stop TAREA [--when-idle] [--keep-worktrees] | restart SESIÓN [--when-idle] | restart --old | list",
	},
	"session.notask": {
		en: "there is no task %q in space %s.",
		es: "no hay ninguna tarea %q en el espacio %s.",
	},
	"session.nofolder": {
		en: "I cannot tell in which folder to open %s: its repositories (%s) are not inside the work folders of space %s. Say it with --folder DIR.",
		es: "no sé en qué carpeta abrir %s: sus repositorios (%s) no están en las carpetas de trabajo del espacio %s. Dímela con --folder DIR.",
	},
	"session.nofolder.none": {
		en: "%s names no repository and its space has no work folder, so I cannot tell in which folder to open it. Say it with --folder DIR.",
		es: "%s no nombra ningún repositorio y su espacio no tiene carpeta de trabajo, así que no sé en qué carpeta abrirla. Dímela con --folder DIR.",
	},
	"session.adopted": {
		en: "The session \"%s\" of %s was already open, in %s, started outside augmented brain: it is now the task's own session, pinned, and no second one was opened.\nTo close it: augmented-brain session stop %s",
		es: "La sesión «%s» de %s ya estaba abierta, en %s, lanzada fuera de augmented brain: ahora es la sesión de la tarea, fijada, y no se ha abierto otra.\nPara cerrarla: augmented-brain session stop %s",
	},
	"session.resumed": {
		en: "%s was parked: it goes back to %s, so that parking it again closes this session.",
		es: "%s estaba aparcada: vuelve a %s, para que aparcarla otra vez cierre esta sesión.",
	},
	"session.closedtask": {
		en: "%s is closed: nothing to open a session for. To work on it again, reopen it first.",
		es: "%s está cerrada: no hay para qué abrirle una sesión. Para volver a trabajarla, reábrela antes.",
	},
	"session.resumedconv": {
		en: "Opened again the session \"%s\" of %s, in %s, with its whole conversation: Claude no longer had it. It shows up in Claude Desktop and claude.ai within a minute, and goes on with its task.\nTo close it: augmented-brain session stop %s",
		es: "Abierta otra vez la sesión «%s» de %s, en %s, con toda su conversación: Claude ya no la tenía. Sale en Claude Desktop y claude.ai en menos de un minuto, y sigue con su tarea.\nPara cerrarla: augmented-brain session stop %s",
	},
	"session.first.resumed": {
		en: "This session of task %[1]s was opened again (`augmented-brain session start`) after Claude lost it: what you did before is above. Read the task again with task_get, since it may have changed, check the real state of what it touches, and tell the user in two or three lines where it stands and what its next step is. Then get on with that step, within the phase the task is in, unless it waits on the user. To wait for a pull request's CI, run `augmented-brain watch pr N --task %[1]s` in the background, not a loop of your own. This session runs in the background: when something you watched ends, or you stop, also tell the user in one line with PushNotification.",
		es: "Esta sesión de la tarea %[1]s se ha vuelto a abrir (`augmented-brain session start`) después de que Claude la perdiera: lo que hiciste antes está arriba. Vuelve a leer la tarea con task_get, porque puede haber cambiado, comprueba el estado real de lo que toca y dile al usuario en dos o tres líneas cómo está y cuál es su siguiente paso. Después ponte con ese paso, dentro de la fase en la que está la tarea, salvo que espere al usuario. Para esperar la CI de una pull request, lanza en segundo plano `augmented-brain watch pr N --task %[1]s`, no un bucle propio. Esta sesión corre en segundo plano: cuando termine algo que vigilabas, o cuando pares, díselo también al usuario en una línea con PushNotification.",
	},
	"session.woken": {
		en: "Brought back the session \"%s\" of %s, in %s, with its whole conversation: Claude had stopped it. It is connected again in Claude Desktop and claude.ai.\nTo close it: augmented-brain session stop %s",
		es: "Recuperada la sesión «%s» de %s, en %s, con toda su conversación: Claude la había parado. Vuelve a estar conectada en Claude Desktop y claude.ai.\nPara cerrarla: augmented-brain session stop %s",
	},
	"session.started": {
		en: "Opened the session \"%s\" for %s, in %s. It shows up in Claude Desktop and claude.ai within a minute, and it starts on its own: it reads its task and gets going.\nTo close it: augmented-brain session stop %s",
		es: "Abierta la sesión «%s» para %s, en %s. Sale en Claude Desktop y claude.ai en menos de un minuto, y empieza sola: lee su tarea y se pone a ello.\nPara cerrarla: augmented-brain session stop %s",
	},
	// The first message of a launched session: what has it start on its own.
	"session.first": {
		en: "This session was opened for task %[1]s (`augmented-brain session start`). Before anything else, read it with task_get, check the real state of what it touches, and tell the user in two or three lines where it stands and what its next step is. Then get on with that step, within the phase the task is in, unless it waits on the user. To wait for a pull request's CI, run `augmented-brain watch pr N --task %[1]s` in the background, not a loop of your own. This session runs in the background: the user sees what you write only if they open it, so when something you watched ends, or you stop (the task closed or parked, or waiting on the user), also tell them in one line with PushNotification.",
		es: "Esta sesión se abrió para la tarea %[1]s (`augmented-brain session start`). Antes de nada, léela con task_get, comprueba el estado real de lo que toca y dile al usuario en dos o tres líneas cómo está y cuál es su siguiente paso. Después ponte con ese paso, dentro de la fase en la que está la tarea, salvo que espere al usuario. Para esperar la CI de una pull request, lanza en segundo plano `augmented-brain watch pr N --task %[1]s`, no un bucle propio. Esta sesión corre en segundo plano: el usuario solo ve lo que escribes si la abre, así que cuando termine algo que vigilabas, o cuando pares (la tarea cerrada o aparcada, o esperando al usuario), díselo también en una línea con PushNotification.",
	},
	"session.worktree.made": {
		en: "New worktree %s for the task, on branch %s, from %s.",
		es: "Nuevo worktree %s para la tarea, en la rama %s, desde %s.",
	},
	"session.worktree.offline": {
		en: "Could not reach origin: the worktree starts from %s as this computer last saw it.",
		es: "No he podido llegar a origin: el worktree sale de %s tal como lo vio este ordenador la última vez.",
	},
	"session.worktree.taken": {
		en: "%s is there and is not a worktree of %s. Move it, or give a folder with --folder DIR.",
		es: "%s ya existe y no es un worktree de %s. Muévelo, o dame una carpeta con --folder DIR.",
	},
	"session.worktree.removed": {
		en: "Removed its worktree %s and its branch: it held nothing that was not on the remote.",
		es: "Quitado su worktree %s y su rama: no tenía nada que no estuviera en el remoto.",
	},
	"session.worktree.kept.changes": {
		en: "Kept its worktree %s: it has changes not committed.",
		es: "Dejo su worktree %s: tiene cambios sin commitear.",
	},
	"session.worktree.kept.commits": {
		en: "Kept its worktree %s: it has commits not pushed.",
		es: "Dejo su worktree %s: tiene commits sin subir.",
	},
	"session.worktree.kept.ignored": {
		en: "Kept its worktree %s: it has files git ignores that may exist nowhere else: %s.",
		es: "Dejo su worktree %s: tiene ficheros que git ignora que quizá no estén en otro sitio: %s.",
	},
	"session.worktree.why.ignored": {
		en: "files git ignores that may exist nowhere else (%s)",
		es: "ficheros que git ignora que quizá no estén en otro sitio (%s)",
	},
	"session.worktree.ignored.more": {
		en: "%s and %d more",
		es: "%s y %d más",
	},
	"session.folder.otherspace": {
		en: "%s is not inside the work folders of space %s, where %s lives: a session there would not find its task. Give a folder inside them.",
		es: "%s no está en las carpetas de trabajo del espacio %s, donde vive %s: una sesión ahí no encontraría su tarea. Dame una carpeta dentro de ellas.",
	},
	"session.cannottell": {
		en: "Claude could not tell whether the session of %s still runs, so it stays on record and its worktree stays too. Try again in a minute; `claude agents` shows what Claude has.",
		es: "Claude no ha sabido decir si la sesión de %s sigue en marcha, así que sigue apuntada y su worktree se queda. Prueba otra vez dentro de un minuto; `claude agents` enseña lo que tiene Claude.",
	},
	"session.worktree.swept": {
		en: "Removed %s: the worktree of a session that has ended, with nothing that was not on the remote.",
		es: "Quitado %s: el worktree de una sesión que ya terminó, sin nada que no estuviera en el remoto.",
	},
	"session.worktree.closed": {
		en: "Removed the task's worktree %s and its branch: it held nothing that was not on the remote.",
		es: "Quitado el worktree de la tarea %s y su rama: no tenía nada que no estuviera en el remoto.",
	},
	"session.stop.waiting": {
		en: "The session of %s will close once it finishes its answer (it waits at most %d minutes). How it went: %s",
		es: "La sesión de %s se cerrará cuando acabe su respuesta (espera como mucho %d minutos). Cómo fue: %s",
	},
	"session.closing": {
		en: "The task's own session closes when it finishes this answer, and leaves the lists of Claude Desktop and claude.ai (the Claude app on a phone may keep showing it, offline, until you archive it there); its worktree goes with it when nothing would be lost.",
		es: "La sesión propia de la tarea se cierra cuando termine esta respuesta, y sale de las listas de Claude Desktop y claude.ai (la app de Claude del móvil puede seguir enseñándola, desconectada, hasta que la archives allí); su worktree se va con ella si no se pierde nada.",
	},
	"session.parking": {
		en: "The task's own session closes when it finishes this answer, and leaves the lists of Claude Desktop and claude.ai, so it does not come back by itself; its worktrees stay. To take the task up again in a session of its own: augmented-brain session start <task>.",
		es: "La sesión propia de la tarea se cierra cuando termine esta respuesta, y sale de las listas de Claude Desktop y claude.ai, así que no vuelve sola; sus worktrees se quedan. Para retomar la tarea en una sesión propia: augmented-brain session start <tarea>.",
	},
	"session.parked.retired": {
		en: "Closed the task's own session, which Claude had stopped: it leaves the lists of Claude Desktop and claude.ai, so it does not come back by itself; its worktrees stay.",
		es: "Cerrada la sesión propia de la tarea, que Claude había parado: sale de las listas de Claude Desktop y claude.ai, así que no vuelve sola; sus worktrees se quedan.",
	},
	"session.closed.retired": {
		en: "Closed the task's own session, which Claude had stopped: it leaves the lists of Claude Desktop and claude.ai (the Claude app on a phone may keep showing it, offline, until you archive it there).",
		es: "Cerrada la sesión propia de la tarea, que Claude había parado: sale de las listas de Claude Desktop y claude.ai (la app de Claude del móvil puede seguir enseñándola, desconectada, hasta que la archives allí).",
	},
	"session.worktree.closed.kept": {
		en: "The task's worktree %s stays: it has %s. Push or drop that work, then remove it.",
		es: "El worktree de la tarea %s se queda: tiene %s. Sube o descarta ese trabajo, y después quítalo.",
	},
	"session.worktree.why.changes": {
		en: "changes not committed",
		es: "cambios sin commitear",
	},
	"session.worktree.why.in-use": {
		en: "this session works in it; once you leave it, git worktree remove takes it",
		es: "esta sesión trabaja en él; cuando salgas de él, lo quita git worktree remove",
	},
	"task.worktree.made": {
		en: "Made the task's worktree %s, on branch %s from %s. Work there; closing the task removes it when it holds nothing not committed or not pushed.",
		es: "Creado el worktree de la tarea %s, en la rama %s desde %s. Trabaja ahí; cerrar la tarea lo quita si no tiene nada sin commitear ni sin subir.",
	},
	"task.worktree.again": {
		en: "The task's worktree %s is there already, on branch %s.",
		es: "El worktree de la tarea %s ya existe, en la rama %s.",
	},
	"task.worktree.noted": {
		en: "Noted %s for %s: closing the task removes it when it holds nothing not committed or not pushed (its branch stays).",
		es: "Apuntado %s para %s: cerrar la tarea lo quita si no tiene nada sin commitear ni sin subir (su rama se queda).",
	},
	"session.worktree.why.commits": {
		en: "commits not pushed",
		es: "commits sin subir",
	},
	"doctor.worktree.kept": {
		en: "The worktree %s of task %s has %s, and its session has ended.",
		es: "El worktree %s de la tarea %s tiene %s, y su sesión ya terminó.",
	},
	"doctor.worktree.kept.fix": {
		en: "Push or drop that work (or move those files somewhere else); the next session start removes it then. Or ask for the task's session again: it uses it.",
		es: "Sube o descarta ese trabajo (o lleva esos ficheros a otro sitio); después lo quita el próximo session start. O pide otra vez la sesión de la tarea: lo usa.",
	},
	"doctor.worktree.swept": {
		en: "%d worktree(s) of sessions that have ended hold nothing that is not on the remote: the next session start removes them.",
		es: "%d worktree(s) de sesiones que ya terminaron no tienen nada que no esté en el remoto: los quita el próximo session start.",
	},
	"session.model.bad": {
		en: "%q is not a model's name: give an alias such as opus or sonnet, or a model's full name.",
		es: "%q no es el nombre de un modelo: da un alias como opus o sonnet, o el nombre completo de un modelo.",
	},
	"session.woken.model": {
		en: "It keeps the model it had: --model %s counts only for a new session. To start it anew with that model: augmented-brain session stop %s, then this command again.",
		es: "Sigue con el modelo que tenía: --model %s solo cuenta para una sesión nueva. Para empezarla de nuevo con ese modelo: augmented-brain session stop %s y después este mismo comando.",
	},
	"session.untrusted": {
		en: "Claude does not trust %s yet. A task's session opens only in a folder Claude trusts, and a repository must accept Claude's question itself (trusting a folder above it is not enough), so its own settings and hooks never run unasked. Once, in a terminal on %s (from another computer: ssh %s):",
		es: "Claude aún no confía en %s. La sesión de una tarea solo se abre en una carpeta en la que Claude confía, y un repositorio tiene que aceptar él mismo la pregunta de Claude (que confíe en una carpeta de arriba no basta), para que sus ajustes y hooks nunca corran sin preguntar. Una vez, en un terminal de %s (desde otro ordenador: ssh %s):",
	},
	"session.untrusted.cmd": {
		en: "  cd %s && claude",
		es: "  cd %s && claude",
	},
	"session.untrusted.after": {
		en: "accept the question, close that Claude with /exit, and ask for the session again.",
		es: "acepta la pregunta, cierra ese Claude con /exit y vuelve a pedir la sesión.",
	},
	"session.untrusted.main": {
		en: "%s is the repository this folder belongs to: Claude keeps the answer there, so saying yes once covers every worktree of it, this one and the ones to come.",
		es: "%s es el repositorio al que pertenece esta carpeta: Claude guarda allí la respuesta, así que decir que sí una vez vale para todos sus worktrees, este y los que vengan.",
	},
	"session.first.report": {
		en: "Another Claude session asked for you. When you stop (the task closed or parked, or waiting on the user), tell it in one line where the task stands, with SendMessage to %s. If it no longer answers, carry on.",
		es: "Te ha pedido otra sesión de Claude. Cuando pares (la tarea cerrada o aparcada, o esperando al usuario), dile en una línea cómo queda la tarea, con SendMessage a %s. Si ya no contesta, sigue.",
	},
	"session.served": {
		en: "Another task's session already works in %s. Two tasks in one folder would step on each other's changes: give this one another folder with --folder DIR, for example a git worktree of the repository.",
		es: "En %s ya trabaja la sesión de otra tarea. Dos tareas en una carpeta se pisarían los cambios: dale a esta otra carpeta con --folder DIR, por ejemplo un worktree de git del repositorio.",
	},
	"session.running": {
		en: "%s already has its session open. To open it again: augmented-brain session stop %s",
		es: "%s ya tiene su sesión abierta. Para abrirla de nuevo: augmented-brain session stop %s",
	},
	"session.stopped": {
		en: "Closed the session of %s. It leaves the lists of Claude Desktop and claude.ai; the Claude app on a phone may keep showing it, offline, until you archive it there.",
		es: "Cerrada la sesión de %s. Sale de las listas de Claude Desktop y claude.ai; la app de Claude del móvil puede seguir enseñándola, desconectada, hasta que la archives allí.",
	},
	"session.left.why": {
		en: "What Claude said: %s",
		es: "Lo que dijo Claude: %s",
	},
	"session.left": {
		en: "Claude could not take the session of %s out of Claude Desktop and claude.ai: it no longer runs and is no longer the task's. To take it out later: claude rm %s",
		es: "Claude no pudo quitar la sesión de %s de Claude Desktop y claude.ai: ya no corre y ya no es de la tarea. Para quitarla más tarde: claude rm %s",
	},
	"session.none": {
		en: "%s has no session open: nothing to close.",
		es: "%s no tiene ninguna sesión abierta: no hay nada que cerrar.",
	},
	"session.busy": {
		en: "The session of %s kept answering, or waiting for a permission, for 30 minutes: it stays open for now, and closes once it ends an answer. To close it at once: augmented-brain session stop.",
		es: "La sesión de %s siguió respondiendo, o esperando un permiso, durante 30 minutos: de momento se queda abierta, y se cierra cuando acabe una respuesta. Para cerrarla ya: augmented-brain session stop.",
	},
	"session.list.leftover": {
		en: "no longer runs, and its task is %s: its stop did not finish. To finish it: augmented-brain session stop %s",
		es: "ya no corre y su tarea está %s: su cierre no terminó. Para terminarlo: augmented-brain session stop %s",
	},
	"session.list.retired": {
		en: "retired (Claude stopped it, after hours unused or with its background service; claude.ai shows it disconnected). To bring it back with its conversation: augmented-brain session start %s",
		es: "retirada (Claude la paró, tras horas sin uso o con su servicio de fondo; claude.ai la enseña desconectada). Para traerla de vuelta con su conversación: augmented-brain session start %s",
	},
	"session.list.failed": {
		en: "failed: its last answer was an error (%s). Write to it in Claude Desktop or claude.ai to try again, or open it again: augmented-brain session start %s",
		es: "fallida: su última respuesta fue un error (%s). Escríbele en Claude Desktop o claude.ai para que lo intente otra vez, o ábrela de nuevo: augmented-brain session start %s",
	},
	"session.list.quota": {
		en: "waiting: Claude's usage limit stopped it, and the limit resets at %s. With remote access installed (augmented-brain remote install) it is woken then; otherwise write to it in Claude Desktop or claude.ai",
		es: "en espera: la paró el límite de uso de Claude, que vuelve a las %s. Con el acceso remoto instalado (augmented-brain remote install) se despierta entonces; si no, escríbele en Claude Desktop o claude.ai",
	},
	"session.list.asking": {
		en: "stopped, waiting for an answer that only its terminal shows (%[1]s); Claude Desktop and claude.ai only say it waits for you on your computer. Open it there to answer: claude attach %[2]s",
		es: "parada, esperando una respuesta que solo enseña su terminal (%[1]s); Claude Desktop y claude.ai solo dicen que te espera en tu ordenador. Ábrela allí para contestar: claude attach %[2]s",
	},
	"session.list.failed.login": {
		en: "failed: Claude Code's login expired (%s). Log in again with claude auth login, then open it again: augmented-brain session start %s",
		es: "fallida: caducó el login de Claude Code (%s). Vuelve a entrar con claude auth login y ábrela de nuevo: augmented-brain session start %s",
	},
	"session.loggedout": {
		en: "Claude Code is not logged in, or its login has expired: the session could not work, so I did not open it. Log in again with:\n  claude auth login\nThen open it again:\n  augmented-brain session start %s",
		es: "Claude Code no tiene la sesión iniciada, o le ha caducado: la sesión no podría trabajar, así que no la abro. Vuelve a entrar con:\n  claude auth login\nY ábrela de nuevo:\n  augmented-brain session start %s",
	},
	"session.firstturn.login": {
		en: "The session for %s started, but its first answer was an error: %s\nClaude Code's login has expired. I closed the session. Log in again with:\n  claude auth login\nThen open it again:\n  augmented-brain session start %s",
		es: "La sesión de %s arrancó, pero su primera respuesta fue un error: %s\nEl login de Claude Code ha caducado. He cerrado la sesión. Vuelve a entrar con:\n  claude auth login\nY ábrela de nuevo:\n  augmented-brain session start %s",
	},
	"session.firstturn": {
		en: "The session for %s started, but its first answer was an error: %s\nI closed it. Try again in a while:\n  augmented-brain session start %s",
		es: "La sesión de %s arrancó, pero su primera respuesta fue un error: %s\nLa he cerrado. Prueba otra vez dentro de un rato:\n  augmented-brain session start %s",
	},
	"session.list.none": {
		en: "No task sessions open.",
		es: "No hay sesiones de tareas abiertas.",
	},
	"session.list.line": {
		en: "  %s · %s · %s",
		es: "  %s · %s · %s",
	},
	// SessionStart, in every session on Linux and Windows: the launcher exists and how to use it.
	"hook.launcher": {
		en: "To give a task a session of its own (also from a remote session), run `augmented-brain session start <task>` (Bash; `--folder <dir>` when the task names no folder), not Claude Desktop's start_session; `session list` and `session stop <task>` too, and task_close closes its session.",
		es: "Para dar a una tarea una sesión propia (también desde una sesión remota), lanza `augmented-brain session start <tarea>` (Bash; `--folder <dir>` si la tarea no nombra carpeta), no start_session de Claude Desktop; también `session list` y `session stop <tarea>`, y task_close cierra su sesión.",
	},
	// session restart: a session goes on with the same conversation and the program of
	// now (internal/remote/restart.go).
	"restart.done": {
		en: "✓ Restarted \"%s\": it goes on with the same conversation and the program of now.",
		es: "✓ Reiniciada «%s»: sigue con la misma conversación y el programa de ahora.",
	},
	"restart.busy": {
		en: "\"%s\" is answering (or waiting for a permission): left as it is. To restart it once it finishes: augmented-brain session restart %s --when-idle",
		es: "«%s» está respondiendo (o esperando un permiso): se queda como está. Para reiniciarla cuando acabe: augmented-brain session restart %s --when-idle",
	},
	"restart.self": {
		en: "\"%s\" is the session this command runs in: it cannot restart in the middle of its own answer. To restart it once the answer ends: augmented-brain session restart %s --when-idle",
		es: "«%s» es la sesión desde la que se lanza esta orden: no puede reiniciarse a mitad de su propia respuesta. Para reiniciarla cuando acabe la respuesta: augmented-brain session restart %s --when-idle",
	},
	"restart.selfunknown": {
		en: "\"%s\" left as it is: this system does not say which session this command runs in, and it might be this one, in the middle of its answer. To restart it once its answer ends: augmented-brain session restart %s --when-idle",
		es: "«%s» se queda como está: este sistema no dice desde qué sesión se lanza esta orden, y podría ser esta, a mitad de su respuesta. Para reiniciarla cuando acabe su respuesta: augmented-brain session restart %s --when-idle",
	},
	"restart.shared": {
		en: "\"%s\" shares its remote service (%s) with a session that is answering: left as it is. Try again when it finishes.",
		es: "«%s» comparte su servicio remoto (%s) con una sesión que está respondiendo: se queda como está. Prueba otra vez cuando acabe.",
	},
	"restart.background": {
		en: "\"%s\" is a background session: it keeps its earlier augmented brain, which still works. Stopping it would leave the session without one, because Claude does not start it again in the background. To move it to the program of now, with the same conversation: augmented-brain session restart %s --when-idle",
		es: "«%s» es una sesión de fondo: sigue con su augmented brain anterior, que funciona. Pararlo la dejaría sin él, porque Claude no lo vuelve a arrancar en segundo plano. Para pasarla al programa de ahora, con la misma conversación: augmented-brain session restart %s --when-idle",
	},
	"restart.remote": {
		en: "\"%s\" is a session of a remote service: it keeps its earlier augmented brain, which still works. Stopping it would leave the session without one, because Claude does not start it again there. To move it to the program of now, with the same conversation: augmented-brain session restart %s --when-idle",
		es: "«%s» es una sesión de un servicio remoto: sigue con su augmented brain anterior, que funciona. Pararlo la dejaría sin él, porque Claude no lo vuelve a arrancar ahí. Para pasarla al programa de ahora, con la misma conversación: augmented-brain session restart %s --when-idle",
	},
	"restart.server": {
		en: "✓ Updated \"%s\" without closing or restarting it: its augmented brain starts again, with the program of now, the next time it uses it.",
		es: "✓ Puesta al día «%s» sin cerrarla ni reiniciarla: su augmented brain arranca otra vez, con el programa de ahora, la próxima vez que lo use.",
	},
	"restart.unsupported": {
		en: "\"%s\" is a session of Claude Desktop or a terminal, and on this system augmented brain cannot tell which of its servers is that session's. Close it and open it again when it suits you.",
		es: "«%s» es una sesión de Claude Desktop o de un terminal, y en este sistema augmented brain no sabe cuál de sus servidores es el de esa sesión. Ciérrala y ábrela otra vez cuando te venga bien.",
	},
	"restart.gone": {
		en: "\"%s\" no longer runs: when it is opened again, it starts with the program of now.",
		es: "«%s» ya no está en marcha: cuando se vuelva a abrir, arranca con el programa de ahora.",
	},
	"restart.failed": {
		en: "Could not restart \"%s\": %v",
		es: "No he podido reiniciar «%s»: %v",
	},
	"wait.already": {
		en: "Another process is already waiting to close the session of \"%s\": it is left to that one.",
		es: "Ya hay otro proceso esperando para cerrar la sesión de «%s»: se le deja a él.",
	},
	"wait.start": {
		en: "Waiting for \"%s\" to end its answer, %d minutes at most.",
		es: "Espero a que «%s» termine su respuesta, %d minutos como mucho.",
	},
	"wait.still": {
		en: "Still waiting for \"%s\" to end its answer (%d minutes so far).",
		es: "Sigo esperando a que «%s» termine su respuesta (%d minutos de momento).",
	},
	"restart.stillbusy": {
		en: "\"%s\" was still answering after %d minutes: left as it is.",
		es: "«%s» seguía respondiendo al cabo de %d minutos: se queda como está.",
	},
	"restart.none": {
		en: "✓ No Claude session is still running an earlier augmented brain.",
		es: "✓ Ninguna sesión de Claude sigue con un augmented brain anterior.",
	},
	"restart.old": {
		en: "%d Claude sessions still run an earlier augmented brain. Updating the idle ones, one at a time, without restarting them:",
		es: "%d sesiones de Claude siguen con un augmented brain anterior. Pongo al día las que están quietas, una a una, sin reiniciarlas:",
	},
	"restart.unknown": {
		en: "%d more servers of an earlier augmented brain are running, and I cannot tell which session they belong to: close and open your Claude sessions when it suits you.",
		es: "Hay %d servidores más de un augmented brain anterior y no sé de qué sesión son: cierra y abre tus sesiones de Claude cuando te venga bien.",
	},
	"restart.notfound": {
		en: "no running Claude session answers to %q: give a task with a session, a session's id or its name (`claude agents` lists them).",
		es: "ninguna sesión de Claude en marcha responde a %q: da una tarea con sesión, el id de una sesión o su nombre (`claude agents` las lista).",
	},
	"restart.ambiguous": {
		en: "more than one session answers to %q: give its id (`claude agents` lists them).",
		es: "más de una sesión responde a %q: da su id (`claude agents` las lista).",
	},
	"restart.waiting": {
		en: "\"%s\" will restart once it finishes its answer (it waits at most %d minutes). How it went: %s",
		es: "«%s» se reiniciará cuando acabe su respuesta (espera como mucho %d minutos). Cómo fue: %s",
	},
}
