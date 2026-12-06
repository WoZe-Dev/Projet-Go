package main

import (
	"fmt"
	"time"

	"leboncoin/internal/api"
	"leboncoin/internal/card"
	"leboncoin/internal/ui"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

// paymentDialog ouvre la fenêtre de paiement par carte bancaire : numéro, date d'expiration et CVC.
// total est le montant affiché dans le titre, pay envoie la carte au serveur et retourne la commande payée.
//
// Pour payer le panier, l'onglet du panier ouvre cette fenêtre avec ses lignes :
//
//	paymentDialog(total, func(c api.Card) (api.Order, error) {
//		return server.Pay(api.PaymentRequest{Card: c, Lines: lines})
//	})
func paymentDialog(total float64, pay func(api.Card) (api.Order, error)) *ui.Dialog {
	var number, expiry, cvc string

	// Les mêmes vérifications que le serveur (package card) : une faute de frappe est signalée tout de suite
	form := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("Numéro de carte").Placeholder("4242 4242 4242 4242").
			CharLimit(23).Value(&number).Validate(card.CheckNumber),
		huh.NewInput().Title("Date d'expiration").Placeholder("MM/AA").
			CharLimit(5).Value(&expiry).Validate(func(value string) error {
			return card.CheckExpiry(value, time.Now())
		}),
		huh.NewInput().Title("CVC").Description("3 chiffres au dos de la carte").Placeholder("123").
			CharLimit(4).EchoMode(huh.EchoModePassword).Value(&cvc).Validate(card.CheckCVC),
	))

	return ui.NewDialog("Payer "+ui.Euros(total), form, func() tea.Msg {
		order, err := pay(api.Card{Number: number, Expiry: expiry, CVC: cvc})
		if err != nil {
			return ui.Notice("", err)
		}

		return ui.Notice(fmt.Sprintf("Paiement accepté (carte •••• %s) : commande %s payée, %s",
			card.Last4(number), order.Reference, ui.Euros(order.Total)), nil)
	})
}
