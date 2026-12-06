package security

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	cookieName  = "hadoken_session"
	sessionTTL  = 12 * time.Hour
	loginWindow = time.Minute
	loginLimit  = 5
)

type session struct {
	user    string
	expires time.Time
}

type loginAttempts struct {
	count int
	start time.Time
}

type Auth struct {
	user         string
	passwordHash []byte
	cookieSecure bool
	mu           sync.Mutex
	sessions     map[string]session
	attempts     map[string]loginAttempts
}

var ErrRateLimited = errors.New("límite de intentos alcanzado")

func New(user, password string, cookieSecure bool) (*Auth, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 4)
	if err != nil {
		return nil, err
	}
	return &Auth{
		user:         user,
		passwordHash: hash,
		cookieSecure: cookieSecure,
		sessions:     make(map[string]session),
		attempts:     make(map[string]loginAttempts),
	}, nil
}

func (a *Auth) Login(w http.ResponseWriter, r *http.Request, user, password string) error {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	if !a.allowAttempt(ip, time.Now()) {
		return ErrRateLimited
	}
	if subtleCompare(user, a.user) == false || bcrypt.CompareHashAndPassword(a.passwordHash, []byte(password)) != nil {
		return errors.New("credenciales inválidas")
	}

	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return err
	}
	token := base64.RawURLEncoding.EncodeToString(tokenBytes)
	expires := time.Now().Add(sessionTTL)
	a.mu.Lock()
	delete(a.attempts, ip)
	a.sessions[token] = session{user: a.user, expires: expires}
	a.mu.Unlock()
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   a.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		Expires:  expires,
		MaxAge:   int(sessionTTL.Seconds()),
	})
	return nil
}

func (a *Auth) User(r *http.Request) (string, bool) {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return "", false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	current, ok := a.sessions[cookie.Value]
	if !ok {
		return "", false
	}
	if time.Now().After(current.expires) {
		delete(a.sessions, cookie.Value)
		return "", false
	}
	return current.user, true
}

func (a *Auth) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(cookieName); err == nil {
		a.mu.Lock()
		delete(a.sessions, cookie.Value)
		a.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   a.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
	})
}

func (a *Auth) allowAttempt(ip string, now time.Time) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	attempt := a.attempts[ip]
	if now.Sub(attempt.start) >= loginWindow {
		attempt = loginAttempts{start: now}
	}
	if attempt.count >= loginLimit {
		a.attempts[ip] = attempt
		return false
	}
	attempt.count++
	a.attempts[ip] = attempt
	return true
}

func subtleCompare(left, right string) bool {
	if len(left) != len(right) {
		return false
	}
	var mismatch byte
	for i := range left {
		mismatch |= left[i] ^ right[i]
	}
	return mismatch == 0 && strings.TrimSpace(left) == left
}
