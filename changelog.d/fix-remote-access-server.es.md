- **Tras un update, las sesiones del acceso remoto ya no se quedan con augmented brain
  desconectado.** `update` paraba el servidor anterior de una sesión de
  `claude remote-control` contando con que Claude arrancara el nuevo, y no lo hace.
  Ahora esa sesión se queda con el anterior, que funciona, y `update` la nombra con el
  comando que la reinicia con la misma conversación.
