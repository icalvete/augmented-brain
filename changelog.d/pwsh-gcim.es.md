- **En Windows, el guardia ya no toma `gcim` por `Get-CimInstance`.** El PowerShell de
  Windows no tiene ese alias: allí la palabra ejecuta el programa del PATH que se llame
  así, y el guardia lo dejaba pasar como una lectura. Ahora lo para.
