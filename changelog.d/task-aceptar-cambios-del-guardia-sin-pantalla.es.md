- **Claude ya no puede sacar la dirección del panel quitando una variable.**
  `augmented-brain panel` y `panel remote` le ocultaban la dirección a Claude solo por la
  variable `CLAUDECODE`, y con `env -u CLAUDECODE` la escribían. Ahora el guardia deniega
  quitar, cambiar o vaciar esa variable, y el panel mira también si entre los programas
  que lo arrancaron hay un proceso `claude`.
- **Una sesión que arranca un programa ya no acepta las listas del guardia.** Una sesión
  abierta con `augmented-brain session start` (o cualquier `claude --bg`) tomaba las
  listas cambiadas fuera del panel como las que habías visto: una sesión que las cambiaba
  y después arrancaba otra las dejaba aceptadas. Ahora solo las toma una sesión que abres tú.
- **Acepta las listas del guardia desde el móvil.** En la página Guardia puedes autorizar
  dispositivos de tu red de Tailscale (`remote_devices` en `guard.toml`). Desde uno de
  ellos, el panel remoto cambia y acepta las listas, como el panel de este ordenador: en
  Linux, en cada petición comprueba que la conexión es de Tailscale, qué dispositivo la
  mandó y que no es este ordenador. En otros sistemas, y desde cualquier otro
  dispositivo, la página solo enseña, como antes.
- **Aceptar las listas te pide marcar que has visto qué ha cambiado.** La página Guardia
  enseña lo que se ha añadido y quitado, y el botón necesita la casilla marcada.
- **`doctor` dice cómo aceptar las listas del guardia en un ordenador sin pantalla,** y
  recomienda Tailnet Lock cuando hay dispositivos que pueden cambiar el guardia desde el
  panel remoto.
