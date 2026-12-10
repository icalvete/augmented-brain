- **Claude ya no puede sacar la dirección del panel quitando una variable.**
  `augmented-brain panel` y `panel remote` le ocultaban la dirección a Claude solo por la
  variable `CLAUDECODE`, y con `env -u CLAUDECODE` la escribían. Ahora el guardia deniega
  quitar, cambiar o vaciar esa variable, y el panel mira también si entre los programas
  que lo arrancaron hay un proceso `claude`.
