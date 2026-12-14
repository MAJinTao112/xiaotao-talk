package auth

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type memorySessions map[string]string

func (s memorySessions) Save(_ context.Context, user, id string, _ time.Duration) error {
	s[user] = id
	return nil
}
func (s memorySessions) Current(_ context.Context, user string) (string, error) {
	return s[user], nil
}
func (s memorySessions) Remove(_ context.Context, user, id string) error {
	if id == "" || s[user] == id {
		delete(s, user)
	}
	return nil
}

func TestSessionValidation(t *testing.T) {
	ctx := context.Background()
	key := bytes.Repeat([]byte{1}, 32)
	store := make(memorySessions)
	m := NewManager(key, store, time.Minute)
	first, firstClaims, err := m.Issue(ctx, "test-user")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Verify(ctx, first); err != nil {
		t.Fatal(err)
	}
	second, secondClaims, err := m.Issue(ctx, "test-user")
	if err != nil {
		t.Fatal(err)
	}
	reject := func(token string) {
		t.Helper()
		if _, err := m.Verify(ctx, token); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("expected denied token, got %v", err)
		}
	}
	reject(first)
	if err := m.Revoke(ctx, firstClaims.Subject, firstClaims.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Verify(ctx, second); err != nil {
		t.Fatal("old logout must not revoke a new session:", err)
	}
	wrongSignature, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, secondClaims).SignedString(bytes.Repeat([]byte{2}, 32))
	reject(wrongSignature)
	expiredClaims := *secondClaims
	expiredClaims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Second))
	expired, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, &expiredClaims).SignedString(key)
	reject(expired)
	if err := m.Revoke(ctx, secondClaims.Subject, secondClaims.ID); err != nil {
		t.Fatal(err)
	}
	reject(second)
}
