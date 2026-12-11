- **Arreglos de seguridad de Go 1.26.12 y golang.org/x/net 0.64.0.** Cinco fallos
  conocidos en `net/http`, `mime/multipart` y `x/net` (GO-2026-7037, 7039, 7049, 7051 y
  7052) a los que el programa podía llegar, sobre todo un gasto excesivo de CPU con una
  entrada preparada. Los programas se compilan ya con las versiones que los arreglan.
