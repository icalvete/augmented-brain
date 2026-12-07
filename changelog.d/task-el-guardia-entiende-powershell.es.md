- **En Windows, Claude puede leer el sistema con PowerShell, y hacerse administrador de
  forma segura.** El guardia paraba cualquier comando de PowerShell. Ahora deja pasar los
  cmdlets que solo leen (`Get-ChildItem`, `Get-Content`, `Get-CimInstance`…) y para el
  resto, sobre todo lo que podría esconder un comando dentro de uno que lee (`$( )`,
  `{ }`, `[IO.File]::`, redirecciones). Con una excepción de root, `gsudo <comando>` te
  pregunta, y el comando que ejecuta también se mira; `runas`, `Start-Process -Verb
  RunAs`, la caché de gsudo y un shell elevado se paran. `augmented-brain doctor` avisa si
  gsudo guarda su elevación o si arrancaste desde un terminal abierto como administrador.
