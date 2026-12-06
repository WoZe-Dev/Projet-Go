package basket

import "testing"

func TestCheckQuantity(t *testing.T) {
	tests := []struct {
		name     string
		quantity int
		min      int
		wantErr  bool
	}{
		{"ajout d'un exemplaire", 1, 1, false},
		{"ajout du maximum", MaxQuantity, 1, false},
		{"ajout de 0", 0, 1, true},
		{"ajout négatif", -2, 1, true},
		{"ajout au-delà du maximum", MaxQuantity + 1, 1, true},
		{"modification à 0 (retrait)", 0, 0, false},
		{"modification à 5", 5, 0, false},
		{"modification négative", -1, 0, true},
		{"modification au-delà du maximum", 100, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckQuantity(tt.quantity, tt.min)
			if tt.wantErr && err == nil {
				t.Error("une erreur était attendue")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("erreur inattendue : %v", err)
			}
		})
	}
}
