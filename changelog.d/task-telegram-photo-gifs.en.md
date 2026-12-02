- **`telegram_photo` also brings gifs and images sent as files.** It used to refuse
  anything but a photo, so a gif or a meme that came as `[Document]` could not be seen.
  Now a gif comes as four frames spread over it (taken with ffmpeg when Telegram keeps
  it as a silent video; without ffmpeg, its thumbnail), and a JPEG, PNG or WebP sent as a
  file comes as it is.
