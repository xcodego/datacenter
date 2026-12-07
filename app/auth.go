package app

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/pquerna/otp/totp"
)

// Session holds an authenticated platform user.
type Session struct {
	Token     string
	UserID    int64
	Username  string
	Role      string
	CreatedAt time.Time
}

var (
	sessions   = map[string]*Session{}
	sessionsMu sync.RWMutex
)

func CreateSession(u *User) *Session {
	s := &Session{
		Token:     uuid.NewString(),
		UserID:    u.ID,
		Username:  u.Username,
		Role:      u.Role,
		CreatedAt: time.Now().UTC(),
	}
	if Meta != nil {
		_, _ = Meta.Exec(
			`INSERT INTO sessions (token, user_id, username, role, created_at) VALUES (?, ?, ?, ?, ?)`,
			s.Token, s.UserID, s.Username, s.Role, s.CreatedAt.Format(time.RFC3339),
		)
	}
	sessionsMu.Lock()
	sessions[s.Token] = s
	sessionsMu.Unlock()
	return s
}

func GetSession(token string) *Session {
	if token == "" {
		return nil
	}
	sessionsMu.RLock()
	s := sessions[token]
	sessionsMu.RUnlock()
	if s != nil {
		return s
	}
	return loadSessionFromDB(token)
}

func loadSessionFromDB(token string) *Session {
	if Meta == nil {
		return nil
	}
	var (
		userID    int64
		username  string
		role      string
		createdAt string
		enabled   int
	)
	err := Meta.QueryRow(`
SELECT s.user_id, s.username, s.role, s.created_at, u.enabled
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token = ?`, token).Scan(&userID, &username, &role, &createdAt, &enabled)
	if err != nil || enabled != 1 {
		if err == nil {
			DeleteSession(token)
		}
		return nil
	}
	ts, _ := time.Parse(time.RFC3339, createdAt)
	s := &Session{
		Token:     token,
		UserID:    userID,
		Username:  username,
		Role:      role,
		CreatedAt: ts,
	}
	sessionsMu.Lock()
	sessions[token] = s
	sessionsMu.Unlock()
	return s
}

func DeleteSession(token string) {
	if token == "" {
		return
	}
	sessionsMu.Lock()
	delete(sessions, token)
	sessionsMu.Unlock()
	if Meta != nil {
		_, _ = Meta.Exec(`DELETE FROM sessions WHERE token = ?`, token)
	}
}

func InvalidateUserSessions(userID int64) {
	sessionsMu.Lock()
	for k, s := range sessions {
		if s.UserID == userID {
			delete(sessions, k)
		}
	}
	sessionsMu.Unlock()
	if Meta != nil {
		_, _ = Meta.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
	}
}

// LoginResult is returned to the client after login.
type LoginResult struct {
	Token       string `json:"token"`
	Username    string `json:"username"`
	Role        string `json:"role"`
	TOTPEnabled bool   `json:"totp_enabled"`
}

// Login authenticates a user. totpCode is required only when TOTP is enabled.
func Login(username, password, totpCode string) (*LoginResult, error) {
	u, err := GetUserByUsername(username)
	if err != nil {
		return nil, err
	}
	if u == nil || !CheckPassword(u.PasswordHash, password) {
		return nil, fmt.Errorf("invalid username or password")
	}
	if !u.Enabled {
		return nil, fmt.Errorf("account disabled")
	}
	if u.TOTPEnabled {
		if totpCode == "" {
			return nil, fmt.Errorf("totp_required")
		}
		if !totp.Validate(totpCode, u.TOTPSecret) {
			return nil, fmt.Errorf("invalid totp code")
		}
	}
	s := CreateSession(u)
	return &LoginResult{
		Token:       s.Token,
		Username:    u.Username,
		Role:        u.Role,
		TOTPEnabled: u.TOTPEnabled,
	}, nil
}

// TOTPSetupResult is provisional secret data before enable confirmation.
type TOTPSetupResult struct {
	Secret string `json:"secret"`
	URL    string `json:"url"`
}

var (
	pendingTOTP   = map[int64]string{}
	pendingTOTPMu sync.Mutex
)

func TOTPSetup(userID int64, username string) (*TOTPSetupResult, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "Datacenter",
		AccountName: username,
	})
	if err != nil {
		return nil, err
	}
	pendingTOTPMu.Lock()
	pendingTOTP[userID] = key.Secret()
	pendingTOTPMu.Unlock()
	return &TOTPSetupResult{
		Secret: key.Secret(),
		URL:    key.URL(),
	}, nil
}

func TOTPEnable(userID int64, code string) error {
	pendingTOTPMu.Lock()
	secret, ok := pendingTOTP[userID]
	pendingTOTPMu.Unlock()
	if !ok || secret == "" {
		return fmt.Errorf("run totp_setup first")
	}
	if !totp.Validate(code, secret) {
		return fmt.Errorf("invalid totp code")
	}
	if err := SetUserTOTP(userID, secret, true); err != nil {
		return err
	}
	pendingTOTPMu.Lock()
	delete(pendingTOTP, userID)
	pendingTOTPMu.Unlock()
	return nil
}

func TOTPDisable(userID int64, password, code string) error {
	u, err := GetUserByID(userID)
	if err != nil {
		return err
	}
	if u == nil {
		return fmt.Errorf("user not found")
	}
	if !CheckPassword(u.PasswordHash, password) {
		return fmt.Errorf("invalid password")
	}
	if u.TOTPEnabled {
		if code == "" || !totp.Validate(code, u.TOTPSecret) {
			return fmt.Errorf("invalid totp code")
		}
	}
	return SetUserTOTP(userID, "", false)
}
