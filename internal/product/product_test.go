package product

import (
	"strings"
	"testing"
)

func TestNewAndValidate(t *testing.T) {
	p := New("  Vélo de ville  ", "  Bon vélo peu servi ", 125.456, "Loisirs", "Très bon état", "Lyon", 1)

	if !strings.HasPrefix(p.Reference, "PDT-") || len(p.Reference) != 10 {
		t.Fatalf("référence métier invalide : %q", p.Reference)
	}
	if p.Title != "Vélo de ville" {
		t.Fatalf("titre inattendu : %q", p.Title)
	}
	if p.Price != 125.46 {
		t.Fatalf("prix arrondi inattendu : %v", p.Price)
	}
	if err := p.Validate(); err != nil {
		t.Fatalf("produit valide rejeté : %v", err)
	}
}

func TestValidateErrors(t *testing.T) {
	valid := New("Vélo", "Description", 50, "Loisirs", "Bon état", "Paris", 1)

	cases := []struct {
		name   string
		mutate func(*Product)
	}{
		{"titre vide", func(p *Product) { p.Title = "" }},
		{"description vide", func(p *Product) { p.Description = "" }},
		{"prix négatif", func(p *Product) { p.Price = -1 }},
		{"catégorie vide", func(p *Product) { p.Category = "" }},
		{"état vide", func(p *Product) { p.Condition = "" }},
		{"localisation vide", func(p *Product) { p.Location = "" }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := valid
			tc.mutate(&p)
			if err := p.Validate(); err == nil {
				t.Fatalf("erreur attendue pour %s", tc.name)
			}
		})
	}
}

func TestFormattedPrice(t *testing.T) {
	free := Product{Price: 0}
	if got := free.FormattedPrice(); got != "Gratuit" {
		t.Fatalf("attendu Gratuit, reçu %q", got)
	}

	paid := Product{Price: 49.9}
	if got := paid.FormattedPrice(); got != "49.90 €" {
		t.Fatalf("attendu 49.90 €, reçu %q", got)
	}
}
