package i18n

// augmented-brain watch: following a pull request until it has something to tell, and
// what it writes in the task and tells the assistant when it ends.
var watchMessages = map[string]msg{
	"usage.watch": {
		en: "usage: augmented-brain watch pr NUMBER [--task TASK] [--repo OWNER/NAME] [--max 3h] [--every 30s]",
		es: "uso: augmented-brain watch pr NÚMERO [--task TAREA] [--repo DUEÑO/NOMBRE] [--max 3h] [--every 30s]",
	},
	"usage.watch.question": {
		en: "usage: augmented-brain watch question ID [--max 12h] [--every 5s]",
		es: "uso: augmented-brain watch question ID [--max 12h] [--every 5s]",
	},
	"watch.question.yes": {
		en: "Question %[1]s of %[2]s: the user accepted it in the panel. Call the same tool again with exactly the same arguments: augmented brain answers the server yes, once. Tell the user what came of it.",
		es: "Pregunta %[1]s de %[2]s: el usuario la ha aceptado en el panel. Vuelve a llamar a la misma herramienta con exactamente los mismos argumentos: augmented brain le contestará que sí al servidor, una vez. Cuéntale al usuario cómo ha ido.",
	},
	"watch.question.no": {
		en: "Question %[1]s of %[2]s: the user declined it in the panel. Do not call that tool again for it; tell the user and go on without it.",
		es: "Pregunta %[1]s de %[2]s: el usuario la ha rechazado en el panel. No vuelvas a llamar a esa herramienta para eso; díselo al usuario y sigue sin ello.",
	},
	"watch.question.gone": {
		en: "Question %s is not on record: it never was, or it is over a day old. Nothing was answered.",
		es: "La pregunta %s no consta: no existe o tiene más de un día. No se ha contestado nada.",
	},
	"watch.question.max": {
		en: "Question %s: nobody answered it in %s. It is still on the panel's Today page; run the watch again to keep waiting.",
		es: "Pregunta %s: nadie la ha contestado en %s. Sigue en la página Hoy del panel; vuelve a lanzar la vigilancia para seguir esperando.",
	},
	"watch.nogh": {
		en: "watch needs gh, GitHub's command, and it is not installed: https://cli.github.com",
		es: "watch necesita gh, el programa de GitHub, y no está instalado: https://cli.github.com",
	},
	"watch.start": {
		en: "Watching pull request #%d, for %s at most. It ends on its own and says how it went.",
		es: "Vigilo la pull request #%d, como mucho %s. Termina sola y dice cómo ha ido.",
	},
	"watch.green": {
		en: "PR #%d: every required check passed (%s). It is still open: it waits to be merged.",
		es: "PR #%d: todos los checks obligatorios en verde (%s). Sigue abierta: falta mezclarla.",
	},
	"watch.failed": {
		en: "PR #%d: a required check failed: %s (%s).",
		es: "PR #%d: ha fallado un check obligatorio: %s (%s).",
	},
	"watch.failed.next": {
		en: "PR #%d: a required check failed (%s); which one, and the rest, is in the journal.",
		es: "PR #%d: ha fallado un check obligatorio (%s); cuál, y lo demás, está en el diario.",
	},
	"watch.stillblocked": {
		en: " But GitHub still blocks it: a required check this PR does not start (a workflow filtered by paths), or a review.",
		es: " Pero GitHub aún la bloquea: falta un check obligatorio que esta PR no lanza (un workflow filtrado por rutas) o una revisión.",
	},
	"watch.norequired": {
		en: "PR #%d starts no required check (its changes are outside the paths of the required workflows), and GitHub lets it merge (%s).",
		es: "La PR #%d no lanza ningún check obligatorio (sus cambios quedan fuera de las rutas de los workflows obligatorios) y GitHub deja mezclarla (%s).",
	},
	"watch.blocked": {
		en: "PR #%d: no required check ran, and GitHub keeps it blocked: it waits for a check this PR does not start (a workflow filtered by paths), a review or an update of the branch. Waiting longer changes nothing (%s).",
		es: "PR #%d: no ha corrido ningún check obligatorio y GitHub la mantiene bloqueada: espera un check que esta PR no lanza (un workflow filtrado por rutas), una revisión o poner la rama al día. Esperar más no cambia nada (%s).",
	},
	"watch.norepo": {
		en: "PR #%d: this folder is not a git repository and I cannot tell the PR's repository from the task's folders. Say it with --repo OWNER/NAME.",
		es: "PR #%d: esta carpeta no es un repositorio git y no sé de qué repositorio es la PR por las carpetas de la tarea. Dilo con --repo DUEÑO/NOMBRE.",
	},
	"watch.repo": {
		en: "Repository: %s.",
		es: "Repositorio: %s.",
	},
	"watch.timeout.next": {
		en: "PR #%d: after %s, checks still pending; which ones is in the journal. I stopped watching it.",
		es: "PR #%d: tras %s, siguen checks pendientes; cuáles, está en el diario. He dejado de vigilarla.",
	},
	"watch.broken.next": {
		en: "PR #%d: I could not follow it; what gh says is in the journal. I stopped watching it (%s).",
		es: "PR #%d: no he podido seguirla; lo que dice gh está en el diario. He dejado de vigilarla (%s).",
	},
	"watch.andmore": {
		en: "and %d more",
		es: "y %d más",
	},
	"watch.merged": {
		en: "PR #%d was merged (%s).",
		es: "La PR #%d se ha mezclado (%s).",
	},
	"watch.closed": {
		en: "PR #%d was closed without being merged (%s).",
		es: "La PR #%d se ha cerrado sin mezclarse (%s).",
	},
	"watch.conflict": {
		en: "PR #%d conflicts with its base branch, so no CI runs: rebase it and watch it again (%s).",
		es: "La PR #%d tiene conflictos con su rama base y así no corre ninguna CI: rebásala y vuelve a vigilarla (%s).",
	},
	"watch.timeout": {
		en: "PR #%d: after %s, still pending: %s. I stopped watching it.",
		es: "PR #%d: tras %s, siguen pendientes: %s. He dejado de vigilarla.",
	},
	"watch.broken": {
		en: "PR #%d: I could not follow it, gh says: %s. I stopped watching it (%s).",
		es: "PR #%d: no he podido seguirla, gh dice: %s. He dejado de vigilarla (%s).",
	},
	"watch.others": {
		en: " Not required, still running or failed: %s.",
		es: " No obligatorios, aún en marcha o fallidos: %s.",
	},
	"watch.minutes": {
		en: "%d min",
		es: "%d min",
	},
	"watch.journal": {
		en: "Watch of PR #%d: %s The next step before it was: %s",
		es: "Vigilancia de la PR #%d: %s El siguiente paso de antes era: %s",
	},
	"watch.saved": {
		en: "Written in task %s: in its journal and as its next step.",
		es: "Apuntado en la tarea %s: en su diario y como su siguiente paso.",
	},
	"watch.unsaved": {
		en: "Could not write it in task %s: %s",
		es: "No he podido apuntarlo en la tarea %s: %s",
	},
	"watch.joined": {
		en: "Another watch (process %d) already follows it for this task: I wait for its result.",
		es: "Ya la sigue otra vigilancia (proceso %d) para esta tarea: espero a su resultado.",
	},
	"watch.lost": {
		en: "The watch ended without a result. What it wrote is in %s",
		es: "La vigilancia terminó sin resultado. Lo que escribió está en %s",
	},
	"watch.tell": {
		en: "For the assistant: tell the user this now, in their language, even if they are not looking at this session. If another Claude session asked for this task, send it the same line with SendMessage.",
		es: "Para el asistente: díselo ahora al usuario, en su idioma, aunque no esté mirando esta sesión. Si otra sesión de Claude pidió esta tarea, mándale la misma línea con SendMessage.",
	},
}
