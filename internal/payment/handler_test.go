package payment

import (
	"errors"
	"testing"
	"time"

	"leboncoin/internal/api"
	"leboncoin/internal/card"
)

func TestVerify(t *testing.T) {
	today := time.Date(2026, time.December, 4, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		card    api.Card
		wantErr error
	}{
		{"carte acceptée", api.Card{Number: "4242 4242 4242 4242", Expiry: "08/29", CVC: "123"}, nil},
		{"carte refusée par la banque", api.Card{Number: "4000 0000 0000 0002", Expiry: "08/29", CVC: "123"}, ErrDeclined},
		{"numéro invalide", api.Card{Number: "1234 5678 9012 3456", Expiry: "08/29", CVC: "123"}, card.ErrNumber},
		{"carte expirée", api.Card{Number: "4242 4242 4242 4242", Expiry: "11/26", CVC: "123"}, card.ErrExpired},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := verify(tt.card, today)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("erreur %v, attendu %v", err, tt.wantErr)
			}
		})
	}
}
