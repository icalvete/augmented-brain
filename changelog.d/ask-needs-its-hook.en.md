- **Fixed: your click on Approve was lost in a session that started before 1.7.0.** A
  session keeps the plugin it started with. After updating, such a session put a
  program's question to you with the two buttons, but had nothing to take your click,
  so the program asked again. Now a session asks with buttons only when its plugin can
  take the answer; one that started earlier sends you to the panel's Today page, as
  before, and says that restarting it (`augmented-brain session restart`) brings the
  buttons.
