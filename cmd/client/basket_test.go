package main

import "testing"

func TestParseQuantity(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		want    int
		wantErr bool
	}{
		{"un exemplaire", "1", 1, false},
		{"avec des espaces", " 3 ", 3, false},
		{"zéro (retrait)", "0", 0, false},
		{"maximum", "99", 99, false},
		{"trop grand", "100", 0, true},
		{"négatif", "-1", 0, true},
		{"nombre à virgule", "1,5", 0, true},
		{"texte", "deux", 0, true},
		{"vide", "", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseQuantity(tt.text)
			if tt.wantErr {
				if err == nil {
					t.Errorf("parseQuantity(%q) : une erreur était attendue", tt.text)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Errorf("parseQuantity(%q) = %d, %v ; attendu %d", tt.text, got, err, tt.want)
			}
		})
	}
}

func TestShorten(t *testing.T) {
	tests := []struct {
		text  string
		width int
		want  string
	}{
		{"Vélo", 10, "Vélo"},
		{"Vélo de course", 6, "Vélo …"},
		{"éééé", 4, "éééé"},
	}

	for _, tt := range tests {
		if got := shorten(tt.text, tt.width); got != tt.want {
			t.Errorf("shorten(%q, %d) = %q, attendu %q", tt.text, tt.width, got, tt.want)
		}
	}
}
