package main

import (
	"strings"
	"testing"
)

func TestParsePrice(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    float64
		wantErr bool
	}{
		{"entier", "45", 45, false},
		{"gratuit", "0", 0, false},
		{"décimal avec point", " 49.90 ", 49.9, false},
		{"décimal avec virgule", "12,50", 12.5, false},
		{"négatif", "-5", 0, true},
		{"texte", "abc", 0, true},
		{"vide", "  ", 0, true},
		{"NaN", "NaN", 0, true},
		{"Inf", "Inf", 0, true},
		{"maximum de la base", "99999999.99", 99999999.99, false},
		{"trop grand pour la base", "100000000", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parsePrice(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("erreur attendue pour %q", tt.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("erreur inattendue pour %q : %v", tt.input, err)
			}
			if got != tt.want {
				t.Fatalf("parsePrice(%q) = %v, attendu %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestValidProductTitle(t *testing.T) {
	if err := validProductTitle("Vélo de ville"); err != nil {
		t.Fatalf("titre valide rejeté : %v", err)
	}
	if err := validProductTitle("   "); err == nil {
		t.Fatal("titre vide accepté")
	}
	if err := validProductTitle(strings.Repeat("a", 121)); err == nil {
		t.Fatal("titre trop long accepté")
	}
	// 120 caractères accentués (240 octets) restent valides
	if err := validProductTitle(strings.Repeat("é", 120)); err != nil {
		t.Fatalf("titre accentué de 120 caractères rejeté : %v", err)
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("Vélo", 10); got != "Vélo" {
		t.Fatalf("attendu Vélo, reçu %q", got)
	}
	if got := truncate("Vélo électrique de ville", 8); got != "Vélo él…" {
		t.Fatalf("attendu Vélo él…, reçu %q", got)
	}
}

func TestOptionsWithCurrent(t *testing.T) {
	base := []string{"Maison", "Loisirs"}

	standard := optionsWithCurrent(base, "Maison")
	if len(standard) != 2 {
		t.Fatalf("attendu 2 options, reçu %d", len(standard))
	}

	custom := optionsWithCurrent(base, "Collection")
	if len(custom) != 3 || custom[0].Value != "Collection" {
		t.Fatalf("valeur existante non conservée en tête : %+v", custom)
	}
}
