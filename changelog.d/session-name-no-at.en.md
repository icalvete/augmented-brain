- **A task whose title has an "@" gets a session other sessions can write to.** Claude
  reads an "@" in a session's name as name@team, so no other session could message it;
  `augmented-brain session start` now writes it "(at)" in the name.
