package order

import (
	"errors"
	"net/http"
	"strings"

	"leboncoin/internal/api"
	"leboncoin/internal/auth"
	"leboncoin/internal/web"
)

// Handler regroupe les routes HTTP des commandes.
type Handler struct {
	store *Store
	// auth fournit les middlewares RequireUser et RequireAdmin
	auth *auth.Handler
}

// NewHandler crée le Handler des commandes.
func NewHandler(store *Store, authHandler *auth.Handler) *Handler {
	return &Handler{store: store, auth: authHandler}
}

// Routes enregistre les routes des commandes sur le routeur.
func (handler *Handler) Routes(mux *http.ServeMux) {
	// Client connecté : uniquement ses propres commandes
	mux.HandleFunc("GET /api/orders", handler.auth.RequireUser(handler.listMine))
	mux.HandleFunc("GET /api/orders/{reference}", handler.auth.RequireUser(handler.getMine))

	// Gestion des commandes (administrateurs uniquement)
	mux.HandleFunc("GET /api/admin/orders", handler.auth.RequireAdmin(handler.listAll))
	mux.HandleFunc("GET /api/admin/orders/{reference}", handler.auth.RequireAdmin(handler.get))
	mux.HandleFunc("POST /api/admin/orders", handler.auth.RequireAdmin(handler.create))
	mux.HandleFunc("PATCH /api/admin/orders/{reference}/status", handler.auth.RequireAdmin(handler.updateStatus))
}

// listMine retourne les commandes de l'utilisateur connecté.
func (handler *Handler) listMine(w http.ResponseWriter, r *http.Request, user auth.User) {
	orders, err := handler.store.ListByUser(user.ID)
	if err != nil {
		web.InternalError(w, err)
		return
	}

	writeOrders(w, orders)
}

// getMine retourne une commande de l'utilisateur connecté.
func (handler *Handler) getMine(w http.ResponseWriter, r *http.Request, user auth.User) {
	order, err := handler.store.FindByReference(pathReference(r))

	// La commande d'un autre client est traitée comme introuvable : on ne révèle pas qu'elle existe
	if errors.Is(err, ErrOrderNotFound) || (err == nil && order.UserID != user.ID) {
		web.WriteMessage(w, http.StatusNotFound, ErrOrderNotFound.Error())
		return
	}
	if err != nil {
		web.InternalError(w, err)
		return
	}

	web.WriteJSON(w, http.StatusOK, order.ToAPI())
}

// listAll retourne toutes les commandes (administrateur).
// Le paramètre "_ auth.User" est l'administrateur connecté : "_" indique qu'on ne s'en sert pas.
func (handler *Handler) listAll(w http.ResponseWriter, r *http.Request, _ auth.User) {
	orders, err := handler.store.ListAll()
	if err != nil {
		web.InternalError(w, err)
		return
	}

	writeOrders(w, orders)
}

// get retourne n'importe quelle commande (administrateur).
func (handler *Handler) get(w http.ResponseWriter, r *http.Request, _ auth.User) {
	order, err := handler.store.FindByReference(pathReference(r))
	if errors.Is(err, ErrOrderNotFound) {
		web.WriteMessage(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		web.InternalError(w, err)
		return
	}

	web.WriteJSON(w, http.StatusOK, order.ToAPI())
}

// create crée une commande "en attente" au nom d'un client, avec un ou plusieurs produits (administrateur).
func (handler *Handler) create(w http.ResponseWriter, r *http.Request, _ auth.User) {
	var request api.CreateOrderRequest
	if err := web.ReadJSON(r, &request); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, "Requête invalide")
		return
	}

	lines, err := NormalizeLines(request.Lines)
	if err != nil {
		web.WriteMessage(w, http.StatusBadRequest, err.Error())
		return
	}

	order, err := handler.store.Create(request.UserID, lines, api.StatusPending)
	if errors.Is(err, ErrUserNotFound) || errors.Is(err, ErrProductNotFound) {
		web.WriteMessage(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		web.InternalError(w, err)
		return
	}

	web.WriteJSON(w, http.StatusCreated, order.ToAPI())
}

// updateStatus change le statut d'une commande (administrateur). Une annulation demande une raison.
func (handler *Handler) updateStatus(w http.ResponseWriter, r *http.Request, _ auth.User) {
	var request api.UpdateOrderStatusRequest
	if err := web.ReadJSON(r, &request); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, "Requête invalide")
		return
	}

	order, err := handler.store.FindByReference(pathReference(r))
	if errors.Is(err, ErrOrderNotFound) {
		web.WriteMessage(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		web.InternalError(w, err)
		return
	}

	if err := checkStatusChange(order.Status, request.Status, request.Reason); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, err.Error())
		return
	}

	// La raison n'est gardée que pour une annulation
	cancelReason := ""
	if request.Status == api.StatusCancelled {
		cancelReason = strings.TrimSpace(request.Reason)
	}

	if err := handler.store.UpdateStatus(order.ID, request.Status, cancelReason); err != nil {
		web.InternalError(w, err)
		return
	}

	order.Status = request.Status
	order.CancelReason = cancelReason

	web.WriteJSON(w, http.StatusOK, order.ToAPI())
}

// writeOrders envoie une liste de commandes en JSON.
func writeOrders(w http.ResponseWriter, orders []Order) {
	// make avec une longueur 0 : une liste vide est envoyée en JSON comme [] et non comme null
	response := make([]api.Order, 0, len(orders))
	for _, order := range orders {
		response = append(response, order.ToAPI())
	}

	web.WriteJSON(w, http.StatusOK, response)
}

// pathReference lit l'identifiant métier {reference} du chemin, par exemple CMD-1F2S8B dans /api/orders/CMD-1F2S8B.
// Il est mis en majuscules pour accepter aussi "cmd-1f2s8b".
func pathReference(r *http.Request) string {
	// Hors cours : r.PathValue lit le paramètre {reference} des routes Go 1.22 (module 10).
	return strings.ToUpper(strings.TrimSpace(r.PathValue("reference")))
}
