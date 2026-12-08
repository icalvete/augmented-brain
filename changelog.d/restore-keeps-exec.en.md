- **Restoring notes keeps their scripts runnable.** A restore, and `check`, closed the
  notes to others by making every file 0600, which took away a script's execute bit;
  the next backup then saved that as a change. Scripts now become 0700.
