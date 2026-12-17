// Package secretcopy keeps an encrypted copy of the values of the secrets the user
// listed (brain.SecretNames), so that a keychain lost, locked with a password nobody
// remembers, or made again on a new computer does not lose them. On 16-dec-2026 a
// keychain locked itself on a server, nobody knew its password, a new one was made and
// every secret without a copy was gone.
//
// The copy is a text file, File, beside the list of names in the configuration folder,
// and it travels with it in the backup. One line per secret:
//
//	v1 <service>/<name> <unix seconds> <salt> <nonce and ciphertext>
//
// The key comes from a passphrase the user chooses (scrypt, with the line's salt); the
// value is sealed with XChaCha20-Poly1305, with the secret's name as additional data,
// so a line cannot be moved to another name. One line per secret, not one block, so
// that two computers that each changed a secret merge as the list of names does
// (merge=union): reading keeps, for each name, the newest line that opens.
//
// The names are in clear, as they are in the list. The values never are: not on disk,
// not on a command line, not in what the assistant reads.
package secretcopy

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/scrypt"

	"github.com/icalvete/augmented-brain/internal/paths"
)

// File is the copy's name, in the configuration folder and in the backup.
const File = "secrets.enc"

// header opens the file, for whoever opens it by hand.
const header = "# augmented brain: an encrypted copy of the values of your secrets. Do not edit it.\n" +
	"# It opens only with the passphrase you chose (augmented-brain secrets copy on).\n"

// scrypt's cost: about 100 ms on a laptop, once per salt.
var (
	scryptN = 1 << 15
	scryptR = 8
	scryptP = 1
)

// Line is one secret in the copy.
type Line struct {
	Key   string    // service/name
	When  time.Time // when this value was copied
	Salt  []byte
	Box   []byte // nonce, then the sealed value
	plain []byte // the value, once opened (never written)
}

// Value is the line's value, once Open opened it.
func (l Line) Value() []byte { return l.plain }

// Parse reads the copy's lines; a line it cannot read is left out, never an error: the
// copy is a safety net, and one bad line must not hide the others.
func Parse(data []byte) []Line {
	var out []Line
	for _, raw := range strings.Split(string(data), "\n") {
		f := strings.Fields(raw)
		if len(f) != 5 || f[0] != "v1" || !strings.Contains(f[1], "/") {
			continue
		}
		secs, err1 := strconv.ParseInt(f[2], 10, 64)
		salt, err2 := base64.RawStdEncoding.DecodeString(f[3])
		box, err3 := base64.RawStdEncoding.DecodeString(f[4])
		if err1 != nil || err2 != nil || err3 != nil || len(box) < chacha20poly1305.NonceSizeX {
			continue
		}
		out = append(out, Line{Key: f[1], When: time.Unix(secs, 0).UTC(), Salt: salt, Box: box})
	}
	return out
}

// Format writes lines as the copy's text, sorted by name, then time.
func Format(lines []Line) []byte {
	sorted := append([]Line(nil), lines...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Key != sorted[j].Key {
			return sorted[i].Key < sorted[j].Key
		}
		return sorted[i].When.Before(sorted[j].When)
	})
	var b bytes.Buffer
	b.WriteString(header)
	for _, l := range sorted {
		fmt.Fprintf(&b, "v1 %s %d %s %s\n", l.Key, l.When.Unix(),
			base64.RawStdEncoding.EncodeToString(l.Salt), base64.RawStdEncoding.EncodeToString(l.Box))
	}
	return b.Bytes()
}

// Keys derives and remembers the key of each salt for one passphrase.
type Keys struct {
	pass []byte
	keys map[string][]byte
}

// NewKeys is the keys of passphrase.
func NewKeys(passphrase []byte) *Keys {
	return &Keys{pass: passphrase, keys: map[string][]byte{}}
}

func (k *Keys) of(salt []byte) ([]byte, error) {
	if key, ok := k.keys[string(salt)]; ok {
		return key, nil
	}
	key, err := scrypt.Key(k.pass, salt, scryptN, scryptR, scryptP, chacha20poly1305.KeySize)
	if err != nil {
		return nil, err
	}
	k.keys[string(salt)] = key
	return key, nil
}

// ErrPassphrase is the answer of a line that does not open with this passphrase.
var ErrPassphrase = errors.New("this passphrase does not open it")

// Open gives l with its value, or ErrPassphrase.
func (k *Keys) Open(l Line) (Line, error) {
	key, err := k.of(l.Salt)
	if err != nil {
		return l, err
	}
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return l, err
	}
	nonce, sealed := l.Box[:chacha20poly1305.NonceSizeX], l.Box[chacha20poly1305.NonceSizeX:]
	plain, err := aead.Open(nil, nonce, sealed, []byte(l.Key))
	if err != nil {
		return l, ErrPassphrase
	}
	l.plain = plain
	return l, nil
}

// Seal makes the line of key holding value, with salt (a new one when nil).
func (k *Keys) Seal(key string, value, salt []byte, when time.Time) (Line, error) {
	if salt == nil {
		salt = make([]byte, 16)
		if _, err := rand.Read(salt); err != nil {
			return Line{}, err
		}
	}
	sk, err := k.of(salt)
	if err != nil {
		return Line{}, err
	}
	aead, err := chacha20poly1305.NewX(sk)
	if err != nil {
		return Line{}, err
	}
	nonce := make([]byte, chacha20poly1305.NonceSizeX)
	if _, err := rand.Read(nonce); err != nil {
		return Line{}, err
	}
	box := aead.Seal(nonce, nonce, value, []byte(key))
	return Line{Key: key, When: when.UTC().Truncate(time.Second), Salt: salt, Box: box, plain: value}, nil
}

// Newest gives, for each name, the newest line that opens with k, with its value; and
// the names whose lines all fail to open (another passphrase, or damaged).
func (k *Keys) Newest(lines []Line) (map[string]Line, []string) {
	open := map[string]Line{}
	seen := map[string]bool{}
	for _, l := range lines {
		seen[l.Key] = true
		ol, err := k.Open(l)
		if err != nil {
			continue
		}
		if cur, ok := open[l.Key]; !ok || ol.When.After(cur.When) {
			open[l.Key] = ol
		}
	}
	var closed []string
	for key := range seen {
		if _, ok := open[key]; !ok {
			closed = append(closed, key)
		}
	}
	sort.Strings(closed)
	return open, closed
}

// Update brings the copy at path up to date with values (service/name to value): a
// secret whose newest value is the same keeps its line; a new or changed one gets a new
// line, sealed with the salt the copy already uses. Each name keeps only its newest line
// that opens; lines this passphrase cannot open are kept as they are, never dropped. It
// writes the file only when something changed, and says which names changed.
//
// seen remembers, for each name, the time of the line this computer last wrote or found
// equal to its keychain; Update keeps it current. A value that differs from a line this
// computer has not seen is not written over it: another computer wrote it, and it may be
// the newer one (a token changed there, and an old one here). Those names come back in
// differ; with mine, this keychain wins for them too.
func Update(path string, k *Keys, values map[string][]byte, seen map[string]int64, mine bool, now time.Time) (changed, differ []string, err error) {
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, nil, err
	}
	lines := Parse(data)
	newest, _ := k.Newest(lines)
	var salt []byte
	for _, l := range newest {
		salt = l.Salt
		break
	}
	keep := map[string]Line{}
	for key, l := range newest {
		keep[key] = l
	}
	for _, key := range sortedKeys(values) {
		v := values[key]
		cur, ok := newest[key]
		if ok && bytes.Equal(cur.plain, v) {
			seen[key] = cur.When.Unix()
			continue
		}
		if ok && !mine {
			if s, had := seen[key]; !had || cur.When.Unix() > s {
				differ = append(differ, key)
				continue
			}
		}
		l, err := k.Seal(key, v, salt, now)
		if err != nil {
			return nil, nil, err
		}
		salt = l.Salt
		keep[key] = l
		seen[key] = l.When.Unix()
		changed = append(changed, key)
	}
	var out []Line
	for _, l := range keep {
		out = append(out, l)
	}
	for _, l := range lines {
		if _, ok := newest[l.Key]; !ok {
			out = append(out, l) // a passphrase this computer does not have: never dropped
		}
	}
	text := Format(out)
	if len(changed) == 0 && bytes.Equal(text, data) {
		return nil, differ, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, nil, err
	}
	return changed, differ, paths.WriteAtomic(path, text, 0o600)
}

// sortedKeys is the names of m, sorted.
func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// splitKey is the service and the name of service/name.
func splitKey(key string) (string, string) {
	service, name, _ := strings.Cut(key, "/")
	return service, name
}
