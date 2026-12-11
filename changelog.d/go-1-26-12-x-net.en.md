- **Security fixes from Go 1.26.12 and golang.org/x/net 0.64.0.** Five known issues in
  `net/http`, `mime/multipart` and `x/net` (GO-2026-7037, 7039, 7049, 7051 and 7052) that
  the program could reach, mostly too much CPU on crafted input. The programs are now
  built with the versions that fix them.
