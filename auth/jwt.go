package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)


var jwtSecret []byte

var ErrBadToken = errors.New("invalid or expired token")

type jwtClaims struct {
	Username string `json:"sub"`
	Issued   int64  `json:"iat"`
	Expires  int64  `json:"exp"`
	Key      string `json:"key"` 
}

const jwtHeader = `{"alg":"HS256","typ":"JWT"}`

 
func setupJWTSecret() error {
	secret := os.Getenv("JWT_SECRET")

	if secret != "" {
		if len(secret) < 32 {
			return errors.New("JWT_SECRET must be at least 32 characters")
		}
		jwtSecret = []byte(secret)
		return nil
	}

	jwtSecret = make([]byte, 32)
	_, err := rand.Read(jwtSecret)
	if err != nil {
		return err
	}
	log.Println("JWT_SECRET not set, using a random key (tokens stop working after restart)")
	return nil
}

func encodePart(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}

func makeSignature(text string) string {
	mac := hmac.New(sha256.New, jwtSecret)
	mac.Write([]byte(text))
	return encodePart(mac.Sum(nil))
}

func passwordKey(hash []byte) string {
	sum := sha256.Sum256(hash)
	return encodePart(sum[:8])
}

func MakeJWT(username string) (string, error) {
	username = normalize(username)

	mu.RLock()
	acc := accounts[username]
	var hash []byte
	if acc != nil {
		hash = acc.hash
	}
	mu.RUnlock()

	if acc == nil {
		return "", ErrNotFound
	}

	now := time.Now()
	claims := jwtClaims{
		Username: username,
		Issued:   now.Unix(),
		Expires:  now.Add(SessionTTL).Unix(),
		Key:      passwordKey(hash),
	}

	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	first := encodePart([]byte(jwtHeader)) + "." + encodePart(payload)
	return first + "." + makeSignature(first), nil
}


func checkJWT(token string) (Session, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Session{}, ErrBadToken
	}

	header, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil || string(header) != jwtHeader {
		return Session{}, ErrBadToken
	}

	want := makeSignature(parts[0] + "." + parts[1])
	if !hmac.Equal([]byte(want), []byte(parts[2])) {
		return Session{}, ErrBadToken
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Session{}, ErrBadToken
	}

	var claims jwtClaims
	err = json.Unmarshal(payload, &claims)
	if err != nil {
		return Session{}, ErrBadToken
	}

	if time.Now().Unix() > claims.Expires {
		return Session{}, ErrBadToken
	}

	mu.RLock()
	defer mu.RUnlock()

	acc := accounts[claims.Username]
	if acc == nil || passwordKey(acc.hash) != claims.Key {
		return Session{}, ErrBadToken
	}

	return acc.Session, nil
}


func bearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if !strings.HasPrefix(h, "Bearer ") {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
}


func sessionFromJWT(r *http.Request) (Session, bool) {
	token := bearerToken(r)
	if token == "" {
		return Session{}, false
	}

	sess, err := checkJWT(token)
	if err != nil {
		return Session{}, false
	}
	return sess, true
}


func RequireJWT(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := sessionFromJWT(r); !ok {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "Valid token required", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}
