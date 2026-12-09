package auth

const (
	RoleSuperAdmin = "superadmin"
	RoleUser       = "user"
)

// User representa um usuario sem expor hash de senha nem segredos.
type User struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	Email        string `json:"email"`
	Role         string `json:"role"`
	Blocked      bool   `json:"blocked"`
	CreatedAtUTC string `json:"created_at_utc"`
	UpdatedAtUTC string `json:"updated_at_utc"`
}

// Actor representa a identidade resolvida na requisicao atual.
type Actor struct {
	UserID    string `json:"user_id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	Blocked   bool   `json:"blocked"`
	LocalMode bool   `json:"local_mode"`
}

// IsSuperAdmin informa se o ator possui privilegios globais.
func (a Actor) IsSuperAdmin() bool {
	return a.Role == RoleSuperAdmin
}

type userRecord struct {
	User
	PasswordHash string `json:"password_hash"`
	APITokenHash string `json:"api_token_hash,omitempty"`
}
