package product

import (
	"errors"
	"net/http"
	"strconv"

	"leboncoin/internal/api"
	"leboncoin/internal/auth"
	"leboncoin/internal/web"
)

// Handler regroupe les routes HTTP des produits.
type Handler struct {
	store *Store
	// auth fournit les middlewares RequireUser et RequireAdmin
	auth *auth.Handler
}

// NewHandler crée le Handler des produits.
func NewHandler(store *Store, authHandler *auth.Handler) *Handler {
	return &Handler{store: store, auth: authHandler}
}

// Routes enregistre les routes des produits sur le routeur.
func (handler *Handler) Routes(mux *http.ServeMux) {
	// Consultation publique et actions d'un utilisateur connecté
	mux.HandleFunc("GET /api/products", handler.list)
	mux.HandleFunc("POST /api/products/search", handler.search)
	mux.HandleFunc("GET /api/products/{id}", handler.get)
	mux.HandleFunc("POST /api/products", handler.auth.RequireUser(handler.create))
	mux.HandleFunc("DELETE /api/products/{id}", handler.auth.RequireUser(handler.delete))

	// Gestion des produits (administrateurs uniquement)
	mux.HandleFunc("GET /api/admin/products", handler.auth.RequireAdmin(handler.adminList))
	mux.HandleFunc("GET /api/admin/products/{id}", handler.auth.RequireAdmin(handler.adminGet))
	mux.HandleFunc("POST /api/admin/products", handler.auth.RequireAdmin(handler.create))
	mux.HandleFunc("PUT /api/admin/products/{id}", handler.auth.RequireAdmin(handler.adminUpdate))
	mux.HandleFunc("DELETE /api/admin/products/{id}", handler.auth.RequireAdmin(handler.adminDelete))
}

// list renvoie la liste de toutes les annonces.
func (handler *Handler) list(w http.ResponseWriter, r *http.Request) {
	products, err := handler.store.List()
	if err != nil {
		web.InternalError(w, err)
		return
	}

	// make avec une longueur 0 : une liste vide est envoyée en JSON comme [] et non comme null
	response := make([]api.Product, 0, len(products))
	for _, p := range products {
		response = append(response, p.ToAPI())
	}

	web.WriteJSON(w, http.StatusOK, response)
}

// search renvoie les annonces qui respectent les critères envoyés en JSON (nom, description,
// catégorie, prix HT et prix TTC). La route est publique : un visiteur peut aussi chercher.
func (handler *Handler) search(w http.ResponseWriter, r *http.Request) {
	var search api.ProductSearch
	if err := web.ReadJSON(r, &search); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, "Requête invalide")
		return
	}

	if err := ValidateSearch(search); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, err.Error())
		return
	}

	products, err := handler.store.Search(search)
	if err != nil {
		web.InternalError(w, err)
		return
	}

	response := make([]api.Product, 0, len(products))
	for _, p := range products {
		response = append(response, p.ToAPI())
	}

	web.WriteJSON(w, http.StatusOK, response)
}

// get renvoie la fiche d'un produit à partir de son identifiant.
func (handler *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	p, err := handler.store.FindByID(id)
	if errors.Is(err, ErrNotFound) {
		web.WriteMessage(w, http.StatusNotFound, "Produit introuvable")
		return
	}
	if err != nil {
		web.InternalError(w, err)
		return
	}

	web.WriteJSON(w, http.StatusOK, p.ToAPI())
}

// create enregistre une nouvelle annonce pour l'utilisateur connecté (client ou administrateur).
func (handler *Handler) create(w http.ResponseWriter, r *http.Request, user auth.User) {
	var request api.CreateProductRequest
	if err := web.ReadJSON(r, &request); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, "Requête invalide")
		return
	}

	p := New(
		request.Title,
		request.Description,
		request.Price,
		request.Category,
		request.Condition,
		request.Location,
		user.ID,
	)
	if err := p.Validate(); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, err.Error())
		return
	}

	created, err := handler.store.Create(p)
	if err != nil {
		web.InternalError(w, err)
		return
	}

	web.WriteJSON(w, http.StatusCreated, created.ToAPI())
}

// delete supprime une annonce appartenant à l'utilisateur connecté.
func (handler *Handler) delete(w http.ResponseWriter, r *http.Request, user auth.User) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	err := handler.store.Delete(id, user.ID)
	if errors.Is(err, ErrNotFound) {
		web.WriteMessage(w, http.StatusNotFound, "Produit introuvable ou non autorisé")
		return
	}
	if err != nil {
		web.InternalError(w, err)
		return
	}

	web.WriteMessage(w, http.StatusOK, "Annonce supprimée")
}

// adminList renvoie la liste de tous les produits (administrateur).
func (handler *Handler) adminList(w http.ResponseWriter, r *http.Request, _ auth.User) {
	handler.list(w, r)
}

// adminGet renvoie la fiche d'un produit (administrateur).
func (handler *Handler) adminGet(w http.ResponseWriter, r *http.Request, _ auth.User) {
	handler.get(w, r)
}

// adminUpdate modifie un produit existant (administrateur).
func (handler *Handler) adminUpdate(w http.ResponseWriter, r *http.Request, _ auth.User) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	var request api.UpdateProductRequest
	if err := web.ReadJSON(r, &request); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, "Requête invalide")
		return
	}

	p := New(
		request.Title,
		request.Description,
		request.Price,
		request.Category,
		request.Condition,
		request.Location,
		0,
	)
	if err := p.Validate(); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, err.Error())
		return
	}

	updated, err := handler.store.Update(id, p)
	if errors.Is(err, ErrNotFound) {
		web.WriteMessage(w, http.StatusNotFound, "Produit introuvable")
		return
	}
	if err != nil {
		web.InternalError(w, err)
		return
	}

	web.WriteJSON(w, http.StatusOK, updated.ToAPI())
}

// adminDelete supprime n'importe quel produit (administrateur).
func (handler *Handler) adminDelete(w http.ResponseWriter, r *http.Request, _ auth.User) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	err := handler.store.DeleteByID(id)
	if errors.Is(err, ErrNotFound) {
		web.WriteMessage(w, http.StatusNotFound, "Produit introuvable")
		return
	}
	if err != nil {
		web.InternalError(w, err)
		return
	}

	web.WriteMessage(w, http.StatusOK, "Produit supprimé")
}

// pathID lit l'identifiant {id} du chemin et répond 400 s'il est invalide.
func pathID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		web.WriteMessage(w, http.StatusBadRequest, "Identifiant de produit invalide")
		return 0, false
	}

	return id, true
}
