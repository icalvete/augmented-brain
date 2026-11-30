- **After an update, the sessions of remote access no longer end up with augmented
  brain disconnected.** `update` stopped the old server of a `claude remote-control`
  session counting on Claude to start the new one, and it does not. Now that session
  keeps the old one, which still works, and `update` names it with the command that
  restarts it with the same conversation.
