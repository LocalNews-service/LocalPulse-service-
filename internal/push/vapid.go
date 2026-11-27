package push

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"strings"
	"time"
)

const tokenLifetime = 12 * time.Hour

// vapidKeys signs the request so the push service knows which site sent it.
type vapidKeys struct {
	private    *ecdsa.PrivateKey
	publicKey  string
	subject    string
	tokenCache string
	tokenUntil time.Time
}

func newVapidKeys(publicKey, privateKey, subject string) (*vapidKeys, error) {
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(privateKey))
	if err != nil {
		return nil, err
	}
	if len(raw) != 32 {
		return nil, errors.New("vapid: klucz prywatny musi mieć 32 bajty")
	}

	curve := elliptic.P256()
	x, y := curve.ScalarBaseMult(raw)
	private := &ecdsa.PrivateKey{
		PublicKey: ecdsa.PublicKey{Curve: curve, X: x, Y: y},
		D:         new(big.Int).SetBytes(raw),
	}

	derived := elliptic.Marshal(curve, x, y)
	return &vapidKeys{
		private:   private,
		publicKey: base64.RawURLEncoding.EncodeToString(derived),
		subject:   subject,
	}, nil
}

func (k *vapidKeys) sign(request *http.Request) error {
	token, err := k.token(request.URL.Host)
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "vapid t="+token+", k="+k.publicKey)
	return nil
}

// token builds the ES256 JWT the push service checks. It is reused for twelve
// hours, which is how long a push service accepts it.
func (k *vapidKeys) token(audience string) (string, error) {
	if k.tokenCache != "" && time.Now().Before(k.tokenUntil) {
		return k.tokenCache, nil
	}

	header := base64.RawURLEncoding.EncodeToString([]byte(`{"typ":"JWT","alg":"ES256"}`))
	claims := map[string]any{
		"aud": "https://" + audience,
		"exp": time.Now().Add(tokenLifetime).Unix(),
		"sub": k.subject,
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	body := header + "." + base64.RawURLEncoding.EncodeToString(payload)

	digest := sha256.Sum256([]byte(body))
	r, s, err := ecdsa.Sign(rand.Reader, k.private, digest[:])
	if err != nil {
		return "", err
	}

	signature := append(leftPad(r.Bytes(), 32), leftPad(s.Bytes(), 32)...)
	k.tokenCache = body + "." + base64.RawURLEncoding.EncodeToString(signature)
	k.tokenUntil = time.Now().Add(tokenLifetime - time.Hour)
	return k.tokenCache, nil
}

func leftPad(value []byte, size int) []byte {
	if len(value) >= size {
		return value[len(value)-size:]
	}
	padded := make([]byte, size)
	copy(padded[size-len(value):], value)
	return padded
}
