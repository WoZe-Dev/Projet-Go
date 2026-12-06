package card

import (
	"errors"
	"testing"
	"time"

	"leboncoin/internal/api"
)

// today est la date du jour utilisée par les tests : le 4 décembre 2026
var today = time.Date(2026, time.December, 4, 10, 0, 0, 0, time.UTC)

func TestCheckNumber(t *testing.T) {
	tests := []struct {
		name    string
		number  string
		wantErr bool
	}{
		{"carte de test Visa", "4242424242424242", false},
		{"avec des espaces", "4242 4242 4242 4242", false},
		{"avec des tirets", "4242-4242-4242-4242", false},
		{"carte Mastercard", "5555555555554444", false},
		{"carte American Express (15 chiffres)", "378282246310005", false},
		{"clé de Luhn fausse", "4242424242424241", true},
		{"lettres", "4242abcd42424242", true},
		{"trop court", "424242424242", true},
		{"trop long", "42424242424242424242", true},
		{"vide", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckNumber(tt.number)
			if tt.wantErr && err == nil {
				t.Error("une erreur était attendue")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("erreur inattendue : %v", err)
			}
		})
	}
}

func TestCheckExpiry(t *testing.T) {
	tests := []struct {
		name    string
		expiry  string
		wantErr error
	}{
		{"mois en cours", "12/26", nil},
		{"année prochaine", "01/27", nil},
		{"avec des espaces", " 08/29 ", nil},
		{"mois dernier", "11/26", ErrExpired},
		{"année dernière", "12/25", ErrExpired},
		{"mois 13", "13/27", ErrExpiry},
		{"mois 0", "00/27", ErrExpiry},
		{"sans barre", "1227", ErrExpiry},
		{"année sur 4 chiffres", "12/2027", ErrExpiry},
		{"lettres", "ab/cd", ErrExpiry},
		{"vide", "", ErrExpiry},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckExpiry(tt.expiry, today)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("erreur %v, attendu %v", err, tt.wantErr)
			}
		})
	}

	t.Run("valable jusqu'au dernier jour du mois", func(t *testing.T) {
		lastDay := time.Date(2026, time.December, 31, 23, 59, 0, 0, time.UTC)
		if err := CheckExpiry("12/26", lastDay); err != nil {
			t.Errorf("erreur inattendue : %v", err)
		}

		nextMonth := time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC)
		if err := CheckExpiry("12/26", nextMonth); !errors.Is(err, ErrExpired) {
			t.Errorf("erreur %v, attendu %v", err, ErrExpired)
		}
	})
}

func TestCheckCVC(t *testing.T) {
	tests := []struct {
		cvc     string
		wantErr bool
	}{
		{"123", false},
		{"1234", false},
		{"12", true},
		{"12345", true},
		{"12a", true},
		{"", true},
	}

	for _, tt := range tests {
		t.Run(tt.cvc, func(t *testing.T) {
			err := CheckCVC(tt.cvc)
			if tt.wantErr && err == nil {
				t.Error("une erreur était attendue")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("erreur inattendue : %v", err)
			}
		})
	}
}

func TestCheck(t *testing.T) {
	valid := api.Card{Number: "4242 4242 4242 4242", Expiry: "08/29", CVC: "123"}
	if err := Check(valid, today); err != nil {
		t.Errorf("erreur inattendue : %v", err)
	}

	expired := valid
	expired.Expiry = "01/26"
	if err := Check(expired, today); !errors.Is(err, ErrExpired) {
		t.Errorf("erreur %v, attendu %v", err, ErrExpired)
	}

	badCVC := valid
	badCVC.CVC = "1"
	if err := Check(badCVC, today); !errors.Is(err, ErrCVC) {
		t.Errorf("erreur %v, attendu %v", err, ErrCVC)
	}
}

func TestLast4(t *testing.T) {
	if got := Last4("4242 4242 4242 1234"); got != "1234" {
		t.Errorf("Last4 = %q, attendu \"1234\"", got)
	}
}
