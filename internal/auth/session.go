package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	CookieName = "__Host-xiaotao_session"
	SessionTTL = 30 * time.Minute
	issuer     = "xiaotao-talk"
	audience   = "xiaotao-talk-web"
)

var ErrUnauthorized = errors.New("invalid, expired or revoked login")

type SessionStore interface {
	Save(context.Context, string, string, time.Duration) error
	Current(context.Context, string) (string, error)
	Remove(context.Context, string, string) error
}

type Claims struct {
	jwt.RegisteredClaims
}

type Manager struct {
	key   []byte
	store SessionStore
	ttl   time.Duration
}

func NewManager(key []byte, store SessionStore, ttl time.Duration) *Manager {
	return &Manager{key: key, store: store, ttl: ttl}
}

func (m *Manager) Issue(ctx context.Context, userID string) (string, *Claims, error) {
	id := make([]byte, 24)
	if _, err := rand.Read(id); err != nil {
		return "", nil, err
	}
	now := time.Now()
	claims := &Claims{jwt.RegisteredClaims{
		Issuer: issuer, Audience: jwt.ClaimStrings{audience}, Subject: userID,
		ID: hex.EncodeToString(id), IssuedAt: jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl)),
	}}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.key)
	if err != nil {
		return "", nil, err
	}
	if err := m.store.Save(ctx, userID, claims.ID, time.Until(claims.ExpiresAt.Time)); err != nil {
		return "", nil, err
	}
	return token, claims, nil
}

func (m *Manager) Verify(ctx context.Context, raw string) (*Claims, error) {
	claims := new(Claims)
	if _, err := jwt.ParseWithClaims(raw, claims, func(*jwt.Token) (any, error) {
		return m.key, nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(issuer),
		jwt.WithAudience(audience), jwt.WithExpirationRequired()); err != nil {
		return nil, ErrUnauthorized
	}
	if err := m.Check(ctx, claims); err != nil {
		return nil, err
	}
	return claims, nil
}

func (m *Manager) Check(ctx context.Context, claims *Claims) error {
	if claims == nil || claims.Subject == "" || claims.ID == "" || claims.ExpiresAt == nil ||
		!time.Now().Before(claims.ExpiresAt.Time) {
		return ErrUnauthorized
	}
	active, err := m.store.Current(ctx, claims.Subject)
	if err != nil {
		return err
	}
	if active != claims.ID {
		return ErrUnauthorized
	}
	return nil
}

// Revoke removes only this login. A late logout must not cancel a newer login.
func (m *Manager) Revoke(ctx context.Context, userID, sessionID string) error {
	if userID == "" || sessionID == "" {
		return ErrUnauthorized
	}
	return m.store.Remove(ctx, userID, sessionID)
}
