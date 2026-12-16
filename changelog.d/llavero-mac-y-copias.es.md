- **En un Mac, `doctor` y `augmented-brain keychain` dicen ahora si el llavero está
  abierto.** Antes augmented brain no lo sabía en macOS. Si está cerrado, dan
  `security unlock-keychain; augmented-brain keychain`, que pide la contraseña en la
  terminal y después dice si se ha abierto. En un Mac las sesiones no lo preguntan antes
  de cada mensaje, porque con el llavero cerrado macOS enseñaría una ventana de
  contraseña cada vez.
