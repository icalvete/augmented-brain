- **On a Mac, `doctor` and `augmented-brain keychain` now say whether the keychain is
  open.** Before, augmented brain could not tell on macOS. When it is locked, they give
  `security unlock-keychain; augmented-brain keychain`, which asks for the password in
  the terminal and then says whether it opened. Sessions do not ask before every message
  on a Mac, because a locked keychain makes macOS show a password window each time.
