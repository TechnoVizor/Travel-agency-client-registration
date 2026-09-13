package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// TokenTTL is how long an issued access token stays valid.
const TokenTTL = 7 * 24 * time.Hour

// ErrInvalidToken is returned when a token fails to parse or validate.
var ErrInvalidToken = errors.New("invalid token")

// Issuer mints and verifies HS256 access tokens for clients.
type Issuer struct {
	secret []byte
}

// NewIssuer builds an Issuer from a shared secret.
func NewIssuer(secret string) *Issuer {
	return &Issuer{secret: []byte(secret)}
}

// claims adds the client's token version to the standard set, so a token
// carries a snapshot of Client.TokenVersion at issue time. The caller (see
// httpapi.requireAuth) compares it against the current DB value and rejects
// the token if the account's version has since been bumped - the mechanism
// behind "sign out everywhere" and invalidating old sessions on password
// change, since a bare JWT can't otherwise be revoked before it expires.
type claims struct {
	jwt.RegisteredClaims
	TokenVersion int `json:"tv"`
}

// Issue returns a signed token whose subject is the client ID, scoped to
// tokenVersion.
func (i *Issuer) Issue(clientID uint, tokenVersion int) (string, error) {
	now := time.Now()
	c := claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   itoa(clientID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(TokenTTL)),
		},
		TokenVersion: tokenVersion,
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(i.secret)
}

// Parse validates a token string and returns the client ID and token version
// it was issued for.
func (i *Issuer) Parse(tokenString string) (uint, int, error) {
	c := &claims{}
	tok, err := jwt.ParseWithClaims(tokenString, c, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return i.secret, nil
	})
	if err != nil || !tok.Valid {
		return 0, 0, ErrInvalidToken
	}
	id, err := atoi(c.Subject)
	if err != nil {
		return 0, 0, ErrInvalidToken
	}
	return id, c.TokenVersion, nil
}
