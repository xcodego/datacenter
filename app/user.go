package app

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

// User is a platform account stored in meta.db.
type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	Enabled      bool      `json:"enabled"`
	TOTPSecret   string    `json:"-"`
	TOTPEnabled  bool      `json:"totp_enabled"`
	CreatedAt    time.Time `json:"created_at"`
}

func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func GetUserByUsername(username string) (*User, error) {
	row := Meta.QueryRow(`
		SELECT id, username, password_hash, role, enabled, totp_secret, totp_enabled, created_at
		FROM users WHERE username = ?`, username)
	return scanUser(row)
}

func GetUserByID(id int64) (*User, error) {
	row := Meta.QueryRow(`
		SELECT id, username, password_hash, role, enabled, totp_secret, totp_enabled, created_at
		FROM users WHERE id = ?`, id)
	return scanUser(row)
}

func scanUser(row *sql.Row) (*User, error) {
	var u User
	var enabled, totpEnabled int
	var totpSecret sql.NullString
	var created string
	err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &enabled, &totpSecret, &totpEnabled, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	u.Enabled = enabled == 1
	u.TOTPEnabled = totpEnabled == 1
	if totpSecret.Valid {
		u.TOTPSecret = totpSecret.String
	}
	if t, err := time.Parse(time.RFC3339, created); err == nil {
		u.CreatedAt = t
	} else {
		u.CreatedAt = time.Now()
	}
	return &u, nil
}

func ListUsers() ([]User, error) {
	rows, err := Meta.Query(`
		SELECT id, username, password_hash, role, enabled, totp_secret, totp_enabled, created_at
		FROM users ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []User
	for rows.Next() {
		var u User
		var enabled, totpEnabled int
		var totpSecret sql.NullString
		var created string
		if err := rows.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &enabled, &totpSecret, &totpEnabled, &created); err != nil {
			return nil, err
		}
		u.Enabled = enabled == 1
		u.TOTPEnabled = totpEnabled == 1
		if totpSecret.Valid {
			u.TOTPSecret = totpSecret.String
		}
		if t, err := time.Parse(time.RFC3339, created); err == nil {
			u.CreatedAt = t
		}
		u.PasswordHash = ""
		u.TOTPSecret = ""
		out = append(out, u)
	}
	return out, rows.Err()
}

func CreateUser(username, password, role string) (*User, error) {
	if username == "" || password == "" {
		return nil, fmt.Errorf("username and password required")
	}
	if role != RoleAdmin && role != RoleUser {
		return nil, fmt.Errorf("invalid role")
	}
	hash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}
	res, err := Meta.Exec(`
		INSERT INTO users (username, password_hash, role, enabled, totp_secret, totp_enabled, created_at)
		VALUES (?, ?, ?, 1, '', 0, ?)`, username, hash, role, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return GetUserByID(id)
}

func UpdateUser(id int64, role *string, enabled *bool) error {
	u, err := GetUserByID(id)
	if err != nil {
		return err
	}
	if u == nil {
		return fmt.Errorf("user not found")
	}
	newRole := u.Role
	newEnabled := u.Enabled
	if role != nil {
		if *role != RoleAdmin && *role != RoleUser {
			return fmt.Errorf("invalid role")
		}
		newRole = *role
	}
	if enabled != nil {
		newEnabled = *enabled
	}
	if u.Role == RoleAdmin && (newRole != RoleAdmin || !newEnabled) {
		n, err := countAdmins()
		if err != nil {
			return err
		}
		if n <= 1 {
			return fmt.Errorf("cannot demote or disable the last admin")
		}
	}
	en := 0
	if newEnabled {
		en = 1
	}
	_, err = Meta.Exec(`UPDATE users SET role = ?, enabled = ? WHERE id = ?`, newRole, en, id)
	return err
}

func ResetUserPassword(id int64, password string) error {
	if password == "" {
		return fmt.Errorf("password required")
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	_, err = Meta.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, hash, id)
	return err
}

func ClearUserTOTP(id int64) error {
	_, err := Meta.Exec(`UPDATE users SET totp_secret = '', totp_enabled = 0 WHERE id = ?`, id)
	return err
}

func SetUserTOTP(id int64, secret string, enabled bool) error {
	en := 0
	if enabled {
		en = 1
	}
	_, err := Meta.Exec(`UPDATE users SET totp_secret = ?, totp_enabled = ? WHERE id = ?`, secret, en, id)
	return err
}

func DeleteUser(id, actorID int64) error {
	if id == actorID {
		return fmt.Errorf("cannot delete yourself")
	}
	u, err := GetUserByID(id)
	if err != nil {
		return err
	}
	if u == nil {
		return fmt.Errorf("user not found")
	}
	if u.Role == RoleAdmin {
		n, err := countAdmins()
		if err != nil {
			return err
		}
		if n <= 1 {
			return fmt.Errorf("cannot delete the last admin")
		}
	}
	_, err = Meta.Exec(`DELETE FROM users WHERE id = ?`, id)
	return err
}

func countAdmins() (int, error) {
	var n int
	err := Meta.QueryRow(`SELECT COUNT(*) FROM users WHERE role = ? AND enabled = 1`, RoleAdmin).Scan(&n)
	return n, err
}
