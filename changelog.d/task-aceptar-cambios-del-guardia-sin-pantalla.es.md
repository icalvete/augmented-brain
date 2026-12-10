- **Claude ya no puede sacar la dirección del panel quitando una variable.**
  `augmented-brain panel` y `panel remote` le ocultaban la dirección a Claude solo por la
  variable `CLAUDECODE`, y con `env -u CLAUDECODE` la escribían. Ahora el guardia deniega
  quitar, cambiar o vaciar esa variable, y el panel mira también si entre los programas
  que lo arrancaron hay un proceso `claude`.
- **Una sesión que arranca un programa ya no acepta las listas del guardia.** Una sesión
  abierta con `augmented-brain session start` (o cualquier `claude --bg`) tomaba las
  listas cambiadas fuera del panel como las que habías visto: una sesión que las cambiaba
  y después arrancaba otra las dejaba aceptadas. Ahora solo las toma una sesión que abres tú.
