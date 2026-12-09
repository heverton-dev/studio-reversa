package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"studio-reversa/internal/platform/errs"
)

const (
	pbkdf2Iterations = 120000
	pbkdf2KeyLen     = 32
	usersFileName    = "users.json"
	dockerSecretPath = "/run/secrets/studio_reversa_admin_bootstrap"
)

var reUsernameValido = regexp.MustCompile(`^[a-zA-Z0-9._-]{3,32}$`)

// Store persiste usuarios em DATA_DIR/users.json com isolamento via os.OpenRoot.
type Store struct {
	mu      sync.RWMutex
	dataDir string
}

// NewStore inicializa o armazenamento de usuarios e aplica bootstrap opcional via Docker Secret se vazio.
func NewStore(dataDir string) (*Store, error) {
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, err
	}
	s := &Store{dataDir: dataDir}
	s.tryDockerSecretBootstrap()
	return s, nil
}

func (s *Store) tryDockerSecretBootstrap() {
	raw, err := os.ReadFile(dockerSecretPath)
	if err != nil || len(raw) == 0 {
		return
	}
	var payload struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return
	}
	_, _ = s.BootstrapSuperAdmin(payload.Username, payload.Email, payload.Password)
}

// Count retorna o total de usuarios cadastrados.
func (s *Store) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	recs, err := s.loadLocked()
	if err != nil {
		return 0
	}
	return len(recs)
}

// HasAnySuperAdmin indica se ja existe ao menos um superadmin cadastrado.
func (s *Store) HasAnySuperAdmin() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	recs, err := s.loadLocked()
	if err != nil {
		return false
	}
	for _, r := range recs {
		if r.Role == RoleSuperAdmin {
			return true
		}
	}
	return false
}

// BootstrapSuperAdmin cria o primeiro superadmin apenas quando ainda nao existe nenhum superadmin.
func (s *Store) BootstrapSuperAdmin(username, email, password string) (User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	recs, err := s.loadLocked()
	if err != nil {
		return User{}, err
	}
	for _, r := range recs {
		if r.Role == RoleSuperAdmin {
			return User{}, fmt.Errorf("superadmin ja configurado: %w", errs.ErrForbidden)
		}
	}
	return s.createLocked(recs, username, email, password, RoleSuperAdmin)
}

// CreateUser cria um novo usuario com papel validado.
func (s *Store) CreateUser(username, email, password, role string) (User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	recs, err := s.loadLocked()
	if err != nil {
		return User{}, err
	}
	return s.createLocked(recs, username, email, password, role)
}

func (s *Store) createLocked(recs map[string]userRecord, username, email, password, role string) (User, error) {
	uname := strings.TrimSpace(username)
	mail := strings.ToLower(strings.TrimSpace(email))
	if !reUsernameValido.MatchString(uname) {
		return User{}, fmt.Errorf("usuario deve ter 3-32 caracteres (letras, numeros, . _ -): %w", errs.ErrValidation)
	}
	if !strings.Contains(mail, "@") || len(mail) < 5 || len(mail) > 120 {
		return User{}, fmt.Errorf("e-mail invalido: %w", errs.ErrValidation)
	}
	if len(password) < 10 {
		return User{}, fmt.Errorf("senha deve ter no minimo 10 caracteres: %w", errs.ErrValidation)
	}
	if role != RoleSuperAdmin && role != RoleUser {
		role = RoleUser
	}

	for _, r := range recs {
		if strings.EqualFold(r.Username, uname) {
			return User{}, fmt.Errorf("nome de usuario ja cadastrado: %w", errs.ErrConflict)
		}
		if strings.EqualFold(r.Email, mail) {
			return User{}, fmt.Errorf("e-mail ja cadastrado: %w", errs.ErrConflict)
		}
	}

	hash, err := hashPassword(password)
	if err != nil {
		return User{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	rec := userRecord{
		User: User{
			ID:           newRandomID("usr"),
			Username:     uname,
			Email:        mail,
			Role:         role,
			Blocked:      false,
			CreatedAtUTC: now,
			UpdatedAtUTC: now,
		},
		PasswordHash: hash,
	}
	recs[rec.ID] = rec
	if err := s.writeLocked(recs); err != nil {
		return User{}, err
	}
	return rec.User, nil
}

// Authenticate valida credenciais por e-mail ou username e bloqueia acesso de contas suspensas.
func (s *Store) Authenticate(identifier, password string) (User, error) {
	idClean := strings.TrimSpace(identifier)
	if idClean == "" || password == "" {
		return User{}, fmt.Errorf("credenciais invalidas: %w", errs.ErrUnauthorized)
	}

	s.mu.RLock()
	recs, err := s.loadLocked()
	s.mu.RUnlock()
	if err != nil {
		return User{}, fmt.Errorf("credenciais invalidas: %w", errs.ErrUnauthorized)
	}

	for _, rec := range recs {
		if strings.EqualFold(rec.Email, idClean) || strings.EqualFold(rec.Username, idClean) {
			if !verifyPassword(password, rec.PasswordHash) {
				return User{}, fmt.Errorf("credenciais invalidas: %w", errs.ErrUnauthorized)
			}
			if rec.Blocked {
				return User{}, fmt.Errorf("conta bloqueada pelo administrador: %w", errs.ErrForbidden)
			}
			return rec.User, nil
		}
	}
	return User{}, fmt.Errorf("credenciais invalidas: %w", errs.ErrUnauthorized)
}

// GetByID retorna o usuario pelo ID.
func (s *Store) GetByID(id string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	recs, err := s.loadLocked()
	if err != nil {
		return User{}, errs.ErrNotFound
	}
	rec, ok := recs[id]
	if !ok {
		return User{}, errs.ErrNotFound
	}
	return rec.User, nil
}

// ListUsers lista todos os usuarios sem hashes nem tokens.
func (s *Store) ListUsers() ([]User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	recs, err := s.loadLocked()
	if err != nil {
		return nil, err
	}
	out := make([]User, 0, len(recs))
	for _, r := range recs {
		out = append(out, r.User)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Role != out[j].Role {
			return out[i].Role == RoleSuperAdmin
		}
		return out[i].CreatedAtUTC < out[j].CreatedAtUTC
	})
	return out, nil
}

// SetBlocked altera o estado de bloqueio protegendo o proprio superadmin e o ultimo superadmin ativo.
func (s *Store) SetBlocked(actorID, targetID string, blocked bool) (User, error) {
	if actorID == targetID && blocked {
		return User{}, fmt.Errorf("nao e possivel bloquear a propria conta: %w", errs.ErrConflict)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	recs, err := s.loadLocked()
	if err != nil {
		return User{}, err
	}
	rec, ok := recs[targetID]
	if !ok {
		return User{}, fmt.Errorf("usuario nao encontrado: %w", errs.ErrNotFound)
	}

	if blocked && rec.Role == RoleSuperAdmin {
		ativos := 0
		for _, r := range recs {
			if r.Role == RoleSuperAdmin && !r.Blocked {
				ativos++
			}
		}
		if ativos <= 1 {
			return User{}, fmt.Errorf("nao e possivel bloquear o ultimo superadmin ativo: %w", errs.ErrConflict)
		}
	}

	rec.Blocked = blocked
	rec.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
	recs[targetID] = rec
	if err := s.writeLocked(recs); err != nil {
		return User{}, err
	}
	return rec.User, nil
}

// ResetPassword redefine a senha de um usuario existente.
func (s *Store) ResetPassword(targetID, newPassword string) error {
	if len(newPassword) < 10 {
		return fmt.Errorf("nova senha deve ter no minimo 10 caracteres: %w", errs.ErrValidation)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	recs, err := s.loadLocked()
	if err != nil {
		return err
	}
	rec, ok := recs[targetID]
	if !ok {
		return fmt.Errorf("usuario nao encontrado: %w", errs.ErrNotFound)
	}
	hash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}
	rec.PasswordHash = hash
	rec.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
	recs[targetID] = rec
	return s.writeLocked(recs)
}

// RotateAPIToken gera um token Bearer pessoal para uso no MCP/CLI e persiste apenas seu hash SHA-256.
func (s *Store) RotateAPIToken(userID string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	recs, err := s.loadLocked()
	if err != nil {
		return "", err
	}
	rec, ok := recs[userID]
	if !ok {
		return "", fmt.Errorf("usuario nao encontrado: %w", errs.ErrNotFound)
	}
	var raw [24]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	token := "srk_" + hex.EncodeToString(raw[:])
	rec.APITokenHash = sha256Hex(token)
	rec.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
	recs[userID] = rec
	if err := s.writeLocked(recs); err != nil {
		return "", err
	}
	return token, nil
}

// AuthenticateAPIToken valida um token Bearer contra os hashes persistidos.
func (s *Store) AuthenticateAPIToken(rawToken string) (User, error) {
	clean := strings.TrimSpace(rawToken)
	if clean == "" {
		return User{}, fmt.Errorf("token ausente: %w", errs.ErrUnauthorized)
	}
	targetHash := sha256Hex(clean)

	s.mu.RLock()
	recs, err := s.loadLocked()
	s.mu.RUnlock()
	if err != nil {
		return User{}, fmt.Errorf("token invalido: %w", errs.ErrUnauthorized)
	}

	for _, rec := range recs {
		if rec.APITokenHash == "" {
			continue
		}
		if subtle.ConstantTimeCompare([]byte(rec.APITokenHash), []byte(targetHash)) == 1 {
			if rec.Blocked {
				return User{}, fmt.Errorf("conta bloqueada pelo administrador: %w", errs.ErrForbidden)
			}
			return rec.User, nil
		}
	}
	return User{}, fmt.Errorf("token invalido: %w", errs.ErrUnauthorized)
}

func (s *Store) loadLocked() (map[string]userRecord, error) {
	root, err := os.OpenRoot(s.dataDir)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	f, err := root.Open(usersFileName)
	if err != nil {
		return make(map[string]userRecord), nil
	}
	defer f.Close()

	var recs map[string]userRecord
	if err := json.NewDecoder(f).Decode(&recs); err != nil {
		return make(map[string]userRecord), nil
	}
	if recs == nil {
		recs = make(map[string]userRecord)
	}
	return recs, nil
}

func (s *Store) writeLocked(recs map[string]userRecord) error {
	root, err := os.OpenRoot(s.dataDir)
	if err != nil {
		return err
	}
	defer root.Close()

	data, err := json.MarshalIndent(recs, "", "  ")
	if err != nil {
		return err
	}
	tmpName := usersFileName + ".tmp"
	f, err := root.OpenFile(tmpName, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	destPath := filepath.Join(s.dataDir, usersFileName)
	if err := os.Rename(filepath.Join(s.dataDir, tmpName), destPath); err != nil {
		return err
	}
	_ = os.Chmod(destPath, 0o600)
	return nil
}

func hashPassword(password string) (string, error) {
	var salt [16]byte
	if _, err := rand.Read(salt[:]); err != nil {
		return "", err
	}
	dk, err := pbkdf2.Key(sha256.New, password, salt[:], pbkdf2Iterations, pbkdf2KeyLen)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("pbkdf2_sha256$%d$%s$%s", pbkdf2Iterations, hex.EncodeToString(salt[:]), hex.EncodeToString(dk)), nil
}

func verifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2_sha256" {
		return false
	}
	iter, err := strconv.Atoi(parts[1])
	if err != nil || iter < 10000 {
		return false
	}
	salt, err := hex.DecodeString(parts[2])
	if err != nil {
		return false
	}
	wantDK, err := hex.DecodeString(parts[3])
	if err != nil {
		return false
	}
	gotDK, err := pbkdf2.Key(sha256.New, password, salt, iter, len(wantDK))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(gotDK, wantDK) == 1
}

func sha256Hex(v string) string {
	sum := sha256.Sum256([]byte(v))
	return hex.EncodeToString(sum[:])
}

func newRandomID(prefix string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("%s-%s", prefix, hex.EncodeToString(b[:]))
}
