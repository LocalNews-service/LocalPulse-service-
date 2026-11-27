package push

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/localpulse/service/internal/config"
	"golang.org/x/crypto/hkdf"
)

// hkdfExpand derives one key of length bytes from a pseudo-random key.
func hkdfExpand(prk, info []byte, length int) ([]byte, error) {
	out := make([]byte, length)
	if _, err := io.ReadFull(hkdf.Expand(sha256.New, prk, info), out); err != nil {
		return nil, err
	}
	return out, nil
}

const (
	recordSize = 4096
	ttlSeconds = 86_400
)

// Message is one notification the browser shows.
type Message struct {
	Title string
	Body  string
	URL   string
	Tag   string
}

// Sender delivers Web Push notifications. Without VAPID keys the sender is
// inert: the app keeps working and the panel reports that push is off.
type Sender interface {
	Enabled() bool
	Name() string
	Send(ctx context.Context, subscription Subscription, message Message) error
}

type Subscription struct {
	Endpoint string
	P256DH   string
	Auth     string
}

type webPushSender struct {
	client   *http.Client
	endpoint string
	subject  string
	keys     *vapidKeys
}

func New(cfg config.Config) Sender {
	if cfg.PushPublicKey == "" || cfg.PushPrivateKey == "" {
		return disabledSender{}
	}
	keys, err := newVapidKeys(cfg.PushPublicKey, cfg.PushPrivateKey, cfg.PushSubject)
	if err != nil {
		return disabledSender{}
	}
	return &webPushSender{
		client:  &http.Client{Timeout: 10 * time.Second},
		endpoint: "https://fcm.googleapis.com/fcm/send",
		subject: cfg.PushSubject,
		keys:    keys,
	}
}

func (s *webPushSender) Enabled() bool { return true }

func (s *webPushSender) Name() string { return "webpush" }

func (s *webPushSender) Send(ctx context.Context, subscription Subscription, message Message) error {
	payload, err := encodePayload(message)
	if err != nil {
		return err
	}

	body, err := encrypt(payload, subscription.P256DH, subscription.Auth)
	if err != nil {
		return err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, subscription.Endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}

	request.Header.Set("Content-Type", "application/octet-stream")
	request.Header.Set("Content-Encoding", "aes128gcm")
	request.Header.Set("TTL", fmt.Sprint(ttlSeconds))
	request.Header.Set("Urgency", "normal")
	if err := s.keys.sign(request); err != nil {
		return err
	}

	response, err := s.client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusGone || response.StatusCode == http.StatusNotFound {
		return ErrGone
	}
	if response.StatusCode >= 300 {
		return fmt.Errorf("webpush: status %d", response.StatusCode)
	}
	return nil
}

// ErrGone marks a subscription the push service has dropped.
var ErrGone = errors.New("push subscription gone")

type disabledSender struct{}

func (disabledSender) Enabled() bool { return false }
func (disabledSender) Name() string  { return "disabled" }
func (disabledSender) Send(context.Context, Subscription, Message) error {
	return errors.New("webpush: brak kluczy VAPID")
}

func encodePayload(message Message) ([]byte, error) {
	url := strings.ReplaceAll(message.URL, `"`, "")
	tag := strings.ReplaceAll(message.Tag, `"`, "")
	return []byte(fmt.Sprintf(`{"title":%q,"body":%q,"url":%q,"tag":%q}`,
		message.Title, message.Body, url, tag)), nil
}

// encrypt implements RFC 8291 (aes128gcm) for one subscription.
func encrypt(payload []byte, p256dh, authSecret string) ([]byte, error) {
	userKey, err := base64.RawURLEncoding.DecodeString(p256dh)
	if err != nil {
		return nil, err
	}
	auth, err := base64.RawURLEncoding.DecodeString(authSecret)
	if err != nil {
		return nil, err
	}

	remote, err := ecdh.P256().NewPublicKey(userKey)
	if err != nil {
		return nil, err
	}

	local, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}

	shared, err := local.ECDH(remote)
	if err != nil {
		return nil, err
	}

	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}

	prk := hkdf.Extract(sha256.New, shared, auth)
	keyInfo := append([]byte("WebPush: info\x00"), userKey...)
	keyInfo = append(keyInfo, local.PublicKey().Bytes()...)
	keyMaterial, err := hkdfExpand(prk, keyInfo, 32)
	if err != nil {
		return nil, err
	}

	prkKey := hkdf.Extract(sha256.New, keyMaterial, salt)
	contentKey, err := hkdfExpand(prkKey, []byte("Content-Encoding: aes128gcm\x00"), 16)
	if err != nil {
		return nil, err
	}
	nonce, err := hkdfExpand(prkKey, []byte("Content-Encoding: nonce\x00"), 12)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(contentKey)
	if err != nil {
		return nil, err
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	padded := append(append([]byte{}, payload...), 0x02)
	encrypted := make([]byte, len(padded))
	aead.Seal(encrypted[:0], nonce, padded, nil)

	header := make([]byte, 0, 16+4+1+65)
	header = append(header, salt...)
	header = binary.BigEndian.AppendUint32(header, recordSize)
	header = append(header, byte(len(local.PublicKey().Bytes())))
	header = append(header, local.PublicKey().Bytes()...)

	return append(header, encrypted...), nil
}
