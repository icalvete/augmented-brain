package i18n

// The encrypted copy of the secrets' values: secrets copy and secrets restore.
var secretsMessages = map[string]msg{
	"usage.secrets": {
		en: "usage: augmented-brain secrets copy [on | off | now [--mine]] | secrets restore",
		es: "uso: augmented-brain secrets copy [on | off | now [--mine]] | secrets restore",
	},
	"secrets.unsupported": {
		en: "augmented brain cannot read this computer's keychain (only Linux and macOS), so it cannot copy its secrets.",
		es: "augmented brain no sabe leer el llavero de este ordenador (solo Linux y macOS), así que no puede copiar sus secretos.",
	},
	"secrets.ask": {
		en: "Passphrase of the copy: ",
		es: "Frase de paso de la copia: ",
	},
	"secrets.ask.again": {
		en: "The same passphrase again: ",
		es: "La misma frase otra vez: ",
	},
	"secrets.ask.different": {
		en: "The two passphrases are not the same. Nothing changed.",
		es: "Las dos frases no son iguales. No he cambiado nada.",
	},
	"secrets.ask.short": {
		en: "The passphrase is too short: at least %d characters. A few words you remember work well. Nothing changed.",
		es: "La frase es demasiado corta: al menos %d caracteres. Unas cuantas palabras que recuerdes funcionan bien. No he cambiado nada.",
	},
	"secrets.ask.none": {
		en: "No passphrase was typed. Nothing changed.",
		es: "No se ha escrito ninguna frase. No he cambiado nada.",
	},
	"secrets.copy.intro": {
		en: "augmented brain will keep an encrypted copy of the values of the secrets in your list, and it travels with your backup. Choose a passphrase for it.\nKeep the passphrase in your password manager, or on paper: if this keychain is lost, it is the only way to open the copy. Nobody can recover it for you.",
		es: "augmented brain guardará una copia cifrada del valor de los secretos de tu lista, y viaja con tu copia de seguridad. Elige una frase de paso para ella.\nGuarda la frase en tu gestor de contraseñas, o en papel: si este llavero se pierde, es la única forma de abrir la copia. Nadie puede recuperarla por ti.",
	},
	"secrets.copy.otherphrase": {
		en: "This passphrase does not open the copy your other computers already made. Use the same one: with two, a lost keychain would need both. Nothing changed.",
		es: "Esta frase no abre la copia que ya han hecho tus otros ordenadores. Usa la misma: con dos, un llavero perdido necesitaría las dos. No he cambiado nada.",
	},
	"secrets.copy.on": {
		en: "✓ The encrypted copy is on. From now on each backup brings it up to date.",
		es: "✓ La copia cifrada está activada. A partir de ahora, cada copia de seguridad la pone al día.",
	},
	"secrets.copy.wason": {
		en: "The encrypted copy was already on here. To change its passphrase: secrets copy off, then on.",
		es: "La copia cifrada ya estaba activada aquí. Para cambiar su frase: secrets copy off y después on.",
	},
	"secrets.copy.off": {
		en: "The encrypted copy is off here: its passphrase left this keychain. The copy made so far stays in your backup; delete %s if you want it gone.",
		es: "La copia cifrada está desactivada aquí: su frase ha salido de este llavero. La copia hecha hasta ahora sigue en tu copia de seguridad; borra %s si no la quieres.",
	},
	"secrets.copy.wasoff": {
		en: "The encrypted copy was not on here.",
		es: "La copia cifrada no estaba activada aquí.",
	},
	"secrets.copy.status.on": {
		en: "The encrypted copy is on here.",
		es: "La copia cifrada está activada aquí.",
	},
	"secrets.copy.status.off": {
		en: "The encrypted copy is not on here: the values of your secrets travel nowhere. `augmented-brain secrets copy on` turns it on.",
		es: "La copia cifrada no está activada aquí: el valor de tus secretos no viaja a ningún sitio. `augmented-brain secrets copy on` la activa.",
	},
	"secrets.copy.done": {
		en: "Copied: %d secrets of your list (%s).",
		es: "Copiados: %d secretos de tu lista (%s).",
	},
	"secrets.copy.last": {
		en: "Last brought up to date: %s, with %d secrets.",
		es: "Puesta al día por última vez: %s, con %d secretos.",
	},
	"secrets.copy.never": {
		en: "It has not been brought up to date on this computer yet.",
		es: "Aún no se ha puesto al día en este ordenador.",
	},
	"secrets.copy.missing": {
		en: "In your list, not in the copy: %s. A backup copies them, if this keychain has them.",
		es: "En tu lista, pero no en la copia: %s. Una copia de seguridad los copia, si este llavero los tiene.",
	},
	"secrets.copy.notthere": {
		en: "In your list, not in this keychain (so not copied from here): %s.",
		es: "En tu lista, pero no en este llavero (así que no se copian desde aquí): %s.",
	},
	"secrets.copy.differ": {
		en: "Another computer copied another value of %s. The copy keeps it. If the right one is this computer's, run `augmented-brain secrets copy now --mine`.",
		es: "Otro ordenador ha copiado otro valor de %s. La copia se queda con ese. Si el bueno es el de este ordenador, lanza `augmented-brain secrets copy now --mine`.",
	},
	"secrets.copy.locked": {
		en: "The copy was left as it was: %s",
		es: "La copia se ha quedado como estaba: %s",
	},
	"secrets.copy.failed": {
		en: "The copy could not be brought up to date: %s",
		es: "No se ha podido poner al día la copia: %s",
	},
	"secrets.restore.none": {
		en: "There is no encrypted copy of your secrets here (%s). A restore of your backup brings it, when the copy was on.",
		es: "Aquí no hay copia cifrada de tus secretos (%s). Un restore de tu copia de seguridad la trae, si estaba activada.",
	},
	"secrets.restore.wrong": {
		en: "This passphrase does not open the copy. Nothing changed: try again.",
		es: "Esta frase no abre la copia. No he cambiado nada: vuelve a probar.",
	},
	"secrets.restore.stored": {
		en: "✓ Back in the keychain: %s.",
		es: "✓ De vuelta en el llavero: %s.",
	},
	"secrets.restore.already": {
		en: "Already in the keychain, left as they are: %s.",
		es: "Ya estaban en el llavero; no los he tocado: %s.",
	},
	"secrets.restore.closed": {
		en: "In the copy, but not with this passphrase: %s.",
		es: "En la copia, pero no con esta frase: %s.",
	},
	"secrets.restore.nothing": {
		en: "The copy holds no secret.",
		es: "La copia no tiene ningún secreto.",
	},
	"secrets.restore.after": {
		en: "To keep copying them from this computer: augmented-brain secrets copy on, with the same passphrase.",
		es: "Para seguir copiándolos desde este ordenador: augmented-brain secrets copy on, con la misma frase.",
	},
	"restore.secretcopy": {
		en: "The backup has an encrypted copy of the values of your secrets. To put them back in this keychain, run this, which asks for its passphrase:\n\n    augmented-brain secrets restore",
		es: "La copia de seguridad tiene una copia cifrada del valor de tus secretos. Para devolverlos a este llavero, lanza esto, que pide su frase de paso:\n\n    augmented-brain secrets restore",
	},
}
