package basket

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"leboncoin/internal/api"
	"leboncoin/internal/auth"
	"leboncoin/internal/web"
)

// MaxQuantity est la quantité maximale d'un même produit dans le panier.
const MaxQuantity = 99

// Handler regroupe les routes HTTP du panier.
type Handler struct {
	store *Store
	// auth fournit le middleware RequireUser : le panier est celui de l'utilisateur connecté
	auth *auth.Handler
}

// NewHandler crée le Handler du panier.
func NewHandler(store *Store, authHandler *auth.Handler) *Handler {
	return &Handler{store: store, auth: authHandler}
}

// Routes enregistre les routes du panier. Elles sont réservées aux utilisateurs connectés
// et répondent toutes avec le panier à jour.
func (handler *Handler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/basket", handler.auth.RequireUser(handler.get))
	mux.HandleFunc("POST /api/basket/items", handler.auth.RequireUser(handler.add))
	mux.HandleFunc("PUT /api/basket/items/{id}", handler.auth.RequireUser(handler.update))
	mux.HandleFunc("DELETE /api/basket/items/{id}", handler.auth.RequireUser(handler.remove))
	mux.HandleFunc("DELETE /api/basket", handler.auth.RequireUser(handler.clear))
}

// get renvoie le panier de l'utilisateur connecté (il est créé s'il n'existe pas encore).
func (handler *Handler) get(w http.ResponseWriter, r *http.Request, user auth.User) {
	handler.respond(w, user, http.StatusOK)
}

// add ajoute un produit au panier.
func (handler *Handler) add(w http.ResponseWriter, r *http.Request, user auth.User) {
	var request api.AddToBasketRequest
	if err := web.ReadJSON(r, &request); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, "Requête invalide")
		return
	}

	if err := CheckQuantity(request.Quantity, 1); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, err.Error())
		return
	}

	err := handler.store.Add(user.ID, request.ProductID, request.Quantity)
	if !handler.done(w, err) {
		return
	}

	handler.respond(w, user, http.StatusOK)
}

// update change la quantité d'un produit du panier (0 le retire).
func (handler *Handler) update(w http.ResponseWriter, r *http.Request, user auth.User) {
	productID, ok := pathID(w, r)
	if !ok {
		return
	}

	var request api.UpdateBasketItemRequest
	if err := web.ReadJSON(r, &request); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, "Requête invalide")
		return
	}

	if err := CheckQuantity(request.Quantity, 0); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, err.Error())
		return
	}

	err := handler.store.SetQuantity(user.ID, productID, request.Quantity)
	if !handler.done(w, err) {
		return
	}

	handler.respond(w, user, http.StatusOK)
}

// remove retire un produit du panier.
func (handler *Handler) remove(w http.ResponseWriter, r *http.Request, user auth.User) {
	productID, ok := pathID(w, r)
	if !ok {
		return
	}

	err := handler.store.Remove(user.ID, productID)
	if !handler.done(w, err) {
		return
	}

	handler.respond(w, user, http.StatusOK)
}

// clear vide le panier.
func (handler *Handler) clear(w http.ResponseWriter, r *http.Request, user auth.User) {
	err := handler.store.Clear(user.ID)
	if !handler.done(w, err) {
		return
	}

	handler.respond(w, user, http.StatusOK)
}

// respond envoie le panier à jour de l'utilisateur.
func (handler *Handler) respond(w http.ResponseWriter, user auth.User, status int) {
	basket, err := handler.store.Get(user.ID)
	if err != nil {
		web.InternalError(w, err)
		return
	}

	web.WriteJSON(w, status, basket)
}

// done traite l'erreur d'une modification du panier. Retourne false quand la réponse est déjà envoyée.
func (handler *Handler) done(w http.ResponseWriter, err error) bool {
	switch {
	case err == nil:
		return true
	case errors.Is(err, ErrProductNotFound), errors.Is(err, ErrItemNotFound):
		web.WriteMessage(w, http.StatusNotFound, err.Error())
	default:
		web.InternalError(w, err)
	}

	return false
}

// CheckQuantity vérifie qu'une quantité est comprise entre min et MaxQuantity.
// min vaut 1 pour un ajout, et 0 pour une modification (0 retire le produit du panier).
func CheckQuantity(quantity, min int) error {
	if quantity < min || quantity > MaxQuantity {
		return fmt.Errorf("La quantité doit être comprise entre %d et %d", min, MaxQuantity)
	}

	return nil
}

// pathID lit l'identifiant du produit {id} dans le chemin et répond 400 s'il est invalide.
func pathID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		web.WriteMessage(w, http.StatusBadRequest, "Identifiant de produit invalide")
		return 0, false
	}

	return id, true
}
