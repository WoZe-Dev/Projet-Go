package order

import (
	"testing"

	"leboncoin/internal/api"
)

func TestCheckStatusChange(t *testing.T) {
	tests := []struct {
		name    string
		current string
		next    string
		reason  string
		wantErr bool
	}{
		{"en attente vers payé", api.StatusPending, api.StatusPaid, "", false},
		{"payé vers en livraison", api.StatusPaid, api.StatusShipping, "", false},
		{"en livraison vers livré", api.StatusShipping, api.StatusDelivered, "", false},
		{"annulation avec raison", api.StatusPaid, api.StatusCancelled, "Rupture de stock", false},
		{"annulation sans raison", api.StatusPaid, api.StatusCancelled, "", true},
		{"annulation avec une raison vide", api.StatusPaid, api.StatusCancelled, "   ", true},
		{"statut inconnu", api.StatusPending, "perdu", "", true},
		{"même statut", api.StatusPaid, api.StatusPaid, "", true},
		{"commande livrée", api.StatusDelivered, api.StatusShipping, "", true},
		{"commande annulée", api.StatusCancelled, api.StatusPending, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkStatusChange(tt.current, tt.next, tt.reason)
			if tt.wantErr && err == nil {
				t.Error("une erreur était attendue")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("erreur inattendue : %v", err)
			}
		})
	}
}

func TestNormalizeLines(t *testing.T) {
	t.Run("références nettoyées et doublons regroupés", func(t *testing.T) {
		lines := []api.OrderLine{
			{ProductReference: " pdt-aaa111 ", Quantity: 2},
			{ProductReference: "PDT-BBB222", Quantity: 1},
			{ProductReference: "PDT-AAA111", Quantity: 3},
		}

		got, err := NormalizeLines(lines)
		if err != nil {
			t.Fatalf("erreur inattendue : %v", err)
		}

		want := []api.OrderLine{
			{ProductReference: "PDT-AAA111", Quantity: 5},
			{ProductReference: "PDT-BBB222", Quantity: 1},
		}
		if len(got) != len(want) {
			t.Fatalf("%d lignes, attendu %d : %v", len(got), len(want), got)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("ligne %d : %v, attendu %v", i, got[i], want[i])
			}
		}
	})

	errorTests := []struct {
		name  string
		lines []api.OrderLine
	}{
		{"aucun produit", nil},
		{"référence vide", []api.OrderLine{{ProductReference: "  ", Quantity: 1}}},
		{"quantité nulle", []api.OrderLine{{ProductReference: "PDT-AAA111", Quantity: 0}}},
		{"quantité négative", []api.OrderLine{{ProductReference: "PDT-AAA111", Quantity: -2}}},
		{"quantité trop grande", []api.OrderLine{{ProductReference: "PDT-AAA111", Quantity: maxQuantity + 1}}},
		{"trop grande après regroupement", []api.OrderLine{
			{ProductReference: "PDT-AAA111", Quantity: maxQuantity},
			{ProductReference: "pdt-aaa111", Quantity: 1},
		}},
	}

	for _, tt := range errorTests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NormalizeLines(tt.lines); err == nil {
				t.Error("une erreur était attendue")
			}
		})
	}
}

func TestTotal(t *testing.T) {
	tests := []struct {
		name  string
		items []Item
		want  float64
	}{
		{"commande vide", nil, 0},
		{"un produit", []Item{{UnitPrice: 12.50, Quantity: 2}}, 25},
		{"plusieurs produits", []Item{{UnitPrice: 10, Quantity: 1}, {UnitPrice: 4.99, Quantity: 3}}, 24.97},
		// Sans arrondi, 0.1 + 0.2 donne 0.30000000000000004
		{"arrondi au centime", []Item{{UnitPrice: 0.1, Quantity: 1}, {UnitPrice: 0.2, Quantity: 1}}, 0.3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Order{Items: tt.items}.Total()
			if got != tt.want {
				t.Errorf("Total() = %v, attendu %v", got, tt.want)
			}
		})
	}
}

func TestSameAmount(t *testing.T) {
	tests := []struct {
		name string
		a, b float64
		want bool
	}{
		{"mêmes montants", 59.88, 59.88, true},
		{"erreur de calcul des float64", 0.1 + 0.2, 0.3, true},
		{"un centime d'écart", 59.88, 59.89, false},
		{"panier vidé", 0, 12.5, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SameAmount(tt.a, tt.b); got != tt.want {
				t.Errorf("SameAmount(%v, %v) = %v, attendu %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
