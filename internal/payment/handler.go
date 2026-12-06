// Package payment gère le paiement par carte bancaire. Un paiement accepté transforme le panier
// enregistré en commande au statut "payé", ou fait passer une commande "en attente" au statut "payé".
// Les informations de la carte sont seulement vérifiées : elles ne sont jamais enregistrées.
package payment

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"leboncoin/internal/api"
	"leboncoin/internal/auth"
	"leboncoin/internal/card"
	"leboncoin/internal/order"
	"leboncoin/internal/web"
)

// declinedCard est une carte de test refusée par la "banque", pour montrer un paiement refusé.
// Toutes les autres cartes valides sont acceptées.
const declinedCard = "4000000000000002"

// ErrDeclined est envoyé quand la banque refuse le paiement.
var ErrDeclined = errors.New("Paiement refusé par la banque")

// Handler regroupe les routes du paiement.
type Handler struct {
	orders *order.Store
	// auth fournit le middleware RequireUser
	auth *auth.Handler
}

// NewHandler crée le Handler du paiement.
func NewHandler(orders *order.Store, authHandler *auth.Handler) *Handler {
	return &Handler{orders: orders, auth: authHandler}
}

// Routes enregistre les routes du paiement sur le routeur.
func (handler *Handler) Routes(mux *http.ServeMux) {
	// Payer le panier enregistré : crée une commande payée et vide le panier
	mux.HandleFunc("POST /api/basket/payment", handler.auth.RequireUser(handler.payBasket))
	// Payer une commande "en attente" créée par un administrateur
	mux.HandleFunc("POST /api/orders/{reference}/payment", handler.auth.RequireUser(handler.payOrder))
}

// payBasket vérifie la carte puis crée une commande "payé" avec le contenu du panier de l'utilisateur connecté.
func (handler *Handler) payBasket(w http.ResponseWriter, r *http.Request, user auth.User) {
	var request api.PayBasketRequest
	if err := web.ReadJSON(r, &request); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, "Requête invalide")
		return
	}

	if !checkCard(w, request.Card) {
		return
	}

	// La commande est créée et le panier vidé dans une seule transaction (voir order.Store.PayBasket)
	paid, err := handler.orders.PayBasket(user.ID, request.Total)
	switch {
	case errors.Is(err, order.ErrEmptyBasket):
		web.WriteMessage(w, http.StatusBadRequest, err.Error())
		return
	case errors.Is(err, order.ErrBasketChanged):
		// 409 Conflict : le panier ne correspond plus au total que le client a accepté de payer
		web.WriteMessage(w, http.StatusConflict, err.Error())
		return
	case err != nil:
		web.InternalError(w, err)
		return
	}

	web.WriteJSON(w, http.StatusCreated, paid.ToAPI())
}

// payOrder vérifie la carte puis passe une commande "en attente" de l'utilisateur connecté au statut "payé".
func (handler *Handler) payOrder(w http.ResponseWriter, r *http.Request, user auth.User) {
	var request api.PayOrderRequest
	if err := web.ReadJSON(r, &request); err != nil {
		web.WriteMessage(w, http.StatusBadRequest, "Requête invalide")
		return
	}

	orderReference := strings.ToUpper(strings.TrimSpace(r.PathValue("reference")))
	pending, err := handler.orders.FindByReference(orderReference)

	// La commande d'un autre client est traitée comme introuvable : on ne révèle pas qu'elle existe
	if errors.Is(err, order.ErrOrderNotFound) || (err == nil && pending.UserID != user.ID) {
		web.WriteMessage(w, http.StatusNotFound, order.ErrOrderNotFound.Error())
		return
	}
	if err != nil {
		web.InternalError(w, err)
		return
	}

	// Vérifié avant la carte, pour ne pas demander de paiement pour une commande déjà payée
	if pending.Status != api.StatusPending {
		web.WriteMessage(w, http.StatusConflict, order.ErrNotPending.Error())
		return
	}

	if !checkCard(w, request.Card) {
		return
	}

	err = handler.orders.MarkPaid(pending.ID)
	if errors.Is(err, order.ErrNotPending) {
		web.WriteMessage(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		web.InternalError(w, err)
		return
	}

	pending.Status = api.StatusPaid

	web.WriteJSON(w, http.StatusOK, pending.ToAPI())
}

// checkCard vérifie la carte et répond au client si elle est refusée.
// Retourne false quand la réponse est déjà envoyée (le paiement s'arrête là).
func checkCard(w http.ResponseWriter, paymentCard api.Card) bool {
	err := verify(paymentCard, time.Now())

	if errors.Is(err, ErrDeclined) {
		// 402 Payment Required : la carte est valide mais le paiement est refusé
		web.WriteMessage(w, http.StatusPaymentRequired, err.Error())
		return false
	}
	if err != nil {
		web.WriteMessage(w, http.StatusBadRequest, err.Error())
		return false
	}

	return true
}

// verify vérifie que la carte est bien écrite et pas expirée, puis simule la réponse de la banque.
func verify(paymentCard api.Card, now time.Time) error {
	if err := card.Check(paymentCard, now); err != nil {
		return err
	}

	if card.Digits(paymentCard.Number) == declinedCard {
		return ErrDeclined
	}

	return nil
}
