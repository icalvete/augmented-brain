- **For a worktree Claude does not trust yet, `session start` names its main repository.**
  Claude keeps the answer to its trust question there, so saying yes once covers every
  worktree of the repository, the ones to come too. The guard also asks before the
  assistant writes `~/.claude.json`, where Claude keeps those answers: the assistant
  cannot trust a repository for you.
