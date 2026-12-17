- **`augmented-brain dispatch on` works the first time.** On a computer where the
  dispatch had never run, it refused, saying Claude would run on an API key: the folder
  it checks the subscription in did not exist yet. It now makes that folder first. When
  Claude Code cannot be started at all (for instance while it updates itself), it says
  so, instead of blaming an API key.
