package telegram

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	tgclient "github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/downloader"
	"github.com/gotd/td/tg"
)

// MaxPhotoRead is the largest photo Read brings to the assistant: the biggest size of
// the photo that fits is taken.
const MaxPhotoRead = 5 << 20

// Photo is the photo of one message, as its bytes and their type.
type Photo struct {
	MIME string `json:"mime"`
	Data []byte `json:"data"`
}

// ErrNoPhoto says the message has no photo to bring.
var ErrNoPhoto = errors.New("that message has no photo: only photos can be brought, not files, videos or voice notes")

// ReadPhotoOf brings the photo of the message with id in chat: its biggest size of
// MaxPhotoRead at most.
func ReadPhotoOf(ctx context.Context, s Secrets, chat string, id int) (Photo, error) {
	if id <= 0 {
		return Photo{}, errors.New("the message is a number from telegram_read, bigger than 0")
	}
	var out Photo
	err := with(ctx, s, func(ctx context.Context, c *tgclient.Client, api *tg.Client) error {
		p, err := resolve(ctx, api, chat)
		if err != nil {
			return err
		}
		h, err := api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{Peer: p, OffsetID: id + 1, Limit: 1})
		if err != nil {
			return err
		}
		m, ok := h.AsModified()
		if !ok {
			return errors.New("no messages came from Telegram")
		}
		var msg *tg.Message
		for _, mc := range m.GetMessages() {
			if mm, ok := mc.(*tg.Message); ok && mm.ID == id {
				msg = mm
			}
		}
		if msg == nil {
			return fmt.Errorf("there is no message %d in that chat", id)
		}
		media, ok := msg.Media.(*tg.MessageMediaPhoto)
		if !ok {
			return ErrNoPhoto
		}
		ph, ok := media.Photo.(*tg.Photo)
		if !ok {
			return ErrNoPhoto
		}
		size := biggestSize(ph.Sizes, MaxPhotoRead)
		if size == "" {
			return fmt.Errorf("the photo is bigger than the assistant can take (%d MB)", MaxPhotoRead>>20)
		}
		var buf bytes.Buffer
		w := &limitWriter{w: &buf, left: MaxPhotoRead}
		loc := &tg.InputPhotoFileLocation{ID: ph.ID, AccessHash: ph.AccessHash, FileReference: ph.FileReference, ThumbSize: size}
		if _, err := downloader.NewDownloader().Download(api, loc).Stream(ctx, w); err != nil {
			return err
		}
		out = Photo{MIME: http.DetectContentType(buf.Bytes()), Data: buf.Bytes()}
		return nil
	})
	return out, err
}

// biggestSize is the type of the biggest size of a photo, in pixels, whose bytes are
// limit at most; "" if none is.
func biggestSize(sizes []tg.PhotoSizeClass, limit int) string {
	best, area := "", -1
	for _, s := range sizes {
		var typ string
		var w, h, n int
		switch s := s.(type) {
		case *tg.PhotoSize:
			typ, w, h, n = s.Type, s.W, s.H, s.Size
		case *tg.PhotoSizeProgressive:
			if len(s.Sizes) == 0 {
				continue
			}
			typ, w, h, n = s.Type, s.W, s.H, s.Sizes[len(s.Sizes)-1]
		default:
			continue
		}
		if n > limit || w*h <= area {
			continue
		}
		best, area = typ, w*h
	}
	return best
}

// limitWriter refuses to grow past left bytes.
type limitWriter struct {
	w    io.Writer
	left int
}

func (l *limitWriter) Write(p []byte) (int, error) {
	if len(p) > l.left {
		return 0, fmt.Errorf("the photo is bigger than the assistant can take (%d MB)", MaxPhotoRead>>20)
	}
	l.left -= len(p)
	return l.w.Write(p)
}
