- **A keychain that locks while you work is told at once, and the line that opens it
  says whether it opened.** If the keychain's program stopped and came back locked, a
  session already running did not know: secrets read as missing, and nobody heard for
  hours. Now every session hears it before each answer and you see it in its window,
  also right after a command that reads a secret. The line that opens it used to end
  in silence even with a wrong password; it now ends with the new command
  `augmented-brain keychain`, which says "open" or "still locked". Sessions are also
  told never to make a new keychain to get out of a locked one, which loses every
  secret it holds.
