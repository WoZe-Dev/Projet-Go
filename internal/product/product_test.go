package product

import (
	"math"
	"net/http"
	"net/http/httptest"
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
		{"titre trop long", func(p *Product) { p.Title = strings.Repeat("a", 121) }},
		{"description vide", func(p *Product) { p.Description = "" }},
		{"prix négatif", func(p *Product) { p.Price = -1 }},
		{"prix NaN", func(p *Product) { p.Price = math.NaN() }},
		{"prix infini", func(p *Product) { p.Price = math.Inf(1) }},
		{"prix trop grand pour la base", func(p *Product) { p.Price = 100_000_000 }},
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

func TestValidateLimits(t *testing.T) {
	// 120 caractères accentués : 240 octets, mais le titre reste valide
	accents := New(strings.Repeat("é", MaxTitleLength), "Description", MaxPrice, "Loisirs", "Bon état", "Paris", 1)
	if err := accents.Validate(); err != nil {
		t.Fatalf("produit à la limite rejeté : %v", err)
	}

	// Un prix arrondi au centime au-dessus du maximum est refusé
	rounded := New("Vélo", "Description", 99_999_999.996, "Loisirs", "Bon état", "Paris", 1)
	if err := rounded.Validate(); err == nil {
		t.Fatal("erreur attendue pour un prix arrondi à 100 000 000")
	}
}

func TestPathID(t *testing.T) {
	cases := []struct {
		name   string
		value  string
		wantID int
		wantOK bool
	}{
		{"identifiant valide", "42", 42, true},
		{"zéro", "0", 0, false},
		{"négatif", "-3", 0, false},
		{"non numérique", "abc", 0, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/admin/products/"+tc.value, nil)
			req.SetPathValue("id", tc.value)
			rec := httptest.NewRecorder()

			gotID, gotOK := pathID(rec, req)
			if gotOK != tc.wantOK || gotID != tc.wantID {
				t.Fatalf("pathID(%q) = (%d, %t), attendu (%d, %t)", tc.value, gotID, gotOK, tc.wantID, tc.wantOK)
			}
			if !tc.wantOK && rec.Code != http.StatusBadRequest {
				t.Fatalf("code HTTP = %d, attendu %d", rec.Code, http.StatusBadRequest)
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
