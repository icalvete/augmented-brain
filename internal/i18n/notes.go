package i18n

// What the program writes into the notes themselves: journal lines, the profile's
// headings, the index MEMORY.md. They follow the user's language when written.
var noteMessages = map[string]msg{
	"note.journal.archived": {
		en: "%d older journal entries, from %s to %s, moved on %s to %s.",
		es: "%d entradas antiguas del diario, del %s al %s, movidas el %s a %s.",
	},
	"note.journal.archive.title": {
		en: "journal from %s to %s",
		es: "diario del %s al %s",
	},
	"note.journal.archive.from": {
		en: "Moved here from %s on %s, when the task passed %d KB. The entries are as they were written; nothing was left out.",
		es: "Movido aquí desde %s el %s, cuando la tarea pasó de %d KB. Las entradas están tal como se escribieron; no falta ninguna.",
	},
	"note.journal": {
		en: "Journal",
		es: "Diario",
	},
	"note.next": {
		en: "Agree on the definition",
		es: "Acordar la definición",
	},
	"note.status": {
		en: "Status: %s → %s.",
		es: "Estado: %s → %s.",
	},
	"note.status.skipped": {
		en: "Status: %s → %s, skipping %s.",
		es: "Estado: %s → %s, saltándose %s.",
	},
	"note.status.reopened": {
		en: "Reopened (now %s): %s",
		es: "Reabierta (ahora %s): %s",
	},
	"note.closed": {
		en: "Closed: %s",
		es: "Cerrada: %s",
	},
	"note.parked": {
		en: "Parked. Next: %s",
		es: "Aparcada. Siguiente: %s",
	},
	"note.label.where": {
		en: "Where it is",
		es: "Dónde está",
	},
	"note.label.next": {
		en: "Next",
		es: "Siguiente",
	},
	"note.label.goal": {
		en: "Goal",
		es: "Objetivo",
	},
	"note.label.done": {
		en: "Done when",
		es: "Hecho cuando",
	},
	"note.where.status": {
		en: "in %s since %s.",
		es: "en %s desde el %s.",
	},
	"note.where.parked": {
		en: "parked on %s.",
		es: "aparcada el %s.",
	},
	"note.closed.noresult": {
		en: "no result given (closed by changing its status)",
		es: "sin resultado (cerrada al cambiar su estado)",
	},
	"note.where.closed": {
		en: "closed on %s: %s",
		es: "cerrada el %s: %s",
	},
	"note.next.closed": {
		en: "nothing: it is closed.",
		es: "nada: está cerrada.",
	},
	"note.resumed": {
		en: "Resumed.",
		es: "Retomada.",
	},
	"note.compacted": {
		en: "The conversation was compacted; Claude Code's summary is in %s.",
		es: "Se compactó la conversación; el resumen de Claude Code está en %s.",
	},
	"note.recovered": {
		en: "Recovered from the panel what was said in a session that did not end (started %s); it is in %s.",
		es: "Recuperado desde el panel lo dicho en una sesión que no terminó (empezó %s); está en %s.",
	},
	"note.imported.next": {
		en: "Review this imported task and set its next step",
		es: "Revisar esta tarea importada y poner su siguiente paso",
	},
	"step.done": {
		en: "Step %d done: %s",
		es: "Paso %d hecho: %s",
	},
	"step.undone": {
		en: "Step %d not done after all: %s",
		es: "Paso %d sin hacer, al final: %s",
	},
	"step.added": {
		en: "Step added to the plan: %s",
		es: "Paso añadido al plan: %s",
	},
	"step.edited": {
		en: "Step %d corrected: %s → %s",
		es: "Paso %d corregido: %s → %s",
	},
	"step.removed": {
		en: "Step %d taken out of the plan: %s",
		es: "Paso %d quitado del plan: %s",
	},
	"step.reordered": {
		en: "Step moved in the plan: %s (from %d to %d)",
		es: "Paso movido en el plan: %s (del %d al %d)",
	},
	"note.title": {
		en: "Title changed: %s → %s",
		es: "Título cambiado: %s → %s",
	},
	"note.parent.set": {
		en: "Now a subtask of %s",
		es: "Ahora es subtarea de %s",
	},
	"note.parent.moved": {
		en: "Parent changed: %s → %s",
		es: "Madre cambiada: %s → %s",
	},
	"note.parent.removed": {
		en: "No longer a subtask of %s: now a task of its own",
		es: "Ya no es subtarea de %s: ahora es una tarea propia",
	},
	"note.parent.area": {
		en: "Area changed to its parent's: %s → %s",
		es: "Área cambiada a la de su madre: %s → %s",
	},
	"note.importance.high": {
		en: "Marked as important",
		es: "Marcada como importante",
	},
	"note.importance.normal": {
		en: "No longer marked as important",
		es: "Ya no está marcada como importante",
	},
	"note.due.set": {
		en: "Deadline: %s",
		es: "Plazo: %s",
	},
	"note.due.moved": {
		en: "Deadline moved: %s → %s",
		es: "Plazo movido: %s → %s",
	},
	"note.due.removed": {
		en: "Deadline taken out: %s",
		es: "Plazo quitado: %s",
	},
	"note.watch.dropped": {
		en: "Watch date taken out: %s · %s",
		es: "Fecha para revisar quitada: %s · %s",
	},
	"note.watch.moved": {
		en: "Watch date moved from %s to %s: %s",
		es: "Fecha para revisar movida del %s al %s: %s",
	},
	"note.section.definition": {
		en: "Definition rewritten.",
		es: "Definición reescrita.",
	},
	"note.section.analysis": {
		en: "Analysis rewritten.",
		es: "Análisis reescrito.",
	},
	"note.section.plan": {
		en: "Plan rewritten (its steps kept).",
		es: "Plan reescrito (con sus pasos).",
	},
	"note.section.validation": {
		en: "Validation rewritten.",
		es: "Validación reescrita.",
	},
	"note.section.closing": {
		en: "Closing rewritten.",
		es: "Cierre reescrito.",
	},
	"step.noplan": {
		en: "task %q has no Plan section (a line \"## Plan\") to keep its steps in",
		es: "la tarea %q no tiene sección Plan (una línea \"## Plan\") donde guardar sus pasos",
	},
	"step.moved": {
		en: "step %d no longer says %q: the plan changed since. Look at it again and choose the step once more",
		es: "el paso %d ya no dice %q: el plan ha cambiado desde entonces. Míralo otra vez y vuelve a elegir el paso",
	},
	"note.retired": {
		en: "Retired on %s: %s.",
		es: "Retirada el %s: %s.",
	},
	"note.replaced": {
		en: "Replaced by [[%s]].",
		es: "Sustituida por [[%s]].",
	},
	"profile.title": {
		en: "Profile",
		es: "Perfil",
	},
	"profile.summary": {
		en: "Who I am and how I like to work",
		es: "Quién soy y cómo me gusta trabajar",
	},
	"profile.about": {
		en: "About me",
		es: "Sobre mí",
	},
	"profile.work": {
		en: "How I like to work",
		es: "Cómo me gusta trabajar",
	},
	"profile.assistant": {
		en: "Assistant",
		es: "Asistente",
	},
	"assistant.signature": {
		en: "%s's assistant (AI, Claude)",
		es: "asistente de %s (IA, Claude)",
	},
	"profile.heading.field": {
		en: "a part of the profile cannot hold the heading \"## %s\": the program writes it; leave it out",
		es: "una parte del perfil no puede llevar el encabezado \"## %s\": lo escribe el programa; quítalo",
	},
	"profile.heading": {
		en: "the profile already has the heading \"## %s\": write what goes under it in the work style, without the heading",
		es: "el perfil ya tiene el encabezado \"## %s\": escribe lo que va debajo en la forma de trabajar, sin el encabezado",
	},
	"person.also": {
		en: "also",
		es: "también",
	},
	"review.title": {
		en: "Weekly review %s",
		es: "Revisión semanal %s",
	},
	"review.processed": {
		en: "Captures taken out of the inbox",
		es: "Capturas sacadas del buzón",
	},
	"index.title": {
		en: "Memory index",
		es: "Índice de la memoria",
	},
	"index.generated": {
		en: "Generated by augmented brain after every change: do not edit it by hand. To work on a subject, open its area first.",
		es: "Lo genera augmented brain tras cada cambio: no lo edites a mano. Para trabajar en un tema, abre primero su área.",
	},
	"index.profile": {
		en: "Profile",
		es: "Perfil",
	},
	"index.rules": {
		en: "Rules",
		es: "Reglas",
	},
	"index.shared": {
		en: "Shared notes: they hold in every space. There are no areas or tasks here; those belong to one space.",
		es: "Notas compartidas: valen en todos los espacios. Aquí no hay áreas ni tareas; esas son de un espacio.",
	},
	"index.knowledge": {
		en: "Knowledge",
		es: "Conocimiento",
	},
	"index.areas": {
		en: "Areas",
		es: "Áreas",
	},
	"index.people": {
		en: "People",
		es: "Personas",
	},
	"index.tasks": {
		en: "Live tasks",
		es: "Tareas vivas",
	},
	"index.noarea": {
		en: "No area",
		es: "Sin área",
	},
	"index.none": {
		en: "none yet",
		es: "todavía ninguna",
	},
	"index.someday": {
		en: "Someday: %d tasks, not loaded here.",
		es: "Algún día: %d tareas, no se cargan aquí.",
	},
	"index.waits": {
		en: "waits on",
		es: "espera a",
	},
	"index.next": {
		en: "next",
		es: "siguiente",
	},
	"index.steps": {
		en: "%d/%d steps",
		es: "%d/%d pasos",
	},
	"index.high": {
		en: "important",
		es: "importante",
	},
	"index.due": {
		en: "due %s",
		es: "plazo %s",
	},
	"note.summary.head": {
		en: "# Conversation summary, %s\n\nWritten by Claude Code when it compacted the conversation (%s).",
		es: "# Resumen de la conversación, %s\n\nLo escribió Claude Code al compactar la conversación (%s).",
	},
	"profile.name": {
		en: "Name",
		es: "Nombre",
	},
	// The reference that says what each repository is (brain.DescribeRepo).
	"note.repos.title": {
		en: "Repositories",
		es: "Repositorios",
	},
	"note.repos.summary": {
		en: "What each repository of this space is, one line each",
		es: "Qué es cada repositorio de este espacio, una línea cada uno",
	},
	"note.repos.intro": {
		en: "One line per repository: what it is. The panel's Repositories page and the assistant keep it; you can also edit it by hand, keeping each line as ``- `path` — what it is``.",
		es: "Una línea por repositorio: qué es. La página Repositorios del panel y el asistente la mantienen; también puedes editarla a mano, con cada línea como ``- `ruta` — qué es``.",
	},
}
