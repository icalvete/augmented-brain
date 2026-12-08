- **La sesión de una tarea se abre en un repositorio nuevo sin abrir Claude allí a mano.**
  Claude pregunta una vez por repositorio si confía en él, y que confíe en una carpeta de
  arriba no basta, así que cada repositorio o worktree nuevo paraba `session start` hasta
  que lanzabas `claude` allí tú mismo. Añade una carpeta tuya (`~/proyectos`, por ejemplo)
  a las nuevas raíces de confianza en la página Guardia del panel, y bajo ella
  `session start` acepta la pregunta por ti y lo dice. En el resto, nada cambia. El
  guardia ahora también pregunta antes de que el asistente escriba `~/.claude.json`,
  donde Claude guarda esa respuesta.
