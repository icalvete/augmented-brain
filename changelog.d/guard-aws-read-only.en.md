- **An `aws` command that only reads production no longer asks you.** `describe-*`,
  `list-*`, `get-*`, `logs tail`, `s3 ls` and the like go through with a production
  profile; what changes something still asks, and so do the reads that hand out a secret
  or a credential (`secretsmanager get-secret-value`, `ssm get-parameter
  --with-decryption`, `ecr get-login-password`, `sts assume-role`…) and whatever the guard
  does not recognise. A session diagnosing production no longer stalls waiting for you
  to confirm every look.
