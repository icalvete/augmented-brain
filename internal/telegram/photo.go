package telegram

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/gif"
	"image/png"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	tgclient "github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/downloader"
	"github.com/gotd/td/tg"

	"github.com/icalvete/augmented-brain/internal/runlimit"
)

// MaxPhotoRead is the largest image Read brings to the assistant: the biggest size of
// the photo that fits is taken, and the frames of a gif or an animation add up to it at
// most.
const MaxPhotoRead = 5 << 20

// MaxAnimationRead is the largest gif, animation or image sent as a file that is
// downloaded to take its frames from.
const MaxAnimationRead = 20 << 20

// Frames is how many frames of a gif or an animation come, spread over its length.
const Frames = 4

// frameWidth is the widest a frame taken by ffmpeg comes, in pixels: enough to see it,
// small enough for four of them.
const frameWidth = 640

// Photo is the photo of one message, as its bytes and their type. For a gif or an
// animation, Data is its first frame and Frames has them all, in order; Note says what
// came.
type Photo struct {
	MIME   string  `json:"mime"`
	Data   []byte  `json:"data"`
	Frames []Frame `json:"frames,omitempty"`
	Note   string  `json:"note,omitempty"`
}

// Frame is one image of a gif or an animation.
type Frame struct {
	MIME string `json:"mime"`
	Data []byte `json:"data"`
}

// ErrNoPhoto says the message has no image to bring.
var ErrNoPhoto = errors.New("that message has no image: only photos, gifs and images sent as files can be brought, not other files, videos or voice notes")

// stillTypes are the images sent as files that come as they are.
var stillTypes = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}

// ReadPhotoOf brings the image of the message with id in chat: the biggest size of a
// photo of MaxPhotoRead at most, an image sent as a file, or Frames frames of a gif or
// an animation (Telegram keeps most gifs as silent MP4 animations; their frames are
// taken with ffmpeg, and without it the animation's thumbnail comes).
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
		switch media := msg.Media.(type) {
		case *tg.MessageMediaPhoto:
			ph, ok := media.Photo.(*tg.Photo)
			if !ok {
				return ErrNoPhoto
			}
			out, err = readPhoto(ctx, api, ph)
			return err
		case *tg.MessageMediaDocument:
			doc, ok := media.Document.(*tg.Document)
			if !ok {
				return ErrNoPhoto
			}
			out, err = readDocument(ctx, api, doc)
			return err
		}
		return ErrNoPhoto
	})
	return out, err
}

// readPhoto brings the biggest size of a photo of MaxPhotoRead at most.
func readPhoto(ctx context.Context, api *tg.Client, ph *tg.Photo) (Photo, error) {
	size := biggestSize(ph.Sizes, MaxPhotoRead)
	if size == "" {
		return Photo{}, tooBig(MaxPhotoRead)
	}
	loc := &tg.InputPhotoFileLocation{ID: ph.ID, AccessHash: ph.AccessHash, FileReference: ph.FileReference, ThumbSize: size}
	data, err := download(ctx, api, loc, MaxPhotoRead)
	if err != nil {
		return Photo{}, err
	}
	return Photo{MIME: http.DetectContentType(data), Data: data}, nil
}

// docKind is what a document is, for Read: a still image, a gif, an animation, or
// none of them ("").
func docKind(doc *tg.Document) string {
	animated, video := false, false
	for _, a := range doc.Attributes {
		switch a.(type) {
		case *tg.DocumentAttributeAnimated:
			animated = true
		case *tg.DocumentAttributeVideo:
			video = true
		}
	}
	switch {
	case doc.MimeType == "image/gif":
		return "gif"
	case animated && (video || doc.MimeType == "video/mp4"):
		return "animation"
	case stillTypes[doc.MimeType]:
		return "image"
	}
	return ""
}

// readDocument brings an image sent as a file, or the frames of a gif or an animation.
func readDocument(ctx context.Context, api *tg.Client, doc *tg.Document) (Photo, error) {
	kind := docKind(doc)
	if kind == "" {
		return Photo{}, ErrNoPhoto
	}
	if doc.Size > MaxAnimationRead {
		if kind == "animation" {
			return thumbOf(ctx, api, doc, "the animation is too big to take its frames from")
		}
		return Photo{}, tooBig(MaxAnimationRead)
	}
	if kind == "animation" {
		if _, err := exec.LookPath("ffmpeg"); err != nil {
			return thumbOf(ctx, api, doc, "ffmpeg is not installed, so its frames could not be taken")
		}
	}
	loc := &tg.InputDocumentFileLocation{ID: doc.ID, AccessHash: doc.AccessHash, FileReference: doc.FileReference}
	data, err := download(ctx, api, loc, MaxAnimationRead)
	if err != nil {
		return Photo{}, err
	}
	switch kind {
	case "image":
		if len(data) > MaxPhotoRead {
			return Photo{}, tooBig(MaxPhotoRead)
		}
		mime := http.DetectContentType(data)
		if !stillTypes[mime] {
			return Photo{}, ErrNoPhoto
		}
		return Photo{MIME: mime, Data: data}, nil
	case "gif":
		frames, err := gifFrames(data, Frames)
		if err != nil {
			return Photo{}, err
		}
		return withFrames(frames, fmt.Sprintf("%d frames of a gif, spread over its length", len(frames)))
	}
	frames, err := animationFrames(ctx, data, duration(doc), Frames)
	if err != nil {
		return Photo{}, err
	}
	return withFrames(frames, fmt.Sprintf("%d frames of an animation (a gif Telegram keeps as a silent video), spread over its length", len(frames)))
}

// withFrames is the Photo of frames, if they fit in MaxPhotoRead together.
func withFrames(frames []Frame, note string) (Photo, error) {
	if len(frames) == 0 {
		return Photo{}, errors.New("no frame could be taken from it")
	}
	total := 0
	for _, f := range frames {
		total += len(f.Data)
	}
	if total > MaxPhotoRead {
		return Photo{}, tooBig(MaxPhotoRead)
	}
	return Photo{MIME: frames[0].MIME, Data: frames[0].Data, Frames: frames, Note: note}, nil
}

// thumbOf brings the thumbnail of a document, when its frames cannot be taken: why
// says why, in the note.
func thumbOf(ctx context.Context, api *tg.Client, doc *tg.Document, why string) (Photo, error) {
	size := biggestSize(doc.Thumbs, MaxPhotoRead)
	if size == "" {
		return Photo{}, fmt.Errorf("%s, and it has no thumbnail", why)
	}
	loc := &tg.InputDocumentFileLocation{ID: doc.ID, AccessHash: doc.AccessHash, FileReference: doc.FileReference, ThumbSize: size}
	data, err := download(ctx, api, loc, MaxPhotoRead)
	if err != nil {
		return Photo{}, err
	}
	return Photo{MIME: http.DetectContentType(data), Data: data, Note: "only the thumbnail of an animation: " + why}, nil
}

// duration is the length of a video document, in seconds; 0 if it does not say.
func duration(doc *tg.Document) float64 {
	for _, a := range doc.Attributes {
		if v, ok := a.(*tg.DocumentAttributeVideo); ok {
			return v.Duration
		}
	}
	return 0
}

// download brings the file at loc, of limit bytes at most.
func download(ctx context.Context, api *tg.Client, loc tg.InputFileLocationClass, limit int) ([]byte, error) {
	var buf bytes.Buffer
	w := &limitWriter{w: &buf, left: limit}
	if _, err := downloader.NewDownloader().Download(api, loc).Stream(ctx, w); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// gifFrames decodes a gif and takes n of its frames, spread over it, as PNG. Each
// frame of a gif draws only what changes, so they are drawn one over another.
func gifFrames(data []byte, n int) ([]Frame, error) {
	g, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("the gif could not be read: %w", err)
	}
	if len(g.Image) == 0 {
		return nil, errors.New("the gif has no frames")
	}
	bounds := image.Rect(0, 0, g.Config.Width, g.Config.Height)
	if bounds.Empty() {
		bounds = g.Image[0].Bounds()
	}
	want := spread(len(g.Image), n)
	canvas := image.NewRGBA(bounds)
	var frames []Frame
	for i, img := range g.Image {
		var before *image.RGBA
		disposal := byte(0)
		if i < len(g.Disposal) {
			disposal = g.Disposal[i]
		}
		if disposal == gif.DisposalPrevious {
			before = image.NewRGBA(bounds)
			draw.Draw(before, bounds, canvas, bounds.Min, draw.Src)
		}
		draw.Draw(canvas, img.Bounds(), img, img.Bounds().Min, draw.Over)
		if want[i] {
			var out bytes.Buffer
			if err := png.Encode(&out, canvas); err != nil {
				return nil, err
			}
			frames = append(frames, Frame{MIME: "image/png", Data: out.Bytes()})
		}
		switch disposal {
		case gif.DisposalBackground:
			draw.Draw(canvas, img.Bounds(), image.Transparent, image.Point{}, draw.Src)
		case gif.DisposalPrevious:
			canvas = before
		}
	}
	return frames, nil
}

// spread marks n of total frames, spread evenly from the first to the last.
func spread(total, n int) map[int]bool {
	want := map[int]bool{}
	if total <= n {
		for i := range total {
			want[i] = true
		}
		return want
	}
	for k := range n {
		want[k*(total-1)/(n-1)] = true
	}
	return want
}

// animationFrames takes n frames of a video spread over its length, with ffmpeg, as
// PNG no wider than frameWidth. Without its length, it takes n frames from the start,
// a second apart at most.
func animationFrames(ctx context.Context, data []byte, length float64, n int) ([]Frame, error) {
	dir, err := os.MkdirTemp("", "ab-telegram-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	video := filepath.Join(dir, "animation.mp4")
	if err := os.WriteFile(video, data, 0o600); err != nil {
		return nil, err
	}
	var frames []Frame
	for _, at := range frameTimes(length, n) {
		png, err := ffmpegFrame(ctx, video, at)
		if err != nil {
			return nil, err
		}
		if len(png) > 0 {
			frames = append(frames, Frame{MIME: "image/png", Data: png})
		}
	}
	return frames, nil
}

// frameTimes are the moments, in seconds, of n frames spread over length: the middle
// of each of n equal parts.
func frameTimes(length float64, n int) []float64 {
	if length <= 0 {
		length = float64(n)
	}
	times := make([]float64, n)
	for i := range n {
		times[i] = length * (float64(i) + 0.5) / float64(n)
	}
	return times
}

// ffmpegFrame is the frame of video at the moment at, as PNG; empty past its end.
func ffmpegFrame(ctx context.Context, video string, at float64) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	scale := fmt.Sprintf("scale='min(%d,iw)':-2", frameWidth)
	cmd := runlimit.Command(ctx, "ffmpeg", "-nostdin", "-loglevel", "error",
		"-ss", strconv.FormatFloat(at, 'f', 3, 64), "-i", video,
		"-frames:v", "1", "-vf", scale, "-f", "image2", "-c:v", "png", "pipe:1")
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ffmpeg could not take a frame: %v %s", err, bytes.TrimSpace(stderr.Bytes()))
	}
	return out.Bytes(), nil
}

// tooBig says an image is bigger than limit.
func tooBig(limit int) error {
	return fmt.Errorf("the image is bigger than the assistant can take (%d MB)", limit>>20)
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
	max  int
}

func (l *limitWriter) Write(p []byte) (int, error) {
	if l.max == 0 {
		l.max = l.left
	}
	if len(p) > l.left {
		return 0, tooBig(l.max)
	}
	l.left -= len(p)
	return l.w.Write(p)
}
