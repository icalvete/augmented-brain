- **Cerrar una tarea no deja su sesión apuntada cuando Claude tarda en terminarla.** El
  cierre espera ahora a que acabe el proceso de la sesión antes de quitarla de las
  listas de Claude. Si Claude se queda con la sesión (su worktree tiene cambios sin
  commitear), el registro se va igual y el log dice por qué, con las palabras de
  Claude. Una sesión que sigue en marcha se queda apuntada, y la próxima sesión que se
  abra lo vuelve a intentar.
- **`session list` ya no propone `session start` para una tarea aparcada o cerrada.**
  Dice que su cierre no terminó, y da el `session stop` que lo termina.
