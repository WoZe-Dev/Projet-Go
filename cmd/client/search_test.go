package main

import (
	"testing"

	"leboncoin/internal/api"
)

func TestParseOptionalPrice(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		want    float64
		empty   bool
		wantErr bool
	}{
		{"champ vide", "   ", 0, true, false},
		{"entier", "120", 120, false, false},
		{"virgule", "49,90", 49.9, false, false},
		{"point", "49.90", 49.9, false, false},
		{"gratuit", "0", 0, false, false},
		{"négatif", "-5", 0, false, true},
		{"texte", "abc", 0, false, true},
		{"pas un nombre", "NaN", 0, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			price, err := parseOptionalPrice(tt.text)

			if tt.wantErr {
				if err == nil {
					t.Errorf("parseOptionalPrice(%q) : une erreur était attendue", tt.text)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseOptionalPrice(%q) : erreur inattendue : %v", tt.text, err)
			}
			if tt.empty {
				if price != nil {
					t.Errorf("parseOptionalPrice(%q) = %v, attendu nil", tt.text, *price)
				}
				return
			}
			if price == nil || *price != tt.want {
				t.Errorf("parseOptionalPrice(%q) = %v, attendu %v", tt.text, price, tt.want)
			}
		})
	}
}

func TestDescribeSearch(t *testing.T) {
	ten, fifty := 10.0, 50.0

	tests := []struct {
		name   string
		search api.ProductSearch
		want   string
	}{
		{"aucun critère", api.ProductSearch{}, "toutes les annonces"},
		{"nom et catégorie", api.ProductSearch{Name: "vélo", Category: "Loisirs"}, "nom : vélo  •  catégorie : Loisirs"},
		{"fourchette HT", api.ProductSearch{MinPrice: &ten, MaxPrice: &fifty}, "HT de 10.00 € à 50.00 €"},
		{"maximum TTC", api.ProductSearch{MaxPriceTTC: &fifty}, "TTC ≤ 50.00 €"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := describeSearch(tt.search); got != tt.want {
				t.Errorf("describeSearch() = %q, attendu %q", got, tt.want)
			}
		})
	}
}
