package auth

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"leboncoin/internal/api"
	"leboncoin/internal/web"

	"golang.org/x/crypto/bcrypt"
)

// Routes de la gestion des utilisateurs, réservées aux administrateurs (voir RequireAdmin dans handler.go).
// Le paramètre "_ User" est l'administrateur connecté : "_" indique qu'on ne s'en sert pas dans la fonction.

// listUsers retourne la liste de tous les utilisateurs.
func (handler *Handler) listUsers(w http.ResponseWriter, r *http.Request, _ User) {
	users, err := handler.store.ListUsers()
	if err != nil {
		web.InternalError(w, err)
		return
	}

	// make avec une longueur 0 : une liste vide est envoyée en JSON comme [] et non comme null
	response := make([]api.User, 0, len(users))
	for _, user := range users {
		response = append(response, toAPIUser(user))
	}

	web.WriteJSON(w, http.StatusOK, response)
}

// createUser crée un compte déjà confirmé, client ou administrateur.
func (handler *Handler) createUser(w http.ResponseWriter, r *http.Request, _ User) {
	var request api.CreateUserRequest
	if err := web.ReadJSON(r, &request); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, "Requête invalide")
		return
	}

	email := normalizeEmail(request.Email)
	if err := validateAccount(email, request.Role); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, err.Error())
		return
	}

	if !validPassword(request.Password) {
		web.WriteMessage(w, http.StatusBadRequest, passwordRule())
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		web.InternalError(w, fmt.Errorf("hash du mot de passe : %w", err))
		return
	}

	user, err := handler.store.CreateConfirmedUser(email, string(hash), request.Role)
	if errors.Is(err, ErrEmailTaken) {
		web.WriteMessage(w, http.StatusConflict, "Un compte existe déjà avec cette adresse email")
		return
	}
	if err != nil {
		web.InternalError(w, err)
		return
	}

	web.WriteJSON(w, http.StatusCreated, toAPIUser(user))
}

// updateUser modifie l'email, le rôle et éventuellement le mot de passe d'un utilisateur.
func (handler *Handler) updateUser(w http.ResponseWriter, r *http.Request, admin User) {
	id, ok := otherUserID(w, r, admin)
	if !ok {
		return
	}

	var request api.UpdateUserRequest
	if err := web.ReadJSON(r, &request); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, "Requête invalide")
		return
	}

	email := normalizeEmail(request.Email)
	if err := validateAccount(email, request.Role); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, err.Error())
		return
	}

	// Mot de passe vide : on garde l'ancien
	hash := ""
	if request.Password != "" {
		if !validPassword(request.Password) {
			web.WriteMessage(w, http.StatusBadRequest, passwordRule())
			return
		}

		hashBytes, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
		if err != nil {
			web.InternalError(w, fmt.Errorf("hash du mot de passe : %w", err))
			return
		}
		hash = string(hashBytes)
	}

	user, err := handler.store.UpdateUser(id, email, request.Role, hash)
	if errors.Is(err, ErrUserNotFound) {
		web.WriteMessage(w, http.StatusNotFound, "Utilisateur introuvable")
		return
	}
	if errors.Is(err, ErrEmailTaken) {
		web.WriteMessage(w, http.StatusConflict, "Un compte existe déjà avec cette adresse email")
		return
	}
	if err != nil {
		web.InternalError(w, err)
		return
	}

	web.WriteJSON(w, http.StatusOK, toAPIUser(user))
}

// deleteUser supprime un utilisateur.
func (handler *Handler) deleteUser(w http.ResponseWriter, r *http.Request, admin User) {
	id, ok := otherUserID(w, r, admin)
	if !ok {
		return
	}

	err := handler.store.DeleteUser(id)
	if errors.Is(err, ErrUserNotFound) {
		web.WriteMessage(w, http.StatusNotFound, "Utilisateur introuvable")
		return
	}
	if err != nil {
		web.InternalError(w, err)
		return
	}

	web.WriteMessage(w, http.StatusOK, "Utilisateur supprimé")
}

// confirmUser confirme le compte d'un utilisateur à sa place (sans le code reçu par email).
func (handler *Handler) confirmUser(w http.ResponseWriter, r *http.Request, _ User) {
	id, err := pathID(r)
	if err != nil {
		web.WriteMessage(w, http.StatusBadRequest, "Identifiant invalide")
		return
	}

	err = handler.store.ConfirmUserByID(id)
	if errors.Is(err, ErrUserNotFound) {
		web.WriteMessage(w, http.StatusNotFound, "Utilisateur introuvable")
		return
	}
	if err != nil {
		web.InternalError(w, err)
		return
	}

	web.WriteMessage(w, http.StatusOK, "Compte confirmé")
}

// otherUserID lit l'identifiant de l'utilisateur dans le chemin et refuse que ce soit l'administrateur connecté :
// il ne doit pas pouvoir supprimer son propre compte ou se retirer ses droits par erreur.
// Retourne false (et a déjà répondu au client) si la requête doit s'arrêter.
func otherUserID(w http.ResponseWriter, r *http.Request, admin User) (int, bool) {
	id, err := pathID(r)
	if err != nil {
		web.WriteMessage(w, http.StatusBadRequest, "Identifiant invalide")
		return 0, false
	}

	if id == admin.ID {
		web.WriteMessage(w, http.StatusBadRequest, "Vous ne pouvez pas modifier ou supprimer votre propre compte")
		return 0, false
	}

	return id, true
}

// pathID lit l'identifiant {id} du chemin, par exemple 12 dans /api/admin/users/12.
func pathID(r *http.Request) (int, error) {
	// Hors cours : r.PathValue lit le paramètre {id} des routes Go 1.22 (module 10),
	// strconv.Atoi convertit un texte en entier (comme strconv.ParseFloat du module 8, mais pour un int).
	return strconv.Atoi(r.PathValue("id"))
}

// validateAccount vérifie l'email et le rôle d'un compte créé ou modifié par un administrateur.
func validateAccount(email, role string) error {
	if !validEmail(email) {
		return errors.New("Adresse email invalide")
	}

	if role != api.RoleClient && role != api.RoleAdmin {
		return errors.New("Rôle inconnu")
	}

	return nil
}

// toAPIUser convertit un utilisateur de la base en utilisateur envoyé en JSON (sans le hash du mot de passe).
func toAPIUser(user User) api.User {
	return api.User{
		ID:        user.ID,
		Email:     user.Email,
		Role:      user.Role,
		Confirmed: user.Confirmed,
	}
}
