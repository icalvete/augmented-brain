- **Un comando `aws` que solo lee producción ya no te pregunta.** `describe-*`,
  `list-*`, `get-*`, `logs tail`, `s3 ls` y similares pasan con un perfil de producción;
  lo que cambia algo sigue preguntando, y también las lecturas que sacan un secreto o una
  credencial (`secretsmanager get-secret-value`, `ssm get-parameter --with-decryption`,
  `ecr get-login-password`, `sts assume-role`…) y lo que el guardia no reconoce. Una
  sesión que diagnostica producción ya no se queda parada esperando que confirmes cada
  consulta.
