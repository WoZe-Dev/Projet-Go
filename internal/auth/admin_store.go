package auth

import (
	"database/sql"
	"errors"
	"fmt"
)

// Requêtes SQL de la gestion des utilisateurs par les administrateurs.

// ListUsers retourne tous les utilisateurs, du plus ancien au plus récent.
func (store *Store) ListUsers() ([]User, error) {
	rows, err := store.db.Query(`SELECT id, email, role, confirmed FROM users ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("liste des utilisateurs : %w", err)
	}
	defer rows.Close()

	var users []User

	// Hors cours : rows.Next passe à la ligne suivante du résultat (false quand il n'y en a plus),
	// rows.Scan lit les colonnes de la ligne courante.
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Email, &user.Role, &user.Confirmed); err != nil {
			return nil, fmt.Errorf("lecture d'un utilisateur : %w", err)
		}
		users = append(users, user)
	}

	// rows.Err signale une erreur survenue pendant la lecture des lignes
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("liste des utilisateurs : %w", err)
	}

	return users, nil
}

// CreateConfirmedUser crée un compte déjà confirmé : un compte créé par un administrateur n'a pas besoin de code.
func (store *Store) CreateConfirmedUser(email, passwordHash, role string) (User, error) {
	user := User{Email: email, Role: role, Confirmed: true}

	// ON CONFLICT DO NOTHING : si l'email existe déjà, rien n'est inséré et aucune ligne n'est renvoyée
	err := store.db.QueryRow(
		`INSERT INTO users (email, password_hash, role, confirmed) VALUES ($1, $2, $3, TRUE)
		ON CONFLICT (email) DO NOTHING
		RETURNING id`,
		email, passwordHash, role,
	).Scan(&user.ID)

	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrEmailTaken
	}
	if err != nil {
		return User{}, fmt.Errorf("création de l'utilisateur : %w", err)
	}

	return user, nil
}

// UpdateUser modifie l'email et le rôle d'un utilisateur, et son mot de passe si passwordHash n'est pas vide.
// Quand le mot de passe change, les sessions de l'utilisateur sont supprimées : il doit se reconnecter.
func (store *Store) UpdateUser(id int, email, role, passwordHash string) (User, error) {
	// L'email doit rester unique : on vérifie qu'aucun autre utilisateur ne l'a déjà
	var otherID int
	err := store.db.QueryRow(`SELECT id FROM users WHERE email = $1 AND id <> $2`, email, id).Scan(&otherID)
	if err == nil {
		return User{}, ErrEmailTaken
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return User{}, fmt.Errorf("vérification de l'email : %w", err)
	}

	user := User{ID: id}

	err = store.db.QueryRow(
		`UPDATE users SET email = $2, role = $3,
		password_hash = CASE WHEN $4 = '' THEN password_hash ELSE $4 END
		WHERE id = $1
		RETURNING email, role, confirmed`,
		id, email, role, passwordHash,
	).Scan(&user.Email, &user.Role, &user.Confirmed)

	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("modification de l'utilisateur : %w", err)
	}

	if passwordHash != "" {
		if _, err := store.db.Exec(`DELETE FROM sessions WHERE user_id = $1`, id); err != nil {
			return User{}, fmt.Errorf("suppression des sessions : %w", err)
		}
	}

	return user, nil
}

// DeleteUser supprime un utilisateur. Ses sessions sont supprimées avec lui (ON DELETE CASCADE dans init.sql).
func (store *Store) DeleteUser(id int) error {
	result, err := store.db.Exec(`DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("suppression de l'utilisateur : %w", err)
	}

	return checkOneRow(result, ErrUserNotFound)
}

// ConfirmUserByID confirme un compte sans code (action d'un administrateur).
func (store *Store) ConfirmUserByID(id int) error {
	result, err := store.db.Exec(
		`UPDATE users SET confirmed = TRUE, confirmation_code = NULL WHERE id = $1`,
		id,
	)
	if err != nil {
		return fmt.Errorf("confirmation de l'utilisateur : %w", err)
	}

	return checkOneRow(result, ErrUserNotFound)
}
