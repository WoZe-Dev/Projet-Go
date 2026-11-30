package product

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"leboncoin/internal/api"
)

// SessionStore vérifie le token de session envoyé dans le header Authorization.
type SessionStore interface {
	FindUserIDByToken(token string) (int, error)
}

// Handler regroupe les routes HTTP des produits.
type Handler struct {
	store    *Store
	sessions SessionStore
}

// NewHandler crée le Handler des produits.
func NewHandler(store *Store, sessions SessionStore) *Handler {
	return &Handler{store: store, sessions: sessions}
}

// Routes enregistre les routes des produits sur le routeur.
func (handler *Handler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/products", handler.list)
	mux.HandleFunc("GET /api/products/{id}", handler.get)
	mux.HandleFunc("POST /api/products", handler.create)
	mux.HandleFunc("DELETE /api/products/{id}", handler.delete)
}

// list renvoie la liste de toutes les annonces.
func (handler *Handler) list(w http.ResponseWriter, r *http.Request) {
	products, err := handler.store.List()
	if err != nil {
		internalError(w, err)
		return
	}

	response := make([]api.Product, 0, len(products))
	for _, p := range products {
		response = append(response, p.ToAPI())
	}

	writeJSON(w, http.StatusOK, response)
}

// get renvoie la fiche d'un produit à partir de son identifiant.
func (handler *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeMessage(w, http.StatusBadRequest, "Identifiant de produit invalide")
		return
	}

	p, err := handler.store.FindByID(id)
	if errors.Is(err, ErrNotFound) {
		writeMessage(w, http.StatusNotFound, "Produit introuvable")
		return
	}
	if err != nil {
		internalError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, p.ToAPI())
}

// create enregistre une nouvelle annonce pour l'utilisateur connecté.
func (handler *Handler) create(w http.ResponseWriter, r *http.Request) {
	userID, ok := handler.authenticatedUserID(w, r)
	if !ok {
		return
	}

	var request api.CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeMessage(w, http.StatusBadRequest, "Requête invalide")
		return
	}

	p := New(
		request.Title,
		request.Description,
		request.Price,
		request.Category,
		request.Condition,
		request.Location,
		userID,
	)
	if err := p.Validate(); err != nil {
		writeMessage(w, http.StatusBadRequest, err.Error())
		return
	}

	created, err := handler.store.Create(p)
	if err != nil {
		internalError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, created.ToAPI())
}

// delete supprime une annonce appartenant à l'utilisateur connecté.
func (handler *Handler) delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := handler.authenticatedUserID(w, r)
	if !ok {
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeMessage(w, http.StatusBadRequest, "Identifiant de produit invalide")
		return
	}

	err = handler.store.Delete(id, userID)
	if errors.Is(err, ErrNotFound) {
		writeMessage(w, http.StatusNotFound, "Produit introuvable ou non autorisé")
		return
	}
	if err != nil {
		internalError(w, err)
		return
	}

	writeMessage(w, http.StatusOK, "Annonce supprimée")
}

// authenticatedUserID extrait le Bearer token et retourne l'ID de l'utilisateur connecté.
func (handler *Handler) authenticatedUserID(w http.ResponseWriter, r *http.Request) (int, bool) {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	userID, err := handler.sessions.FindUserIDByToken(token)
	if err != nil {
		writeMessage(w, http.StatusUnauthorized, "Connexion requise")
		return 0, false
	}

	return userID, true
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("écriture de la réponse : %v", err)
	}
}

func writeMessage(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, api.MessageResponse{Message: message})
}

func internalError(w http.ResponseWriter, err error) {
	log.Printf("erreur interne : %v", err)
	writeMessage(w, http.StatusInternalServerError, "Erreur interne du serveur")
}
