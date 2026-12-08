package i18n

// `augmented-brain init` and `space add`: the questions and what comes after.
var initMessages = map[string]msg{
	"init.exists": {
		en: "There is already a configuration in %s: this computer is set up. To bring a space from its backup, use augmented-brain restore; to add one, augmented-brain space add.",
		es: "Ya hay una configuración en %s: este ordenador ya está preparado. Para traer un espacio de su copia, usa augmented-brain restore; para añadir uno, augmented-brain space add.",
	},
	"guided.first.q": {
		en: "Is this your first computer with augmented brain, or do you use it on another one already?\n  1) This is the first one\n  2) I use it on another computer: bring my notes from there",
		es: "¿Es tu primer ordenador con augmented brain, o ya lo usas en otro?\n  1) Es el primero\n  2) Ya lo uso en otro ordenador: traer mis notas de allí",
	},
	"guided.choose": {
		en: "Choose 1-%d",
		es: "Elige 1-%d",
	},
	"guided.choose.again": {
		en: "Answer with a number from 1 to %d.",
		es: "Contesta con un número del 1 al %d.",
	},
	"guided.name.q": {
		en: "This computer's name, for its backups and its remote sessions",
		es: "Nombre de este ordenador, para sus copias y sus sesiones remotas",
	},
	"guided.name.bad": {
		en: "A computer's name has only lowercase letters, digits and dashes, 30 at most. For example: %s",
		es: "El nombre de un ordenador solo lleva minúsculas, cifras y guiones, 30 como mucho. Por ejemplo: %s",
	},
	"guided.name.taken": {
		en: "Note: backups were already made from a computer called %s. If that is another computer, both will share the name; you can change it later with augmented-brain computer name.",
		es: "Ojo: ya hay copias hechas desde un ordenador llamado %s. Si es otro ordenador, los dos compartirán nombre; puedes cambiarlo después con augmented-brain computer name.",
	},
	"guided.nogh": {
		en: "To bring your notes, augmented brain needs gh, GitHub's program, and it is not on this computer. Run the installer again and say yes to gh; for now this computer starts on its own.",
		es: "Para traer tus notas, augmented brain necesita gh, el programa de GitHub, y no está en este ordenador. Vuelve a lanzar el instalador y di que sí a gh; por ahora este ordenador empieza por su cuenta.",
	},
	"guided.login": {
		en: "Your notes are in your GitHub account. Sign in to it:\n  1) Open %s in your browser (sign in to GitHub if it asks).\n  2) Type this code and accept: %s\nWaiting for you to accept… (the code works for 15 minutes)",
		es: "Tus notas están en tu cuenta de GitHub. Entra en ella:\n  1) Abre %s en el navegador (entra en GitHub si te lo pide).\n  2) Escribe este código y acepta: %s\nEsperando a que aceptes… (el código vale 15 minutos)",
	},
	"guided.login.done": {
		en: "✓ Signed in to GitHub.",
		es: "✓ Has entrado en GitHub.",
	},
	"guided.login.late": {
		en: "The code expired before it was accepted.",
		es: "El código ha caducado sin que se aceptara.",
	},
	"guided.login.failed": {
		en: "The GitHub sign-in could not start: %v",
		es: "No se ha podido empezar la entrada en GitHub: %v",
	},
	"guided.asfirst": {
		en: "This computer starts on its own, as a first one. Later, augmented-brain restore brings a space from its backup.",
		es: "Este ordenador empieza por su cuenta, como si fuera el primero. Después, augmented-brain restore trae un espacio de su copia.",
	},
	"guided.looking": {
		en: "Looking for your backups on GitHub…",
		es: "Buscando tus copias en GitHub…",
	},
	"guided.nocopies": {
		en: "There is no augmented brain backup in this GitHub account.",
		es: "No hay ninguna copia de augmented brain en esta cuenta de GitHub.",
	},
	"guided.shared.found": {
		en: "Found your shared notes and your profile (%s): this computer will use them.",
		es: "Encontradas tus notas compartidas y tu perfil (%s): este ordenador las usará.",
	},
	"guided.shared.joined": {
		en: "✓ Shared notes and profile brought: no interview needed.",
		es: "✓ Notas compartidas y perfil traídos: no hace falta la entrevista.",
	},
	"guided.shared.noprimary": {
		en: "None of your computers is the primary yet, so any of them changes your profile and your shared rules. On the one that should decide, run: %s",
		es: "Ninguno de tus ordenadores es todavía el principal, así que cualquiera cambia tu perfil y tus reglas compartidas. En el que deba decidir, lanza: %s",
	},
	"guided.shared.failed": {
		en: "The shared notes could not be joined (%v). Your spaces are here; join them later with: %s",
		es: "No se han podido unir las notas compartidas (%v). Tus espacios ya están; únelas después con: %s",
	},
	"guided.space.q": {
		en: "The space «%s» on your other computers:",
		es: "El espacio «%s» de tus otros ordenadores:",
	},
	"guided.space.bring": {
		en: "Bring it here: %s",
		es: "Traerlo aquí: %s",
	},
	"guided.space.new": {
		en: "Start a new one, of this computer only (its own backup)",
		es: "Empezar uno nuevo, solo de este ordenador (con su propia copia)",
	},
	"guided.space.none": {
		en: "Do not have it on this computer",
		es: "No tenerlo en este ordenador",
	},
	"guided.nospace": {
		en: "No space chosen: this computer gets a new personal space, to work in.",
		es: "Ningún espacio elegido: este ordenador tiene un espacio personal nuevo, para trabajar.",
	},
	"guided.bring.failed": {
		en: "%s could not be brought (%v). Bring it later with: %s",
		es: "No se ha podido traer %s (%v). Tráelo después con: %s",
	},
	"guided.bring.none": {
		en: "No backup could be brought, so this computer is not set up yet. Run the installer again, or answer 1 to start this computer on its own.",
		es: "No se ha podido traer ninguna copia, así que este ordenador aún no está preparado. Vuelve a lanzar el instalador, o contesta 1 para que empiece por su cuenta.",
	},
	"guided.bringing": {
		en: "Bringing %s…",
		es: "Trayendo %s…",
	},
	"guided.from.both": {
		en: "%s, last saved from %s %s",
		es: "%s, guardada por última vez desde %s %s",
	},
	"guided.from.computer": {
		en: "%s, last saved from %s",
		es: "%s, guardada por última vez desde %s",
	},
	"guided.from.ago": {
		en: "%s, last saved %s",
		es: "%s, guardada por última vez %s",
	},
	"guided.remote.q": {
		en: "Remote access: use Claude on this computer from your phone or another computer (claude.ai/code or the Claude app), also after a reboot. The guard stays on.",
		es: "Acceso remoto: usar el Claude de este ordenador desde el móvil u otro ordenador (claude.ai/code o la app de Claude), también tras reiniciar. El guardia sigue activo.",
	},
	"guided.remote.ask": {
		en: "Set it up now? (yes/no)",
		es: "¿Lo preparo ahora? (sí/no)",
	},
	"guided.remote.later": {
		en: "No remote access for now. Whenever you want it: augmented-brain remote install",
		es: "Sin acceso remoto por ahora. Cuando lo quieras: augmented-brain remote install",
	},
	"guided.remote.noclaude": {
		en: "Claude Code is not on this computer, so remote access cannot be set up. Install it, then run augmented-brain remote install.",
		es: "Claude Code no está en este ordenador, así que no se puede preparar el acceso remoto. Instálalo y después lanza augmented-brain remote install.",
	},
	"guided.remote.trust": {
		en: "Claude opens once in %s. It asks whether you trust this folder: choose \"Yes, I trust this folder\" and press Enter. It closes by itself.",
		es: "Claude se abre una vez en %s. Te pregunta si confías en esta carpeta: elige \"Yes, I trust this folder\" y pulsa Enter. Se cierra solo.",
	},
	"guided.remote.firstrun": {
		en: "It is the first time Claude opens on this computer: before that question it asks for a text style and to sign in to your Claude account (open the address it shows and paste back the code it gives).",
		es: "Es la primera vez que Claude se abre en este ordenador: antes de esa pregunta te pide un estilo de texto y entrar en tu cuenta de Claude (abre la dirección que enseña y pega el código que te da).",
	},
	"guided.remote.trusted": {
		en: "✓ Claude trusts the folder.",
		es: "✓ Claude confía en la carpeta.",
	},
	"guided.remote.enable": {
		en: "Claude opens once more, for remote access. It asks \"Enable Remote Control?\": type y and press Enter. It closes by itself.",
		es: "Claude se abre una vez más, para el acceso remoto. Pregunta \"Enable Remote Control?\": escribe y y pulsa Enter. Se cierra solo.",
	},
	"guided.remote.enabled": {
		en: "✓ Remote Control is on for this computer.",
		es: "✓ Remote Control está activado en este ordenador.",
	},
	"guided.remote.notanswered": {
		en: "Claude closed without the answer, so remote access is not set up. Whenever you want it: augmented-brain remote install",
		es: "Claude se ha cerrado sin la respuesta, así que el acceso remoto no está preparado. Cuando lo quieras: augmented-brain remote install",
	},
	"guided.ago.min": {
		en: "%d min ago",
		es: "hace %d min",
	},
	"guided.ago.hours": {
		en: "%d h ago",
		es: "hace %d h",
	},
	"guided.ago.days": {
		en: "%d days ago",
		es: "hace %d días",
	},
	"init.space": {
		en: "Space name (one part of your life: work, personal…)",
		es: "Nombre del espacio (una parte de tu vida: work, personal…)",
	},
	"init.work": {
		en: "Work folder: opening your assistant here selects this space",
		es: "Carpeta de trabajo: abrir tu asistente aquí elige este espacio",
	},
	"init.memory": {
		en: "Memory folder: where this space's notes will live",
		es: "Carpeta de la memoria: donde vivirán las notas de este espacio",
	},
	"init.created": {
		en: "Created:",
		es: "Creado:",
	},
	"init.config": {
		en: "Configuration:",
		es: "Configuración:",
	},
	"init.added": {
		en: "Space %q added.",
		es: "Espacio %q añadido.",
	},
	"init.default": {
		en: "%q is now your default space: it is used outside every space's folder, and its backup keeps your profile.",
		es: "%q es ahora tu espacio por defecto: se usa fuera de las carpetas de los espacios, y su copia de seguridad guarda tu perfil.",
	},
	"init.plugin?": {
		en: "Install the Claude Code plugin now? (yes, no)",
		es: "¿Instalo ahora el plugin de Claude Code? (sí, no)",
	},
	"init.yes": {
		en: "yes",
		es: "sí",
	},
	"init.plugin": {
		en: "Claude Code plugin installed. It loads your space when a session starts, and guards commands and file writes.",
		es: "Plugin de Claude Code instalado. Carga tu espacio al empezar cada sesión y vigila los comandos y las escrituras de ficheros.",
	},
	"init.noclaude": {
		en: "Claude Code was not found. Install it, then add the plugin with:",
		es: "No encuentro Claude Code. Instálalo y después añade el plugin con:",
	},
	"init.notthere": {
		en: "Claude Code finished, but the plugin is not in its list.",
		es: "Claude Code terminó, pero el plugin no está en su lista.",
	},
	"init.noplugin": {
		en: "Warning: the Claude Code plugin is not installed. Until it is, Claude does not load your notes and nothing guards its commands. Install it with the command above; `augmented-brain doctor` checks it.",
		es: "Atención: el plugin de Claude Code no está instalado. Hasta que lo esté, Claude no carga tus notas y nada vigila sus comandos. Instálalo con el comando de arriba; `augmented-brain doctor` lo comprueba.",
	},
	"init.later": {
		en: "To install the Claude Code plugin later:",
		es: "Para instalar el plugin de Claude Code más adelante:",
	},
	"init.interview": {
		en: "ask who you are and how you like to work",
		es: "te preguntará quién eres y cómo te gusta trabajar",
	},
	"init.known": {
		en: "already know you: your profile came from your other computer",
		es: "ya te conocerá: tu perfil ha llegado de tu otro ordenador",
	},
	"init.ready": {
		en: "augmented brain is ready. Your spaces:",
		es: "augmented brain está listo. Tus espacios:",
	},
	"init.now": {
		en: "Now open Claude in your work space:\n  cd %s && claude\nThe first time, it will ask who you are and how you like to work.",
		es: "Ahora abre Claude en tu espacio de trabajo:\n  cd %s && claude\nLa primera vez te preguntará quién eres y cómo te gusta trabajar.",
	},
	"init.newterm": {
		en: "Now open a new terminal (so it finds what was just installed) and type:\n  cd %s && claude\nThe first time, Claude will ask who you are and how you like to work.",
		es: "Ahora abre una terminal nueva (para que encuentre lo recién instalado) y escribe:\n  cd %s && claude\nLa primera vez, Claude te preguntará quién eres y cómo te gusta trabajar.",
	},
	"init.newterm.note": {
		en: "This terminal does not find augmented-brain yet: for its commands, open a new one.",
		es: "Esta terminal todavía no encuentra augmented-brain: para sus comandos, abre una nueva.",
	},
	"init.newterm.reload": {
		en: "This terminal does not find augmented-brain yet. Open a new one, or type this here first:\n  %s",
		es: "Esta terminal todavía no encuentra augmented-brain. Abre una nueva, o escribe esto aquí primero:\n  %s",
	},
	"init.newterm.or": {
		en: "Or stay in this one: type this first, then the line above.\n  %s",
		es: "O sigue en esta: escribe esto primero, y después la línea de arriba.\n  %s",
	},
	"init.newterm.windows": {
		en: "This window already finds augmented-brain. Windows that were open before do not: close them and open new ones.",
		es: "Esta ventana ya encuentra augmented-brain. Las que ya estaban abiertas, no: ciérralas y abre otras nuevas.",
	},
	"init.launch": {
		en: "From now on, to work: open a new terminal and type\n  cd %s && claude\nThe first time, Claude will ask who you are and how you like to work.",
		es: "A partir de ahora, para trabajar: abre una terminal nueva y escribe\n  cd %s && claude\nLa primera vez, Claude te preguntará quién eres y cómo te gusta trabajar.",
	},
	"init.desktop": {
		en: "From now on, to work: open the Claude app, go to the Code tab and click + New. Without choosing a folder you work in your personal space; for the work one, pick the folder %s with Choose….\n(Or, in a new terminal: cd %[1]s && claude)\nThe first time, sign in with your account; Claude will ask who you are and how you like to work.",
		es: "A partir de ahora, para trabajar: abre la app de Claude, ve a la pestaña Code y pulsa + New. Sin elegir carpeta trabajas en tu espacio personal; para el de trabajo, elige con Choose… la carpeta %s.\n(O, en una terminal nueva: cd %[1]s && claude)\nLa primera vez, entra con tu cuenta; Claude te preguntará quién eres y cómo te gusta trabajar.",
	},
	"init.desktop.pick": {
		en: "From now on, to work: open the Claude app, go to the Code tab, click + New and pick with Choose… the folder of a space, such as %s.\n(Or, in a new terminal: cd %[1]s && claude)\nThe first time, sign in with your account; Claude will ask who you are and how you like to work.",
		es: "A partir de ahora, para trabajar: abre la app de Claude, ve a la pestaña Code, pulsa + New y elige con Choose… la carpeta de un espacio, como %s.\n(O, en una terminal nueva: cd %[1]s && claude)\nLa primera vez, entra con tu cuenta; Claude te preguntará quién eres y cómo te gusta trabajar.",
	},
	"init.reach.value": {
		en: "reach %q: use machine or spaces.",
		es: "reach %q: usa machine o spaces.",
	},
	"init.reach.set": {
		en: "--reach is only for the first setup, and this computer already has one. To change where augmented brain acts, open the panel's Guard page (augmented-brain panel).",
		es: "--reach es solo para la primera configuración, y este ordenador ya tiene una. Para cambiar dónde actúa augmented brain, abre la página Guardia del panel (augmented-brain panel).",
	},
	"init.space.work": {
		en: "work",
		es: "trabajo",
	},
	"init.notes": {
		en: "notes",
		es: "notas",
	},
}
