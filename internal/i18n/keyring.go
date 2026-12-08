package i18n

// The system keychain: when it is locked, and how to open it.
var keyringMessages = map[string]msg{
	// A line of shell, shown as is (never formatted): it asks for the password without
	// showing it and hands it to gnome-keyring-daemon on its standard input.
	"keyring.unlock.cmd": {
		en: `printf 'Keychain password: '; stty -echo; read -r p; stty echo; echo; printf %s "$p" | gnome-keyring-daemon --unlock --replace --components=secrets --daemonize >/dev/null; unset p`,
		es: `printf 'Contraseña del llavero: '; stty -echo; read -r p; stty echo; echo; printf %s "$p" | gnome-keyring-daemon --unlock --replace --components=secrets --daemonize >/dev/null; unset p`,
	},
	"keyring.err.locked": {
		en: "the keychain is locked, so its secrets cannot be read. Open it in a terminal of this computer with this line, which asks for its password, then try again: %s",
		es: "el llavero está cerrado, así que sus secretos no se pueden leer. Ábrelo en una terminal de este ordenador con esta línea, que pide su contraseña, y vuelve a probar: %s",
	},
	"keyring.err.locked.other": {
		en: "the keychain is locked, so its secrets cannot be read. Open it in the program that keeps it, then try again",
		es: "el llavero está cerrado, así que sus secretos no se pueden leer. Ábrelo en el programa que lo guarda y vuelve a probar",
	},
	"doctor.part.keychain": {
		en: "the keychain",
		es: "el llavero",
	},
	"doctor.keychain.open": {
		en: "the system keychain is open",
		es: "el llavero del sistema está abierto",
	},
	"doctor.keychain.locked": {
		en: "the system keychain is locked: no secret can be read, and Telegram reads as not connected",
		es: "el llavero del sistema está cerrado: no se puede leer ningún secreto y Telegram sale como no conectado",
	},
	"doctor.keychain.locked.fix": {
		en: "Open it in a terminal of this computer with this line, which asks for its password without showing it: %s",
		es: "Ábrelo en una terminal de este ordenador con esta línea, que pide su contraseña sin enseñarla: %s",
	},
	"doctor.keychain.locked.other": {
		en: "Open it in the program that keeps it.",
		es: "Ábrelo en el programa que lo guarda.",
	},
	"doctor.keychain.none": {
		en: "the system keychain has not been made yet: no secret can be stored in it",
		es: "el llavero del sistema aún no está creado: no se puede guardar ningún secreto en él",
	},
	"doctor.keychain.none.fix": {
		en: "On a computer without a desktop, this line makes it, with the password you type, and opens it: %s",
		es: "En un ordenador sin escritorio, esta línea lo crea, con la contraseña que escribas, y lo abre: %s",
	},
}
