package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log/slog"
	"time"

	"api/internal/httpx"
	"api/internal/logging"
	"api/internal/user"

	"github.com/jackc/pgx/v5"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	errInvalidSession     = errors.New("invalid or expired session")
	errSessionChanged     = errors.New("session changed")
)

type UserRepository interface {
	GetByUsername(ctx context.Context, username string) (*user.User, error)
}

type sessionRepository interface {
	Create(ctx context.Context, identity httpx.SessionIdentity, digest, previousDigest []byte) (time.Time, error)
	Find(ctx context.Context, digest []byte, expectedSession string) (httpx.SessionIdentity, error)
	Revoke(ctx context.Context, sessionID string) error
}

type IPasswordHasher interface {
	Compare(candidate, hashed string) (bool, error)
}

type Service struct {
	userRepo UserRepository
	sessions sessionRepository
	hasher   IPasswordHasher
}

func NewService(users UserRepository, sessions sessionRepository, hasher IPasswordHasher) *Service {
	return &Service{userRepo: users, sessions: sessions, hasher: hasher}
}

type signedInSession struct {
	identity   httpx.SessionIdentity
	credential string
	expiresAt  time.Time
}

func (s *Service) Login(ctx context.Context, request LoginRequest, previousCredential string) (_ signedInSession, resultErr error) {
	defer logging.Track(ctx, "auth.service", "login", sessionFailure)(&resultErr)

	account, err := s.userRepo.GetByUsername(ctx, request.Username)
	if errors.Is(err, pgx.ErrNoRows) {
		return signedInSession{}, ErrInvalidCredentials
	}
	if err != nil {
		return signedInSession{}, err
	}
	if !account.Active {
		return signedInSession{}, ErrInvalidCredentials
	}

	same, err := s.hasher.Compare(request.Password, account.PasswordHash)
	if err != nil {
		logging.Event(ctx, slog.LevelError, "auth.password", "verify", "failed", slog.String("error_code", "password_verification_failed"))
		return signedInSession{}, ErrInvalidCredentials
	}
	if !same {
		logging.Event(ctx, slog.LevelInfo, "auth.password", "verify", "rejected")
		return signedInSession{}, ErrInvalidCredentials
	}
	logging.Event(ctx, slog.LevelInfo, "auth.password", "verify", "ok")

	var secret [32]byte
	var id [16]byte
	rand.Read(secret[:])
	rand.Read(id[:])
	digest := sha256.Sum256(secret[:])
	identity := httpx.SessionIdentity{
		UserID: account.ID, PersonID: account.PersonID, SessionID: hex.EncodeToString(id[:]),
	}
	expiresAt, err := s.sessions.Create(ctx, identity, digest[:], credentialDigest(previousCredential))
	if errors.Is(err, pgx.ErrNoRows) {
		return signedInSession{}, ErrInvalidCredentials
	}
	if err != nil {
		return signedInSession{}, err
	}

	logging.SetIdentity(ctx, identity.UserID, identity.SessionID)
	return signedInSession{
		identity: identity, credential: base64.RawURLEncoding.EncodeToString(secret[:]), expiresAt: expiresAt,
	}, nil
}

func (s *Service) authenticate(ctx context.Context, credential, expectedSession string, requireMatch bool) (_ httpx.SessionIdentity, resultErr error) {
	defer logging.Track(ctx, "auth.service", "authenticate", sessionFailure)(&resultErr)

	digest := credentialDigest(credential)
	if digest == nil {
		return httpx.SessionIdentity{}, errInvalidSession
	}
	identity, err := s.sessions.Find(ctx, digest, expectedSession)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.SessionIdentity{}, errInvalidSession
	}
	if err != nil {
		return httpx.SessionIdentity{}, err
	}
	logging.SetIdentity(ctx, identity.UserID, identity.SessionID)
	if requireMatch && expectedSession != identity.SessionID {
		return httpx.SessionIdentity{}, errSessionChanged
	}
	return identity, nil
}

func (s *Service) logout(ctx context.Context, sessionID string) (err error) {
	defer logging.Track(ctx, "auth.service", "logout", nil)(&err)
	return s.sessions.Revoke(ctx, sessionID)
}

func credentialDigest(credential string) []byte {
	if len(credential) != base64.RawURLEncoding.EncodedLen(32) {
		return nil
	}
	secret, err := base64.RawURLEncoding.Strict().DecodeString(credential)
	if err != nil || len(secret) != 32 {
		return nil
	}
	digest := sha256.Sum256(secret)
	return digest[:]
}

func sessionFailure(err error) (slog.Level, string) {
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		return slog.LevelWarn, "invalid_credentials"
	case errors.Is(err, errSessionChanged):
		return slog.LevelWarn, "session_changed"
	case errors.Is(err, errInvalidSession):
		return slog.LevelWarn, "invalid_session"
	default:
		return logging.Failure(err)
	}
}
