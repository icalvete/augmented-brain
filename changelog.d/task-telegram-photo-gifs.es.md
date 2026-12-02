- **`telegram_photo` trae también gifs e imágenes mandadas como fichero.** Antes solo
  aceptaba fotos, así que un gif o un meme que llegaba como `[Document]` no se podía ver.
  Ahora un gif llega como cuatro fotogramas repartidos por él (sacados con ffmpeg cuando
  Telegram lo guarda como vídeo sin sonido; sin ffmpeg, su miniatura), y un JPEG, PNG o
  WebP mandado como fichero llega tal cual.
