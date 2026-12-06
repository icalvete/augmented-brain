- **Cerrar o aparcar una tarea cierra su sesión aunque estuviera ocupada.** Si la sesión
  seguía respondiendo, o esperando un permiso, durante los 30 minutos que espera el
  cierre, se quedaba abierta para siempre. Ahora el cierre queda apuntado, y la sesión
  se cierra cuando acaba una respuesta.
- **`session start` ya no duplica una sesión lanzada a mano.** Si Claude ya tiene una
  sesión de la tarea con el mismo nombre y en la misma carpeta (lanzada con `claude
  --bg`, o traída de otro ordenador), esa pasa a ser la sesión de la tarea y queda
  fijada, en vez de abrirse otra al lado.
- **`session start` sobre una tarea aparcada la retoma.** La tarea vuelve a la fase que
  tenía antes de aparcarla, así que aparcarla otra vez cierra su sesión. Antes la tarea
  seguía aparcada con una sesión abierta que nada cerraba.
- **Una sesión de tarea que Claude perdió vuelve con su conversación.** Si Claude ya no
  tiene la última sesión de la tarea pero su conversación sigue en el ordenador,
  `session start` la vuelve a abrir con esa conversación, en vez de una sesión nueva que
  no sabe nada de lo hecho.
- **Se quitan las fijadas de sesiones que Claude ya no tiene.** Una sesión de tarea cuyo
  proceso desaparecía dejaba su fijada; ahora abrir una sesión las quita.
