# En un servidor gestionado con Puppet

[Read in English](puppet.md)

Si tus máquinas se montan con Puppet, augmented brain también. El módulo
[icalvete/puppet-augmented_brain](https://github.com/icalvete/puppet-augmented_brain)
prepara una máquina Linux sin escritorio (un servidor, una VPS) para una persona: lo que
necesita root, y los programas, instalados una vez en la carpeta de esa persona. Lo que
solo puede hacer una persona, como iniciar sesión, queda para ella, y esta página lo
recorre.

Es para quien ya usa Puppet. Sin él, el mismo servidor se monta a mano: mira
[En un servidor sin escritorio](server.es.md).

## Qué hace el módulo

Una clase, `augmented_brain`, con el usuario como único parámetro obligatorio. Cada parte
se puede apagar con su parámetro.

- **Un llavero:** `gnome-keyring`, `libsecret-tools` (el comando `secret-tool`) y
  `dbus-user-session`, para que augmented brain guarde secretos en una máquina sin
  escritorio.
- **gh y glab**, los programas de GitHub y de GitLab: gh del repositorio apt de GitHub,
  glab de una versión concreta, comprobada por su sha256.
- **Tailscale**, de su propio repositorio apt, en marcha.
- **El linger** del usuario: sus servicios arrancan cuando arranca la máquina, sin que
  nadie entre. El [acceso remoto](remote.es.md) lo necesita.
- **Claude Code y el programa de augmented brain** en `~/.local/bin`, como ese usuario,
  con sus propios instaladores, una vez. Los dos se actualizan solos después, así que el
  módulo no fija su versión. El programa se instala sin preparar nada: no crea ningún
  espacio.

Cada parámetro, con su valor por defecto, está en el
[README](https://github.com/icalvete/puppet-augmented_brain#readme) del módulo.

## Qué te deja a ti

- **Iniciar sesión en Claude Code.**
- **Tus espacios:** nuevos con `augmented-brain init`, o los tuyos desde una copia con
  `augmented-brain restore`.
- **El llavero en sí:** crearlo con una contraseña y abrirlo después de cada reinicio. En
  una máquina sin escritorio nadie teclea esa contraseña al arrancar.
- **Entrar en tu tailnet,** si usas Tailscale: `sudo tailscale up`, y quitar la caducidad
  de la clave de la máquina en la consola de Tailscale, o se cae a los 180 días.

## Un ejemplo: una VPS en la que trabajas desde el portátil

Lucía alquila un servidor pequeño, `atlas.example.com`, que gestiona su Puppet. Quiere
allí sus notas y sus sesiones, siempre encendidas, y trabajar con ellas desde Claude
Desktop en su portátil y desde el móvil.

### 1. El nodo

En su código de Puppet, junto al resto del nodo:

```puppet
node 'atlas.example.com' {
  class { 'augmented_brain':
    user => 'lucia',
  }
}
```

El usuario tiene que existir ya: el módulo no lo crea. En la siguiente pasada de Puppet,
la máquina tiene todo lo de la lista de arriba.

### 2. Iniciar sesión en Claude

Entra por SSH como `lucia` y abre Claude una vez:

```bash
ssh lucia@atlas.example.com
```

```bash
claude
```

Claude enseña un enlace para iniciar sesión desde cualquier navegador. Después, `/exit`.

### 3. Crear el llavero

La primera vez, el mismo comando crea el llavero con la contraseña que teclea; después,
lo abre. Pide la contraseña sin enseñarla:

```bash
read -rsp 'Llavero: ' P; echo; printf '%s' "$P" | gnome-keyring-daemon --unlock --replace --components=secrets --daemonize; unset P; augmented-brain keychain
```

La última parte, `augmented-brain keychain`, dice si se ha abierto: con una contraseña
equivocada, dice que sigue cerrado. Mientras está cerrado, augmented brain no da un
secreto por perdido: `restore` y la página Secretos del panel dicen que no han podido
preguntar al llavero.

### 4. Sus espacios

Ya tenía augmented brain en el portátil, con copia de seguridad, así que recupera cada
espacio:

```bash
augmented-brain restore https://github.com/lucia/augmented-brain-personal.git
```

`restore` nombra lo que no ha traído, como las listas del guardia y los secretos que le
faltan a este llavero, cada uno con el comando para guardarlo. Mira
[Copia de seguridad y restauración](backup.es.md). Si empezara de cero, sería
`augmented-brain init`.

### 5. El acceso remoto

Para que Claude Desktop y el móvil lleguen a las sesiones del servidor:

```bash
augmented-brain remote install
```

El linger ya está activado, por el módulo. Queda confiar en cada carpeta que nombra
`install`: abrir `claude` allí una vez y aceptar. Mira [Acceso remoto](remote.es.md).
Desde entonces, en Claude Desktop elige el entorno con el nombre del servidor y del
espacio, como `atlas-personal` (`augmented-brain remote status` enseña el nombre).

### 6. El panel

En un servidor no hay navegador. Desde una sesión SSH, `augmented-brain panel --no-browser`
escribe el comando del túnel SSH que abre el panel desde su portátil. Con Tailscale,
`augmented-brain panel remote` lo abre también para el móvil. Mira
[El panel desde otro dispositivo](panel-remote.es.md).

### Después de un reinicio

El acceso remoto vuelve solo. El llavero no: hasta que se abre, nada puede leer un
secreto. Tras un reinicio, entra por SSH y vuelve a lanzar el comando del paso 3. Las
sesiones de fondo que había abierto con `claude --bg` tampoco vuelven: las reanuda desde
su carpeta.

## Conviene saber

- **Por SSH sin terminal** (`ssh atlas.example.com augmented-brain doctor`), el programa
  no aparece: `~/.local/bin` solo entra en el PATH de las shells interactivas. Llámalo
  como `~/.local/bin/augmented-brain`.
- **Las actualizaciones no son cosa de Puppet.** Claude Code y augmented brain se
  actualizan solos, como en cualquier máquina. Si la máquina se reinstala, Puppet los
  vuelve a poner.
- **En una máquina Arm,** pon `glab_sha256` con el de su `.deb`, o apaga glab
  (`glab => false`).
