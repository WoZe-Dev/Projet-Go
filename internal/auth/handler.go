package auth

import (
	"errors"
	"fmt"
	"net/http"
	// Hors cours : strings contient des fonctions pour manipuler du texte
	// (TrimSpace, ToLower, ToUpper, Count, Index, ContainsAny).
	"strings"

	"leboncoin/internal/api"
	"leboncoin/internal/mail"
	"leboncoin/internal/web"

	// Hors cours : bcrypt transforme un mot de passe en empreinte (hash) impossible à inverser.
	// On ne stocke jamais le mot de passe lui-même en base.
	"golang.org/x/crypto/bcrypt"
)

const (
	minPasswordLength = 8
	// bcrypt refuse les mots de passe de plus de 72 octets
	maxPasswordLength = 72
)

// Handler regroupe les routes HTTP de l'authentification.
type Handler struct {
	store  *Store
	mailer mail.Mailer
}

// NewHandler crée le Handler de l'authentification.
func NewHandler(store *Store, mailer mail.Mailer) *Handler {
	return &Handler{store: store, mailer: mailer}
}

// Routes enregistre les routes de l'authentification sur le routeur.
func (handler *Handler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/register", handler.register)
	mux.HandleFunc("POST /api/auth/confirm", handler.confirm)
	mux.HandleFunc("POST /api/auth/login", handler.login)
	mux.HandleFunc("POST /api/auth/logout", handler.logout)
	mux.HandleFunc("POST /api/auth/forgot-password", handler.forgotPassword)
	mux.HandleFunc("POST /api/auth/reset-password", handler.resetPassword)

	// Gestion des utilisateurs (administrateurs uniquement), voir admin.go
	mux.HandleFunc("GET /api/admin/users", handler.RequireAdmin(handler.listUsers))
	mux.HandleFunc("POST /api/admin/users", handler.RequireAdmin(handler.createUser))
	mux.HandleFunc("PUT /api/admin/users/{id}", handler.RequireAdmin(handler.updateUser))
	mux.HandleFunc("DELETE /api/admin/users/{id}", handler.RequireAdmin(handler.deleteUser))
	mux.HandleFunc("POST /api/admin/users/{id}/confirm", handler.RequireAdmin(handler.confirmUser))
}

// UserHandlerFunc est une route réservée aux utilisateurs connectés : elle reçoit en plus l'utilisateur connecté.
type UserHandlerFunc func(w http.ResponseWriter, r *http.Request, user User)

// AdminHandlerFunc est une route réservée aux administrateurs : elle reçoit en plus l'administrateur connecté.
type AdminHandlerFunc func(w http.ResponseWriter, r *http.Request, admin User)

// RequireUser protège une route : seul un utilisateur connecté (client ou administrateur) peut l'appeler.
// C'est un middleware : une closure (module 3) qui vérifie la session avant d'appeler next.
func (handler *Handler) RequireUser(next UserHandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := handler.store.FindUserByToken(web.BearerToken(r))
		if errors.Is(err, ErrUserNotFound) {
			web.WriteMessage(w, http.StatusUnauthorized, "Vous devez être connecté")
			return
		}
		if err != nil {
			web.InternalError(w, err)
			return
		}

		next(w, r, user)
	}
}

// RequireAdmin protège une route : seul un administrateur connecté peut l'appeler.
// Il réutilise RequireUser pour vérifier la session, puis vérifie le rôle.
func (handler *Handler) RequireAdmin(next AdminHandlerFunc) http.HandlerFunc {
	return handler.RequireUser(func(w http.ResponseWriter, r *http.Request, user User) {
		if user.Role != api.RoleAdmin {
			web.WriteMessage(w, http.StatusForbidden, "Action réservée aux administrateurs")
			return
		}

		next(w, r, user)
	})
}

// register crée un compte non confirmé et envoie le code de confirmation par email.
func (handler *Handler) register(w http.ResponseWriter, r *http.Request) {
	var request api.Credentials
	if err := web.ReadJSON(r, &request); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, "Requête invalide")
		return
	}

	email := normalizeEmail(request.Email)
	if !validEmail(email) {
		web.WriteMessage(w, http.StatusBadRequest, "Adresse email invalide")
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

	code := generateCode()

	err = handler.store.CreateUser(email, string(hash), code)
	if errors.Is(err, ErrEmailTaken) {
		web.WriteMessage(w, http.StatusConflict, "Un compte existe déjà avec cette adresse email")
		return
	}
	if err != nil {
		web.InternalError(w, err)
		return
	}

	body := fmt.Sprintf("Bonjour,\n\nBienvenue sur leboncoin ! Votre code de confirmation est : %s\n", code)
	if err := handler.mailer.Send(email, "leboncoin - Confirmez votre inscription", body); err != nil {
		web.InternalError(w, err)
		return
	}

	web.WriteMessage(w, http.StatusCreated, "Compte créé. Un code de confirmation a été envoyé par email")
}

// confirm confirme un compte avec le code reçu par email.
func (handler *Handler) confirm(w http.ResponseWriter, r *http.Request) {
	var request api.ConfirmRequest
	if err := web.ReadJSON(r, &request); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, "Requête invalide")
		return
	}

	err := handler.store.ConfirmUser(normalizeEmail(request.Email), normalizeCode(request.Code))
	if errors.Is(err, ErrInvalidCode) {
		web.WriteMessage(w, http.StatusBadRequest, "Code de confirmation invalide")
		return
	}
	if err != nil {
		web.InternalError(w, err)
		return
	}

	web.WriteMessage(w, http.StatusOK, "Compte confirmé. Vous pouvez vous connecter")
}

// login vérifie l'email et le mot de passe puis crée une session.
func (handler *Handler) login(w http.ResponseWriter, r *http.Request) {
	var request api.Credentials
	if err := web.ReadJSON(r, &request); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, "Requête invalide")
		return
	}

	user, err := handler.store.FindUserByEmail(normalizeEmail(request.Email))
	if errors.Is(err, ErrUserNotFound) {
		// Même message que pour un mauvais mot de passe : on ne révèle pas si l'email existe
		web.WriteMessage(w, http.StatusUnauthorized, "Email ou mot de passe incorrect")
		return
	}
	if err != nil {
		web.InternalError(w, err)
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.Password))
	if err != nil {
		web.WriteMessage(w, http.StatusUnauthorized, "Email ou mot de passe incorrect")
		return
	}

	if !user.Confirmed {
		web.WriteMessage(w, http.StatusForbidden, "Compte non confirmé : entrez le code reçu par email")
		return
	}

	token := generateToken()
	if err := handler.store.CreateSession(user.ID, token); err != nil {
		web.InternalError(w, err)
		return
	}

	web.WriteJSON(w, http.StatusOK, api.LoginResponse{Token: token, Role: user.Role})
}

// logout supprime la session dont le token est dans le header Authorization.
func (handler *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if err := handler.store.DeleteSession(web.BearerToken(r)); err != nil {
		web.InternalError(w, err)
		return
	}

	web.WriteMessage(w, http.StatusOK, "Vous êtes déconnecté")
}

// forgotPassword envoie un code de réinitialisation par email (sans être connecté).
func (handler *Handler) forgotPassword(w http.ResponseWriter, r *http.Request) {
	var request api.ForgotPasswordRequest
	if err := web.ReadJSON(r, &request); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, "Requête invalide")
		return
	}

	email := normalizeEmail(request.Email)
	code := generateCode()

	err := handler.store.SetResetCode(email, code)
	if err != nil && !errors.Is(err, ErrUserNotFound) {
		web.InternalError(w, err)
		return
	}

	if err == nil {
		body := fmt.Sprintf("Bonjour,\n\nVotre code de réinitialisation leboncoin est : %s\nIl est valable 15 minutes.\n", code)
		if err := handler.mailer.Send(email, "leboncoin - Réinitialisation de votre mot de passe", body); err != nil {
			web.InternalError(w, err)
			return
		}
	}

	// Même réponse que l'email existe ou non : on ne révèle pas quels emails ont un compte
	web.WriteMessage(w, http.StatusOK, "Si un compte existe avec cette adresse, un code a été envoyé par email")
}

// resetPassword remplace le mot de passe avec le code reçu par email.
func (handler *Handler) resetPassword(w http.ResponseWriter, r *http.Request) {
	var request api.ResetPasswordRequest
	if err := web.ReadJSON(r, &request); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, "Requête invalide")
		return
	}

	if !validPassword(request.NewPassword) {
		web.WriteMessage(w, http.StatusBadRequest, passwordRule())
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(request.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		web.InternalError(w, fmt.Errorf("hash du mot de passe : %w", err))
		return
	}

	err = handler.store.ResetPassword(normalizeEmail(request.Email), normalizeCode(request.Code), string(hash))
	if errors.Is(err, ErrInvalidCode) {
		web.WriteMessage(w, http.StatusBadRequest, "Code invalide ou expiré")
		return
	}
	if err != nil {
		web.InternalError(w, err)
		return
	}

	web.WriteMessage(w, http.StatusOK, "Mot de passe modifié. Vous pouvez vous connecter")
}

// normalizeEmail enlève les espaces autour et met en minuscules : "Alice@Mail.com " devient "alice@mail.com".
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// normalizeCode enlève les espaces autour et met en majuscules, comme les codes générés.
func normalizeCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

// validEmail vérifie qu'il y a un seul @, avec du texte avant et après, et aucun espace.
func validEmail(email string) bool {
	if strings.Count(email, "@") != 1 || strings.ContainsAny(email, " \t\r\n") {
		return false
	}

	at := strings.Index(email, "@")

	return at > 0 && at < len(email)-1
}

// validPassword vérifie la longueur du mot de passe.
func validPassword(password string) bool {
	return len(password) >= minPasswordLength && len(password) <= maxPasswordLength
}

// passwordRule retourne le message qui explique la règle des mots de passe.
func passwordRule() string {
	return fmt.Sprintf("Le mot de passe doit contenir entre %d et %d caractères", minPasswordLength, maxPasswordLength)
}
