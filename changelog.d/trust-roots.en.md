- **A task's session opens in a new repository without opening Claude there by hand.**
  Claude asks once per repository whether to trust it, and trusting a folder above is not
  enough, so every new repository or worktree used to stop `session start` until you ran
  `claude` there yourself. Add a folder of yours (`~/projects`, say) to the new trust
  roots on the panel's Guard page, and under it `session start` accepts the question for
  you and says so. Elsewhere, nothing changes. The guard now also asks before the
  assistant writes `~/.claude.json`, where Claude keeps that answer.
