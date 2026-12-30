package identity

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"

	"mingli.local/platform/internal/infrastructure/database"
	"mingli.local/platform/internal/infrastructure/ids"
	"mingli.local/platform/internal/modules/audit"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUnauthenticated    = errors.New("authentication required")
	ErrForbidden          = errors.New("permission denied")
	ErrNotFound           = errors.New("user not found")
	ErrEmailExists        = errors.New("email already exists")
	ErrLastSuperAdmin     = errors.New("cannot remove the last active super administrator")
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

func validation(format string, args ...any) error {
	return &ValidationError{Message: fmt.Sprintf(format, args...)}
}

type User struct {
	ID          string    `json:"id" db:"id"`
	Email       string    `json:"email" db:"email"`
	DisplayName string    `json:"displayName" db:"display_name"`
	Status      string    `json:"status" db:"status"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time `json:"-" db:"updated_at"`
	Roles       []Role    `json:"roles"`
}

type SessionUser struct {
	User
	Permissions []string `json:"permissions"`
}

type Principal struct {
	SessionID string
	CSRFToken string
	User      SessionUser
}

func (p Principal) HasPermission(code string) bool {
	for _, permission := range p.User.Permissions {
		if permission == code {
			return true
		}
	}
	return false
}

type Service struct {
	db         *sqlx.DB
	bcryptCost int
	sessionTTL time.Duration
	dummyHash  []byte
}

func NewService(db *sqlx.DB, bcryptCost int, sessionTTL time.Duration) (*Service, error) {
	if bcryptCost < 4 || bcryptCost > 15 {
		return nil, fmt.Errorf("invalid bcrypt cost %d", bcryptCost)
	}
	if sessionTTL <= 0 {
		return nil, fmt.Errorf("invalid session ttl")
	}
	dummy, err := bcrypt.GenerateFromPassword([]byte("not-a-real-password-for-timing"), bcryptCost)
	if err != nil {
		return nil, fmt.Errorf("prepare password verifier: %w", err)
	}
	return &Service{db: db, bcryptCost: bcryptCost, sessionTTL: sessionTTL, dummyHash: dummy}, nil
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func ValidateEmail(email string) error {
	if len(email) > 254 {
		return validation("邮箱地址过长")
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || address.Name != "" {
		return validation("请输入有效的邮箱地址")
	}
	parts := strings.Split(email, "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" || !strings.Contains(parts[1], ".") {
		return validation("请输入有效的邮箱地址")
	}
	return nil
}

func ValidatePassword(email, password string) error {
	if utf8.RuneCountInString(password) < 12 {
		return validation("密码至少需要 12 个字符")
	}
	if len([]byte(password)) > 72 {
		return validation("密码不能超过 72 字节")
	}
	var hasLetter, hasDigit bool
	for _, r := range password {
		if unicode.IsLetter(r) {
			hasLetter = true
		}
		if unicode.IsDigit(r) {
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return validation("密码必须同时包含字母和数字")
	}
	if len(email) > 0 && strings.Contains(strings.ToLower(password), strings.ToLower(strings.Split(email, "@")[0])) && len(strings.Split(email, "@")[0]) >= 4 {
		return validation("密码不能包含邮箱账号部分")
	}
	return nil
}

func ValidateDisplayName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if !utf8.ValidString(name) || utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 80 {
		return "", validation("显示名称长度必须在 1 到 80 个字符之间")
	}
	return name, nil
}

type CreateUserInput struct {
	Email       string
	Password    string
	DisplayName string
	RoleCodes   []string
}

type LoginResult struct {
	Token     string
	Principal Principal
}

type LoginMeta struct {
	Kind      string
	IP        string
	RequestID string
}

type userRecord struct {
	ID           string    `db:"id"`
	Email        string    `db:"email"`
	PasswordHash string    `db:"password_hash"`
	DisplayName  string    `db:"display_name"`
	Status       string    `db:"status"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

func (s *Service) EnsureAdmin(ctx context.Context, email, password, displayName string) (bool, error) {
	email = NormalizeEmail(email)
	if err := ValidateEmail(email); err != nil {
		return false, err
	}
	if err := ValidatePassword(email, password); err != nil {
		return false, err
	}
	name, err := ValidateDisplayName(displayName)
	if err != nil {
		return false, err
	}
	if _, err := s.findUserByEmail(ctx, s.db, email); err == nil {
		return false, nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.bcryptCost)
	if err != nil {
		return false, fmt.Errorf("hash bootstrap password: %w", err)
	}
	now := time.Now().UTC()
	id := ids.New()
	err = database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		insert := tx.Rebind(`INSERT INTO users
			(id, email, password_hash, display_name, status, created_at, updated_at)
			VALUES (?, ?, ?, ?, 'active', ?, ?)`)
		if _, err := tx.ExecContext(ctx, insert, id, email, string(hash), name, now, now); err != nil {
			if isUniqueError(err) {
				return ErrEmailExists
			}
			return err
		}
		grant := tx.Rebind(`INSERT INTO user_roles (user_id, role_code, granted_at, granted_by) VALUES (?, ?, ?, NULL)`)
		if _, err := tx.ExecContext(ctx, grant, id, RoleSuperAdmin, now); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID:  id,
			ActorEmail:   email,
			Action:       "identity.bootstrap_admin_created",
			ResourceType: "user",
			ResourceID:   id,
			RequestID:    "bootstrap",
			Details:      map[string]any{"roleCodes": []string{RoleSuperAdmin}},
		})
	})
	if errors.Is(err, ErrEmailExists) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (s *Service) CreateUser(ctx context.Context, actor Principal, in CreateUserInput) (User, error) {
	email := NormalizeEmail(in.Email)
	if err := ValidateEmail(email); err != nil {
		return User{}, err
	}
	if err := ValidatePassword(email, in.Password); err != nil {
		return User{}, err
	}
	displayName, err := ValidateDisplayName(in.DisplayName)
	if err != nil {
		return User{}, err
	}
	roleCodes, err := normalizeRoleCodes(in.RoleCodes)
	if err != nil {
		return User{}, err
	}
	if _, err := s.findUserByEmail(ctx, s.db, email); err == nil {
		return User{}, ErrEmailExists
	} else if !errors.Is(err, sql.ErrNoRows) {
		return User{}, err
	}
	roles, err := s.rolesByCodes(ctx, s.db, roleCodes)
	if err != nil {
		return User{}, err
	}
	if len(roles) != len(roleCodes) {
		return User{}, validation("包含不存在的角色")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), s.bcryptCost)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}
	now := time.Now().UTC()
	id := ids.New()
	err = database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		insert := tx.Rebind(`INSERT INTO users
			(id, email, password_hash, display_name, status, created_at, updated_at)
			VALUES (?, ?, ?, ?, 'active', ?, ?)`)
		if _, err := tx.ExecContext(ctx, insert, id, email, string(hash), displayName, now, now); err != nil {
			if isUniqueError(err) {
				return ErrEmailExists
			}
			return err
		}
		grant := tx.Rebind(`INSERT INTO user_roles (user_id, role_code, granted_at, granted_by) VALUES (?, ?, ?, ?)`)
		for _, roleCode := range roleCodes {
			if _, err := tx.ExecContext(ctx, grant, id, roleCode, now, actor.User.ID); err != nil {
				return err
			}
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID:  actor.User.ID,
			ActorEmail:   actor.User.Email,
			Action:       "identity.user_created",
			ResourceType: "user",
			ResourceID:   id,
			Details:      map[string]any{"email": email, "roleCodes": roleCodes},
		})
	})
	if err != nil {
		return User{}, err
	}
	return s.userByID(ctx, s.db, id)
}

func (s *Service) ListUsers(ctx context.Context, limit, offset int) ([]User, int, error) {
	var rows []struct {
		ID          string    `db:"id"`
		Email       string    `db:"email"`
		DisplayName string    `db:"display_name"`
		Status      string    `db:"status"`
		CreatedAt   time.Time `db:"created_at"`
	}
	query := s.db.Rebind(`SELECT id, email, display_name, status, created_at FROM users ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`)
	if err := s.db.SelectContext(ctx, &rows, query, limit, offset); err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}
	users := make([]User, 0, len(rows))
	for _, row := range rows {
		roles, _, err := s.rolesAndPermissions(ctx, s.db, row.ID)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, User{
			ID: row.ID, Email: row.Email, DisplayName: row.DisplayName, Status: row.Status,
			CreatedAt: row.CreatedAt, Roles: roles,
		})
	}
	var total int
	if err := s.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM users`); err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}
	return users, total, nil
}

func (s *Service) ListRoles(ctx context.Context) ([]Role, error) {
	var roles []Role
	if err := s.db.SelectContext(ctx, &roles, `SELECT code, name, scope, description FROM roles ORDER BY scope, code`); err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}
	return roles, nil
}

func (s *Service) UpdateUserRoles(ctx context.Context, actor Principal, targetID string, incoming []string) (User, error) {
	roleCodes, err := normalizeRoleCodes(incoming)
	if err != nil {
		return User{}, err
	}
	target, err := s.userByID(ctx, s.db, targetID)
	if err != nil {
		return User{}, err
	}
	roles, err := s.rolesByCodes(ctx, s.db, roleCodes)
	if err != nil {
		return User{}, err
	}
	if len(roles) != len(roleCodes) {
		return User{}, validation("包含不存在的角色")
	}
	before := make([]string, 0, len(target.Roles))
	hadSuper := false
	for _, role := range target.Roles {
		before = append(before, role.Code)
		if role.Code == RoleSuperAdmin {
			hadSuper = true
		}
	}
	wantSuper := contains(roleCodes, RoleSuperAdmin)
	if hadSuper && !wantSuper && target.Status == "active" {
		var count int
		query := s.db.Rebind(`SELECT COUNT(DISTINCT u.id) FROM users u
			JOIN user_roles ur ON ur.user_id = u.id
			WHERE u.status = 'active' AND ur.role_code = ? AND u.id <> ?`)
		if err := s.db.GetContext(ctx, &count, query, RoleSuperAdmin, targetID); err != nil {
			return User{}, fmt.Errorf("count super administrators: %w", err)
		}
		if count == 0 {
			return User{}, ErrLastSuperAdmin
		}
	}
	now := time.Now().UTC()
	err = database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		if _, err := tx.ExecContext(ctx, tx.Rebind(`DELETE FROM user_roles WHERE user_id = ?`), targetID); err != nil {
			return err
		}
		grant := tx.Rebind(`INSERT INTO user_roles (user_id, role_code, granted_at, granted_by) VALUES (?, ?, ?, ?)`)
		for _, roleCode := range roleCodes {
			if _, err := tx.ExecContext(ctx, grant, targetID, roleCode, now, actor.User.ID); err != nil {
				return err
			}
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID:  actor.User.ID,
			ActorEmail:   actor.User.Email,
			Action:       "identity.user_roles_updated",
			ResourceType: "user",
			ResourceID:   targetID,
			Details:      map[string]any{"before": before, "after": roleCodes},
		})
	})
	if err != nil {
		return User{}, err
	}
	return s.userByID(ctx, s.db, targetID)
}

func (s *Service) Login(ctx context.Context, email, password, kind string, meta LoginMeta) (LoginResult, error) {
	email = NormalizeEmail(email)
	user, err := s.findUserByEmail(ctx, s.db, email)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return LoginResult{}, err
		}
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(password))
		if auditErr := s.auditLoginFailure(ctx, "", email, kind, meta, "invalid_credentials"); auditErr != nil {
			return LoginResult{}, auditErr
		}
		return LoginResult{}, ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		if auditErr := s.auditLoginFailure(ctx, user.ID, email, kind, meta, "invalid_credentials"); auditErr != nil {
			return LoginResult{}, auditErr
		}
		return LoginResult{}, ErrInvalidCredentials
	}
	if user.Status != "active" {
		if auditErr := s.auditLoginFailure(ctx, user.ID, email, kind, meta, "account_disabled"); auditErr != nil {
			return LoginResult{}, auditErr
		}
		return LoginResult{}, ErrInvalidCredentials
	}
	roles, permissions, err := s.rolesAndPermissions(ctx, s.db, user.ID)
	if err != nil {
		return LoginResult{}, err
	}
	if kind == "admin" && !hasAdminRole(roles) {
		if auditErr := s.auditLoginFailure(ctx, user.ID, email, kind, meta, "admin_role_required"); auditErr != nil {
			return LoginResult{}, auditErr
		}
		return LoginResult{}, ErrForbidden
	}
	token, tokenHash, err := newSessionToken()
	if err != nil {
		return LoginResult{}, err
	}
	csrf, err := newCSRFToken()
	if err != nil {
		return LoginResult{}, err
	}
	now := time.Now().UTC()
	expires := now.Add(s.sessionTTL)
	sessionID := ids.New()
	err = database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		insert := tx.Rebind(`INSERT INTO sessions
			(id, user_id, kind, token_hash, csrf_token, expires_at, created_at, revoked_at, ip, user_agent)
			VALUES (?, ?, ?, ?, ?, ?, ?, NULL, ?, ?)`)
		if _, err := tx.ExecContext(ctx, insert, sessionID, user.ID, kind, tokenHash, csrf, expires, now, meta.IP, ""); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID:  user.ID,
			ActorEmail:   user.Email,
			Action:       "identity.login_succeeded",
			ResourceType: "session",
			ResourceID:   sessionID,
			RequestID:    meta.RequestID,
			IP:           meta.IP,
			Details:      map[string]any{"kind": kind},
		})
	})
	if err != nil {
		return LoginResult{}, err
	}
	principal := Principal{
		SessionID: sessionID,
		CSRFToken: csrf,
		User: SessionUser{
			User:        toUser(user, roles),
			Permissions: permissions,
		},
	}
	return LoginResult{Token: token, Principal: principal}, nil
}

func (s *Service) Authenticate(ctx context.Context, token, kind string) (Principal, error) {
	if token == "" {
		return Principal{}, ErrUnauthenticated
	}
	tokenHash := hashToken(token)
	now := time.Now().UTC()
	var row struct {
		SessionID string `db:"session_id"`
		CSRFToken string `db:"csrf_token"`
		UserID    string `db:"user_id"`
	}
	query := s.db.Rebind(`SELECT s.id AS session_id, s.csrf_token, u.id AS user_id
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ? AND s.kind = ? AND s.revoked_at IS NULL AND s.expires_at > ? AND u.status = 'active'`)
	if err := s.db.GetContext(ctx, &row, query, tokenHash, kind, now); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Principal{}, ErrUnauthenticated
		}
		return Principal{}, fmt.Errorf("authenticate session: %w", err)
	}
	userRecord, err := s.findUserByID(ctx, s.db, row.UserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Principal{}, ErrUnauthenticated
		}
		return Principal{}, err
	}
	roles, permissions, err := s.rolesAndPermissions(ctx, s.db, row.UserID)
	if err != nil {
		return Principal{}, err
	}
	if kind == "admin" && !hasAdminRole(roles) {
		return Principal{}, ErrForbidden
	}
	return Principal{
		SessionID: row.SessionID,
		CSRFToken: row.CSRFToken,
		User: SessionUser{
			User:        toUser(userRecord, roles),
			Permissions: permissions,
		},
	}, nil
}

func (s *Service) Logout(ctx context.Context, principal Principal, meta LoginMeta) error {
	now := time.Now().UTC()
	return database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		query := tx.Rebind(`UPDATE sessions SET revoked_at = ? WHERE id = ? AND revoked_at IS NULL`)
		if _, err := tx.ExecContext(ctx, query, now, principal.SessionID); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID:  principal.User.ID,
			ActorEmail:   principal.User.Email,
			Action:       "identity.logout",
			ResourceType: "session",
			ResourceID:   principal.SessionID,
			RequestID:    meta.RequestID,
			IP:           meta.IP,
			Details:      map[string]any{"kind": meta.Kind},
		})
	})
}

func (s *Service) auditLoginFailure(ctx context.Context, userID, email, kind string, meta LoginMeta, reason string) error {
	return audit.Record(ctx, s.db, audit.Entry{
		ActorUserID:  userID,
		ActorEmail:   email,
		Action:       "identity.login_failed",
		ResourceType: "session",
		Result:       "failure",
		RequestID:    meta.RequestID,
		IP:           meta.IP,
		Details:      map[string]any{"kind": kind, "reason": reason},
	})
}

func (s *Service) findUserByEmail(ctx context.Context, q database.Querier, email string) (userRecord, error) {
	var user userRecord
	query := q.Rebind(`SELECT id, email, password_hash, display_name, status, created_at, updated_at FROM users WHERE email = ?`)
	if err := q.GetContext(ctx, &user, query, email); err != nil {
		return userRecord{}, err
	}
	return user, nil
}

func (s *Service) findUserByID(ctx context.Context, q database.Querier, id string) (userRecord, error) {
	var user userRecord
	query := q.Rebind(`SELECT id, email, password_hash, display_name, status, created_at, updated_at FROM users WHERE id = ?`)
	if err := q.GetContext(ctx, &user, query, id); err != nil {
		return userRecord{}, err
	}
	return user, nil
}

func (s *Service) userByID(ctx context.Context, q database.Querier, id string) (User, error) {
	row, err := s.findUserByID(ctx, q, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrNotFound
		}
		return User{}, err
	}
	roles, _, err := s.rolesAndPermissions(ctx, q, id)
	if err != nil {
		return User{}, err
	}
	return toUser(row, roles), nil
}

func (s *Service) rolesAndPermissions(ctx context.Context, q database.Querier, userID string) ([]Role, []string, error) {
	roleQuery := q.Rebind(`SELECT r.code, r.name, r.scope, r.description
		FROM roles r JOIN user_roles ur ON ur.role_code = r.code
		WHERE ur.user_id = ? ORDER BY r.scope, r.code`)
	roles := []Role{}
	if err := q.SelectContext(ctx, &roles, roleQuery, userID); err != nil {
		return nil, nil, fmt.Errorf("load user roles: %w", err)
	}
	permissionQuery := q.Rebind(`SELECT DISTINCT p.code
		FROM permissions p
		JOIN role_permissions rp ON rp.permission_code = p.code
		JOIN user_roles ur ON ur.role_code = rp.role_code
		WHERE ur.user_id = ? ORDER BY p.code`)
	permissions := []string{}
	if err := q.SelectContext(ctx, &permissions, permissionQuery, userID); err != nil {
		return nil, nil, fmt.Errorf("load user permissions: %w", err)
	}
	return roles, permissions, nil
}

func (s *Service) rolesByCodes(ctx context.Context, q database.Querier, codes []string) ([]Role, error) {
	if len(codes) == 0 {
		return []Role{}, nil
	}
	args := make([]any, len(codes))
	placeholders := make([]string, len(codes))
	for i, code := range codes {
		args[i] = code
		placeholders[i] = "?"
	}
	query := q.Rebind(`SELECT code, name, scope, description FROM roles WHERE code IN (` + strings.Join(placeholders, ",") + `)`)
	var roles []Role
	if err := q.SelectContext(ctx, &roles, query, args...); err != nil {
		return nil, fmt.Errorf("load roles: %w", err)
	}
	return roles, nil
}

func normalizeRoleCodes(in []string) ([]string, error) {
	if len(in) == 0 {
		return []string{RoleUser}, nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, raw := range in {
		code := strings.TrimSpace(raw)
		if code == "" || seen[code] {
			continue
		}
		if len(code) > 64 {
			return nil, validation("角色标识过长")
		}
		seen[code] = true
		out = append(out, code)
	}
	if len(out) == 0 {
		return nil, validation("至少需要选择一个角色")
	}
	return out, nil
}

func toUser(row userRecord, roles []Role) User {
	return User{
		ID: row.ID, Email: row.Email, DisplayName: row.DisplayName, Status: row.Status,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, Roles: roles,
	}
}

func hasAdminRole(roles []Role) bool {
	for _, role := range roles {
		if role.Scope == "admin" {
			return true
		}
	}
	return false
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func isUniqueError(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "unique") || strings.Contains(message, "duplicate key")
}

func newSessionToken() (string, string, error) {
	b := make([]byte, 32)
	if _, err := randRead(b); err != nil {
		return "", "", fmt.Errorf("generate session token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(b)
	return token, hashToken(token), nil
}

func newCSRFToken() (string, error) {
	b := make([]byte, 32)
	if _, err := randRead(b); err != nil {
		return "", fmt.Errorf("generate csrf token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func hashToken(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}

func CSRFTokensEqual(expected, supplied string) bool {
	if expected == "" || supplied == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(supplied)) == 1
}
