package api

// User est un utilisateur tel qu'il est affiché aux administrateurs (sans son mot de passe).
type User struct {
	ID        int    `json:"id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	Confirmed bool   `json:"confirmed"`
}

// CreateUserRequest est envoyé par un administrateur pour créer un compte.
type CreateUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

// UpdateUserRequest est envoyé par un administrateur pour modifier un compte.
type UpdateUserRequest struct {
	Email    string `json:"email"`
	Role     string `json:"role"`
	Password string `json:"password"` // vide : le mot de passe ne change pas
}
