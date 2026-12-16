# En un servidor sin escritorio

[Read in English](server.md)

augmented brain puede vivir en una máquina a la que nunca te sientas: un servidor
alquilado (una VPS), o un ordenador de casa siempre encendido. Tus notas y tus sesiones
se quedan allí, y trabajas con ellas desde Claude Desktop,
[claude.ai/code](https://claude.ai/code) o el móvil. Cierras el portátil y las sesiones
siguen.

Esta página monta esa máquina a mano, desde un servidor Ubuntu o Debian vacío, con un
ejemplo de principio a fin. Si tus máquinas se montan con Puppet, un módulo hace la parte
que necesita root: mira [En un servidor gestionado con Puppet](puppet.es.md).

## Qué necesitas

- Un servidor Linux con systemd, como Ubuntu o Debian, al que llegas por SSH.
- Un usuario normal en él, no root, que pueda usar `sudo`. El instalador se niega a
  funcionar como root.
- Tu cuenta de Claude, la misma que usas en el portátil.

## Qué necesita root y qué no

Tres cosas necesitan un administrador, una vez:

- **Un llavero:** en una máquina sin escritorio, nada lo pone. augmented brain guarda
  secretos, como la sesión de Telegram o los nombres de tus tokens, en el llavero del
  sistema. Tres paquetes lo dan: `gnome-keyring`, `libsecret-tools` y
  `dbus-user-session`.
- **Linger:** los servicios de un usuario normalmente solo funcionan mientras ese usuario
  tiene la sesión abierta. Linger los mantiene tras un reinicio, sin nadie conectado. El
  acceso remoto lo necesita.
- **Tailscale,** solo si lo quieres: una red privada entre tus dispositivos, para que el
  panel se abra en el móvil sin abrir el servidor a internet.

Todo lo demás es tuyo, sin contraseña: el programa, Claude Code, iniciar sesión, tus
espacios y el acceso remoto.

## Un ejemplo: una VPS en la que trabajas desde el portátil

Sam alquila un servidor Ubuntu pequeño, `vega.example.com`, con un usuario `sam`. Quiere
allí las notas y las sesiones, siempre encendidas, y trabajar con ellas desde Claude
Desktop en un portátil y desde el móvil.

### 1. Los paquetes

En una sesión SSH en el servidor:

```bash
ssh sam@vega.example.com
```

```bash
sudo apt-get update && sudo apt-get install -y git curl gnome-keyring libsecret-tools dbus-user-session
```

`dbus-user-session` se nota en el siguiente inicio de sesión: cierra la sesión SSH y
vuelve a entrar.

### 2. El programa y Claude Code

El instalador de siempre, con un ajuste: `AB_NO_DESKTOP=1`, para que no ofrezca la app de
escritorio, que en un servidor no sirve.

```bash
curl -fsSL https://github.com/icalvete/augmented-brain/releases/latest/download/install.sh | AB_NO_DESKTOP=1 sh
```

Instala Claude Code y el programa en `~/.local/bin`, añade esa carpeta al PATH y crea tus
espacios en `~/augmented-brain`: `personal` y `work`. Primero pregunta el idioma, y
después antes de cada instalación; también ofrece gh, el programa de GitHub, que hace la
copia de seguridad. Mira [Instalación](install.es.md).

### 3. Iniciar sesión en Claude

Al final, el instalador ofrece abrir Claude en tu espacio work. Di que no: el acceso
remoto empieza en el espacio personal, así que inicia sesión allí. Abre una sesión SSH
nueva (para que valga el PATH nuevo) y lanza:

```bash
cd ~/augmented-brain/personal && claude
```

Claude enseña un enlace: ábrelo en cualquier navegador, en el portátil o en el móvil, e
inicia sesión. Acepta «confiar en esta carpeta». Después, `/exit`. No te saltes este
paso: sin él, el acceso remoto no puede funcionar.

### 4. Crear el llavero

La primera vez, este comando crea el llavero con la contraseña que tecleas; después, lo
abre. Pide la contraseña sin enseñarla:

```bash
read -rsp 'Llavero: ' P; echo; printf '%s' "$P" | gnome-keyring-daemon --unlock --replace --components=secrets --daemonize; unset P; augmented-brain keychain
```

Escribe un par de líneas, como `Replacing daemon…` y `GNOME_KEYRING_CONTROL=…`: es
normal. `gnome-keyring-daemon` dice lo mismo con una contraseña equivocada, así que la
línea acaba con [`augmented-brain keychain`](commands.es.md#augmented-brain-keychain), que
dice si el llavero se ha abierto. Si dice que está cerrado, la contraseña no era la
buena: vuelve a lanzar la línea.

Elige una contraseña solo para este llavero y guárdala en tu gestor de contraseñas: hace
falta tras cada reinicio, y también cuando el programa del llavero se para y vuelve
cerrado, que puede pasar sin reiniciar. Nunca crees un llavero nuevo para salir de uno
cerrado: un llavero nuevo pierde todos los secretos del viejo. Guarda además una copia de
tus secretos en otro sitio, como tu gestor de contraseñas.

Mientras el llavero está cerrado, augmented brain no da un secreto por perdido: cada
sesión nueva de Claude, `doctor`, `restore` y la página Secretos del panel dicen que está
cerrado, con la línea que lo abre. Una sesión que ya está en marcha se entera antes de
cada respuesta, y tú lo ves en su ventana.

### 5. Tus espacios

Sam empieza de cero, así que le bastan los espacios que creó el instalador. Si vienes de
otro ordenador con copia de seguridad, recupera cada espacio:

```bash
augmented-brain restore https://github.com/sam/augmented-brain-personal.git
```

`restore` nombra lo que no ha traído, como las listas del guardia y los secretos que le
faltan a este llavero, cada uno con el comando para guardarlo. Mira
[Copia de seguridad y restauración](backup.es.md).

### 6. Linger

Una vez, con tu nombre de usuario:

```bash
sudo loginctl enable-linger sam
```

### 7. El acceso remoto

Para que Claude Desktop y el móvil lleguen a las sesiones del servidor:

```bash
augmented-brain remote install
```

Arranca un servicio para tu espacio por defecto, `personal`, y nombra las carpetas en
las que Claude aún no confía: abre `claude` allí una vez y acepta, como en el paso 3.
Para llegar también a `work`, pon los dos espacios en `remote.toml` y vuelve a instalar:
mira [Una puerta por espacio](remote.es.md#una-puerta-por-espacio). Después,
compruébalo:

```bash
augmented-brain remote status
```

Enseña, para cada espacio, el servicio, la confianza de la carpeta y el linger, y el
nombre del entorno, como `vega-personal`. En el portátil, en Claude Desktop (pestaña
Code) o en claude.ai/code, Sam elige ese entorno y abre una sesión. Mira
[Acceso remoto](remote.es.md).

Si el entorno no aparece, mira el registro del propio servicio. «You must be logged in»
ahí quiere decir que falta el paso 3: inicia sesión, y el servicio lo vuelve a intentar
solo.

```bash
journalctl --user -u augmented-brain-remote-personal -n 20
```

### 8. El panel

Un servidor no tiene navegador. Desde una sesión SSH:

```bash
augmented-brain panel --no-browser
```

Escribe la dirección y el comando del túnel SSH que hay que lanzar en el portátil. Abre
primero el túnel y déjalo en marcha; después abre la dirección en el navegador del
portátil: vale una vez, en 2 minutos. Si se pasa el tiempo, vuelve a lanzar
`panel --no-browser` para tener otra. Con Tailscale, `augmented-brain panel remote` lo
abre también para el móvil. Mira [El panel desde otro dispositivo](panel-remote.es.md).

### 9. Tailscale, si lo quieres

Con las instrucciones de Tailscale para Ubuntu, y después entrando en tu tailnet:

```bash
curl -fsSL https://tailscale.com/install.sh | sh
```

```bash
sudo tailscale up
```

En la consola de administración de Tailscale, quita la **caducidad de la clave** (key
expiry) del servidor, o sale de la tailnet a los 180 días.

### Después de un reinicio

El acceso remoto vuelve solo, gracias al linger. El llavero no: en una máquina sin
escritorio nadie teclea su contraseña al arrancar. Tras un reinicio, entra por SSH y
vuelve a lanzar el comando del paso 4. Hasta que lo hagas, cada sesión nueva de Claude
te lo dice, y también `augmented-brain doctor`, con una línea que hace lo mismo. Las sesiones de fondo abiertas con `claude --bg`
tampoco vuelven: reanúdalas desde su carpeta.

## Conviene saber

- **Por SSH sin terminal** (`ssh vega.example.com augmented-brain doctor`), el programa
  no aparece: en Ubuntu, `~/.bashrc` se para pronto en una shell que no es interactiva,
  antes de la línea que añade `~/.local/bin`. Llámalo como
  `~/.local/bin/augmented-brain`. Aun así, `doctor` lanzado de esa forma dice que falta
  Claude Code, por lo mismo: compruébalo desde una sesión interactiva (`ssh -t`).
- **Las actualizaciones** son como en cualquier máquina: Claude Code y augmented brain se
  actualizan solos.
- **Mantenlo seguro:** el acceso remoto es una puerta permanente al servidor para quien
  entre en tu cuenta de Claude. Lee [Mantenlo seguro](remote.es.md#mantenlo-seguro)
  antes de dejarlo abierto.
- **Compruébalo todo a la vez** con `augmented-brain doctor`.
