package product

import (
	"testing"

	"leboncoin/internal/api"
)

// price retourne un pointeur vers un prix, pour remplir les critères de prix d'une recherche.
func price(value float64) *float64 {
	return &value
}

func TestSearchConditions(t *testing.T) {
	tests := []struct {
		name       string
		search     api.ProductSearch
		conditions []string
		args       []any
	}{
		{
			name:   "aucun critère",
			search: api.ProductSearch{},
		},
		{
			name:       "nom",
			search:     api.ProductSearch{Name: "  vélo  "},
			conditions: []string{"p.title ILIKE '%' || $1 || '%'"},
			args:       []any{"vélo"},
		},
		{
			name:       "description et catégorie",
			search:     api.ProductSearch{Description: "bon état", Category: "Loisirs"},
			conditions: []string{"p.description ILIKE '%' || $1 || '%'", "p.category = $2"},
			args:       []any{"bon état", "Loisirs"},
		},
		{
			name:       "prix HT minimum et maximum",
			search:     api.ProductSearch{MinPrice: price(10), MaxPrice: price(50)},
			conditions: []string{"p.price >= $1", "p.price <= $2"},
			args:       []any{10.0, 50.0},
		},
		{
			name:       "prix TTC maximum",
			search:     api.ProductSearch{MaxPriceTTC: price(120)},
			conditions: []string{"ROUND(p.price * 1.20, 2) <= $1"},
			args:       []any{120.0},
		},
		{
			name:       "prix à 0 (gratuit) gardé comme critère",
			search:     api.ProductSearch{MaxPrice: price(0)},
			conditions: []string{"p.price <= $1"},
			args:       []any{0.0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conditions, args := searchConditions(tt.search)

			if len(conditions) != len(tt.conditions) || len(args) != len(tt.args) {
				t.Fatalf("%d conditions et %d valeurs, attendu %d et %d : %q",
					len(conditions), len(args), len(tt.conditions), len(tt.args), conditions)
			}

			for i := range conditions {
				if conditions[i] != tt.conditions[i] {
					t.Errorf("condition %d = %q, attendu %q", i, conditions[i], tt.conditions[i])
				}
				if args[i] != tt.args[i] {
					t.Errorf("valeur %d = %v, attendu %v", i, args[i], tt.args[i])
				}
			}
		})
	}
}

func TestValidateSearch(t *testing.T) {
	tests := []struct {
		name    string
		search  api.ProductSearch
		wantErr bool
	}{
		{"aucun critère", api.ProductSearch{}, false},
		{"tous les critères", api.ProductSearch{
			Name: "vélo", Description: "bon", Category: "Loisirs",
			MinPrice: price(10), MaxPrice: price(50), MinPriceTTC: price(12), MaxPriceTTC: price(60),
		}, false},
		{"minimum égal au maximum", api.ProductSearch{MinPrice: price(20), MaxPrice: price(20)}, false},
		{"prix négatif", api.ProductSearch{MinPrice: price(-1)}, true},
		{"prix trop grand", api.ProductSearch{MaxPriceTTC: price(MaxSearchPrice + 1)}, true},
		{"minimum HT plus grand que le maximum", api.ProductSearch{MinPrice: price(50), MaxPrice: price(10)}, true},
		{"minimum TTC plus grand que le maximum", api.ProductSearch{MinPriceTTC: price(50), MaxPriceTTC: price(10)}, true},
		{"catégorie inconnue", api.ProductSearch{Category: "Jouets"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSearch(tt.search)
			if tt.wantErr && err == nil {
				t.Error("une erreur était attendue")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("erreur inattendue : %v", err)
			}
		})
	}
}
