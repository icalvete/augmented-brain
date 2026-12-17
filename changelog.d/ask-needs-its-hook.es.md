- **Arreglado: tu clic en Aprobar se perdía en una sesión que empezó antes de la 1.7.0.**
  Una sesión sigue con el plugin con el que empezó. Tras actualizar, una sesión así te
  hacía la pregunta de un programa con los dos botones, pero no tenía con qué recoger tu
  clic, y el programa volvía a preguntar. Ahora una sesión pregunta con botones solo si
  su plugin puede recoger la respuesta; la que empezó antes te manda a la página Hoy del
  panel, como antes, y te dice que reiniciarla (`augmented-brain session restart`) trae
  los botones.
