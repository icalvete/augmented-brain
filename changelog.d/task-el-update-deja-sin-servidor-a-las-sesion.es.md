- **Tras actualizar, la sesión de una tarea ya no se queda con augmented brain
  desconectado.** `update` paraba el servidor anterior de una sesión que abrió
  `session start`, y Claude no lo vuelve a arrancar en segundo plano. Ahora esa sesión
  sigue con el anterior, que funciona, y `update` la nombra con el comando que la
  reinicia. `session restart <tarea>` la reinicia aunque Claude la dé por «done», que
  es lo que dice Claude de una sesión que solo ha terminado su respuesta.
