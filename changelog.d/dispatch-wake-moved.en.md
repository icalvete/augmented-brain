- **The dispatch wakes a task's session that was restarted, instead of stopping it.**
  A session restarted (after an update, say) goes on in a conversation of its own;
  woken, it came back under a new id, the dispatch took it for a copy and the task was
  left with no session. Now it is kept, as the task's session.
- **What you wrote is not news.** A Jira issue whose last change is yours, or your
  assistant's in your name, no longer comes back to you as something that came in.
- **`augmented-brain dispatch status` says "at all hours"** when the dispatch runs all
  day, instead of "from 0 to 0 h".
