package telegram

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram/message/peer"
	"github.com/gotd/td/telegram/query/dialogs"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"

	"github.com/icalvete/augmented-brain/internal/i18n"
	"github.com/icalvete/augmented-brain/internal/telegramprog"
)

// memSecrets is a keychain in memory.
type memSecrets map[string]string

func (m memSecrets) Get(name string) (string, error) {
	v, ok := m[name]
	if !ok {
		return "", ErrNotFound
	}
	return v, nil
}
func (m memSecrets) Set(name, value string) error { m[name] = value; return nil }
func (m memSecrets) Delete(name string) error     { delete(m, name); return nil }

func TestParseApp(t *testing.T) {
	good := "0123456789abcdef0123456789ABCDEF"
	app, err := ParseApp(" 12345 ", good+"\n")
	if err != nil || app.ID != 12345 || app.Hash != "0123456789abcdef0123456789abcdef" {
		t.Fatalf("ParseApp = %+v, %v", app, err)
	}
	for _, c := range [][2]string{
		{"", good}, {"abc", good}, {"-1", good}, {"1", ""}, {"1", good[:31]}, {"1", good[:31] + "g"},
	} {
		if _, err := ParseApp(c[0], c[1]); err == nil {
			t.Errorf("ParseApp(%q, %q) took it", c[0], c[1])
		}
	}
}

func TestSaveAndLoadApp(t *testing.T) {
	s := memSecrets{}
	if _, err := LoadApp(s); !errors.Is(err, ErrNotFound) {
		t.Fatalf("empty keychain: %v", err)
	}
	if _, err := SaveApp(s, "x", "y"); err == nil || len(s) != 0 {
		t.Fatalf("a bad application was saved: %v %v", err, s)
	}
	if _, err := SaveApp(s, "42", "0123456789abcdef0123456789abcdef"); err != nil {
		t.Fatal(err)
	}
	app, err := LoadApp(s)
	if err != nil || app.ID != 42 {
		t.Fatalf("LoadApp = %+v, %v", app, err)
	}
}

// The session goes to the keychain as base64, and a missing one is gotd's ErrNotFound.
func TestKeychainStorage(t *testing.T) {
	s := memSecrets{}
	k := keychainStorage{s}
	ctx := context.Background()
	if _, err := k.LoadSession(ctx); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("no session: %v", err)
	}
	data := []byte{0, 1, 2, 255, '\n'}
	if err := k.StoreSession(ctx, data); err != nil {
		t.Fatal(err)
	}
	if v := s[NameSession]; v != "AAEC/wo=" {
		t.Fatalf("stored %q", v)
	}
	got, err := k.LoadSession(ctx)
	if err != nil || string(got) != string(data) {
		t.Fatalf("LoadSession = %v, %v", got, err)
	}
}

// Without the application or the session, nothing tries to reach Telegram.
func TestNotConnected(t *testing.T) {
	ctx := context.Background()
	s := memSecrets{}
	if _, err := Status(ctx, s); !errors.Is(err, ErrNotConnected) {
		t.Fatalf("no application: %v", err)
	}
	if _, err := SaveApp(s, "42", "0123456789abcdef0123456789abcdef"); err != nil {
		t.Fatal(err)
	}
	if _, err := Chats(ctx, s, "", 5); !errors.Is(err, ErrNotConnected) {
		t.Fatalf("no session: %v", err)
	}
	if _, err := Send(ctx, s, Saved, "hi"); !errors.Is(err, ErrNotConnected) {
		t.Fatalf("no session: %v", err)
	}
	// Logging out without a session still clears what is there, and forget takes the
	// application too.
	s[NameSession] = ""
	if err := Logout(ctx, s, true); err != nil {
		t.Fatal(err)
	}
	if len(s) != 0 {
		t.Fatalf("left %v", s)
	}
}

func TestSendRefusesBeforeConnecting(t *testing.T) {
	s := memSecrets{}
	if _, err := Send(context.Background(), s, Saved, "  "); err == nil {
		t.Fatal("an empty message was taken")
	}
	long := make([]rune, MaxText+1)
	for i := range long {
		long[i] = 'a'
	}
	if _, err := Send(context.Background(), s, Saved, string(long)); err == nil {
		t.Fatal("a message too long was taken")
	}
}

func TestEditRefusesBeforeConnecting(t *testing.T) {
	s := memSecrets{}
	if err := Edit(context.Background(), s, Saved, 0, "hola"); err == nil {
		t.Fatal("no message number was taken")
	}
	if err := Edit(context.Background(), s, Saved, 3, " \n "); err == nil {
		t.Fatal("an empty text was taken")
	}
	if err := Edit(context.Background(), s, Saved, 3, strings.Repeat("a", MaxText+1)); err == nil {
		t.Fatal("a text too long was taken")
	}
	if err := Edit(context.Background(), s, Saved, 3, "hola"); !errors.Is(err, ErrNotConnected) {
		t.Fatalf("not connected: %v", err)
	}
}

func TestChatOfAndMatch(t *testing.T) {
	ent := peer.NewEntities(
		map[int64]*tg.User{
			7: {ID: 7, FirstName: "Lucía", LastName: "Pérez", Username: "lucia_p"},
			8: {ID: 8, FirstName: "Bot", Bot: true},
			9: {ID: 9, FirstName: "Me", Self: true},
		},
		map[int64]*tg.Chat{3: {ID: 3, Title: "Family"}},
		map[int64]*tg.Channel{4: {ID: 4, Title: "Club news", Username: "clubnews"}, 5: {ID: 5, Title: "Team", Megagroup: true}},
	)
	cases := []struct {
		peer tg.InputPeerClass
		want Chat
	}{
		{&tg.InputPeerUser{UserID: 7}, Chat{ID: "user:7", Title: "Lucía Pérez", Username: "lucia_p", Kind: "user", Unread: 2}},
		{&tg.InputPeerUser{UserID: 8}, Chat{ID: "user:8", Title: "Bot", Kind: "bot", Unread: 2}},
		{&tg.InputPeerUser{UserID: 9}, Chat{ID: Saved, Title: "Saved Messages", Kind: "saved", Unread: 2}},
		{&tg.InputPeerChat{ChatID: 3}, Chat{ID: "group:3", Title: "Family", Kind: "group", Unread: 2}},
		{&tg.InputPeerChannel{ChannelID: 4}, Chat{ID: "channel:4", Title: "Club news", Username: "clubnews", Kind: "channel", Unread: 2}},
		{&tg.InputPeerChannel{ChannelID: 5}, Chat{ID: "channel:5", Title: "Team", Kind: "group", Unread: 2}},
	}
	for _, c := range cases {
		got, ok := chatOf(dialogs.Elem{Peer: c.peer, Entities: ent, Dialog: &tg.Dialog{UnreadCount: 2}})
		if !ok || got != c.want {
			t.Errorf("chatOf(%T) = %+v, %v; want %+v", c.peer, got, ok, c.want)
		}
	}
	if _, ok := chatOf(dialogs.Elem{Peer: &tg.InputPeerUser{UserID: 99}, Entities: ent}); ok {
		t.Error("a user Telegram did not describe was taken")
	}
	lucia := cases[0].want
	for q, want := range map[string]bool{"": true, "lucía": true, "LUCÍA pérez": true, "@lucia_p": true, "lucía gómez": false} {
		if match(lucia, q) != want {
			t.Errorf("match(%q) != %v", q, want)
		}
	}
}

func TestTextOfAndSentID(t *testing.T) {
	if got := textOf(&tg.Message{Message: "hola"}); got != "hola" {
		t.Errorf("text: %q", got)
	}
	if got := textOf(&tg.Message{Media: &tg.MessageMediaPhoto{}}); got != "[Photo]" {
		t.Errorf("photo: %q", got)
	}
	if got := textOf(&tg.Message{Message: "look", Media: &tg.MessageMediaDocument{}}); got != "[Document] look" {
		t.Errorf("document: %q", got)
	}
	if id := sentID(&tg.UpdateShortSentMessage{ID: 5}); id != 5 {
		t.Errorf("short: %d", id)
	}
	if id := sentID(&tg.Updates{Updates: []tg.UpdateClass{&tg.UpdateMessageID{ID: 6}}}); id != 6 {
		t.Errorf("updates: %d", id)
	}
}

func TestExplain(t *testing.T) {
	if explain(nil) != nil {
		t.Fatal("nil")
	}
	if err := explain(tgerr.New(401, "AUTH_KEY_UNREGISTERED")); !errors.Is(err, ErrNotConnected) {
		t.Errorf("revoked session: %v", err)
	}
	if err := explain(tgerr.New(420, "FLOOD_WAIT_30")); err == nil || err.Error() != "too many requests: Telegram asks to wait 30s before trying again" {
		t.Errorf("flood: %v", err)
	}
	if err := explain(tgerr.New(403, "MESSAGE_AUTHOR_REQUIRED")); err == nil || !strings.Contains(err.Error(), "only your own messages") {
		t.Errorf("someone else's message: %v", err)
	}
}

// The client's wrapping comes off an error already written for a person.
func TestUnwrapped(t *testing.T) {
	inner := explain(tgerr.New(400, "MESSAGE_NOT_MODIFIED"))
	if got := unwrapped(fmt.Errorf("callback: %w", inner)); got.Error() != inner.Error() {
		t.Errorf("wrapped: %q", got)
	}
	plain := errors.New("callback: something else")
	if got := unwrapped(plain); got != plain {
		t.Errorf("plain: %q", got)
	}
}

func TestMessageOfReplyTo(t *testing.T) {
	users := map[int64]*tg.User{7: {ID: 7, FirstName: "Lucía"}}
	msg := &tg.Message{ID: 12, Message: "vale", FromID: &tg.PeerUser{UserID: 7}, PeerID: &tg.PeerUser{UserID: 7}}
	msg.SetReplyTo(&tg.MessageReplyHeader{ReplyToMsgID: 9})
	m := messageOf(msg, users, nil)
	if m.ID != 12 || m.ReplyTo != 9 || m.From != "Lucía" || m.Out || m.Text != "vale" {
		t.Fatalf("got %+v", m)
	}
	plain := messageOf(&tg.Message{ID: 13, Message: "hola", PeerID: &tg.PeerUser{UserID: 7}}, users, nil)
	if plain.ReplyTo != 0 {
		t.Fatalf("a message that answers none: %+v", plain)
	}
}

// telegramprog names the session in the keychain without importing this package: the
// names must be the same.
func TestKeychainNamesMatchTelegramprog(t *testing.T) {
	if telegramprog.KeychainService != Service || telegramprog.KeychainSession != NameSession {
		t.Errorf("telegramprog has %s/%s, this package %s/%s",
			telegramprog.KeychainService, telegramprog.KeychainSession, Service, NameSession)
	}
}

// The errors a person reads come out in their language, and stay in English for the
// assistant and the logs.
func TestErrorsSpeakSpanish(t *testing.T) {
	_, idErr := ParseApp("abc", "0123456789abcdef0123456789abcdef")
	_, hashErr := ParseApp("123", "short")
	for _, err := range []error{ErrBusy, ErrNotConnected, ErrNoKeychain, idErr, hashErr,
		explain(tgerr.New(400, "PASSWORD_HASH_INVALID")), explain(tgerr.New(400, "API_ID_INVALID")),
		explain(tgerr.New(403, "MESSAGE_AUTHOR_REQUIRED")), explain(tgerr.New(400, "MESSAGE_EDIT_TIME_EXPIRED")),
		explain(tgerr.New(400, "MESSAGE_NOT_MODIFIED")), explain(tgerr.New(400, "MESSAGE_ID_INVALID")),
		explain(tgerr.New(400, "MEDIA_CAPTION_TOO_LONG"))} {
		en, es := err.Error(), i18n.Message("es", err)
		if en == es || es == "" || i18n.Message("en", err) != en {
			t.Errorf("%q in Spanish: %q", en, es)
		}
	}
}

// A photo is a file of Telegram's size whose content is an image it shows as a photo,
// and it is checked before connecting.
func TestReadPhoto(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, data []byte) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 64)...)
	if _, err := ReadPhoto(write("a.png", png)); err != nil {
		t.Errorf("png: %v", err)
	}
	if _, err := ReadPhoto(write("notes.png", []byte("not an image at all"))); err == nil {
		t.Error("text named .png was taken")
	}
	if _, err := ReadPhoto(dir); err == nil {
		t.Error("a folder was taken")
	}
	if _, err := ReadPhoto(filepath.Join(dir, "missing.png")); err == nil {
		t.Error("a missing file was taken")
	}
	big := write("big.png", png)
	if err := os.Truncate(big, MaxPhoto+1); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadPhoto(big); err == nil {
		t.Error("an image too big was taken")
	}

	s := memSecrets{}
	long := strings.Repeat("a", MaxCaption+1)
	if _, err := SendPhoto(context.Background(), s, Saved, write("b.png", png), long); err == nil {
		t.Error("a caption too long was taken")
	}
	if _, err := SaveApp(s, "42", "0123456789abcdef0123456789abcdef"); err != nil {
		t.Fatal(err)
	}
	if _, err := SendPhoto(context.Background(), s, Saved, write("c.png", png), ""); !errors.Is(err, ErrNotConnected) {
		t.Errorf("no session: %v", err)
	}
}

// The photo brought is the biggest that fits, and a message number is checked before
// connecting.
func TestBiggestSize(t *testing.T) {
	sizes := []tg.PhotoSizeClass{
		&tg.PhotoStrippedSize{Type: "i"},
		&tg.PhotoSize{Type: "m", W: 320, H: 240, Size: 20_000},
		&tg.PhotoSizeProgressive{Type: "y", W: 1280, H: 960, Sizes: []int{10_000, 90_000, 200_000}},
		&tg.PhotoSize{Type: "w", W: 2560, H: 1920, Size: 9 << 20},
	}
	if got := biggestSize(sizes, MaxPhotoRead); got != "y" {
		t.Errorf("biggest that fits = %q, want y", got)
	}
	if got := biggestSize(sizes, 10<<20); got != "w" {
		t.Errorf("biggest = %q, want w", got)
	}
	if got := biggestSize(sizes[:1], MaxPhotoRead); got != "" {
		t.Errorf("only stripped = %q", got)
	}
	if _, err := ReadPhotoOf(context.Background(), memSecrets{}, Saved, 0); err == nil {
		t.Error("message 0 was taken")
	}
}

// A document is an image Read brings only when it is a gif, an animation or a still
// image Telegram shows; any other file or video is not.
func TestDocKind(t *testing.T) {
	cases := []struct {
		doc  *tg.Document
		want string
	}{
		{&tg.Document{MimeType: "image/gif"}, "gif"},
		{&tg.Document{MimeType: "video/mp4", Attributes: []tg.DocumentAttributeClass{&tg.DocumentAttributeAnimated{}, &tg.DocumentAttributeVideo{}}}, "animation"},
		{&tg.Document{MimeType: "video/mp4", Attributes: []tg.DocumentAttributeClass{&tg.DocumentAttributeVideo{}}}, ""},
		{&tg.Document{MimeType: "image/png"}, "image"},
		{&tg.Document{MimeType: "application/pdf"}, ""},
	}
	for _, c := range cases {
		if got := docKind(c.doc); got != c.want {
			t.Errorf("docKind(%s) = %q, want %q", c.doc.MimeType, got, c.want)
		}
	}
}

// The frames are spread from the first to the last, and a short gif gives all.
func TestSpreadAndFrameTimes(t *testing.T) {
	if got := spread(10, 4); len(got) != 4 || !got[0] || !got[3] || !got[6] || !got[9] {
		t.Errorf("spread(10, 4) = %v", got)
	}
	if got := spread(2, 4); len(got) != 2 {
		t.Errorf("spread(2, 4) = %v", got)
	}
	if got := frameTimes(8, 4); got[0] != 1 || got[3] != 7 {
		t.Errorf("frameTimes(8, 4) = %v", got)
	}
	if got := frameTimes(0, 4); got[0] != 0.5 {
		t.Errorf("frameTimes(0, 4) = %v", got)
	}
}

// testGif is a gif of n frames of 4x4: frame i paints only pixel (i, 0), so each frame
// shows the pixels of those before it.
func testGif(t *testing.T, n int) []byte {
	t.Helper()
	pal := color.Palette{color.Transparent, color.RGBA{255, 0, 0, 255}}
	g := &gif.GIF{Config: image.Config{Width: 4, Height: 4, ColorModel: pal}}
	for i := range n {
		img := image.NewPaletted(image.Rect(i, 0, i+1, 1), pal)
		img.SetColorIndex(i, 0, 1)
		g.Image = append(g.Image, img)
		g.Delay = append(g.Delay, 10)
		g.Disposal = append(g.Disposal, gif.DisposalNone)
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// The frames of a gif come as PNG, drawn one over another.
func TestGifFrames(t *testing.T) {
	frames, err := gifFrames(testGif(t, 4), 4)
	if err != nil || len(frames) != 4 {
		t.Fatalf("gifFrames = %d frames, %v", len(frames), err)
	}
	last, err := png.Decode(bytes.NewReader(frames[3].Data))
	if err != nil {
		t.Fatal(err)
	}
	for x := range 4 {
		if _, _, _, a := last.At(x, 0).RGBA(); a == 0 {
			t.Errorf("the last frame lost pixel (%d, 0) of an earlier one", x)
		}
	}
	if _, err := gifFrames([]byte("not a gif"), 4); err == nil {
		t.Error("a file that is not a gif gave frames")
	}
}

// With ffmpeg, an animation gives its frames as PNG no wider than frameWidth.
func TestAnimationFrames(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg is not installed")
	}
	dir := t.TempDir()
	video := filepath.Join(dir, "a.mp4")
	gen := exec.Command("ffmpeg", "-nostdin", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc=size=1280x720:rate=10:duration=2",
		"-pix_fmt", "yuv420p", "-an", video)
	if out, err := gen.CombinedOutput(); err != nil {
		t.Skipf("ffmpeg could not make a test video: %v %s", err, out)
	}
	data, err := os.ReadFile(video)
	if err != nil {
		t.Fatal(err)
	}
	frames, err := animationFrames(context.Background(), data, 2, 4)
	if err != nil || len(frames) != 4 {
		t.Fatalf("animationFrames = %d frames, %v", len(frames), err)
	}
	img, err := png.Decode(bytes.NewReader(frames[0].Data))
	if err != nil {
		t.Fatal(err)
	}
	if w := img.Bounds().Dx(); w != frameWidth {
		t.Errorf("frame width %d, want %d", w, frameWidth)
	}
}
