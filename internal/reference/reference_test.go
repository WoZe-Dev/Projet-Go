package reference

import (
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	prefixes := []string{Order, Basket, Product}

	for _, prefix := range prefixes {
		t.Run(prefix, func(t *testing.T) {
			// On en génère plusieurs, car chaque identifiant est tiré au hasard
			for range 100 {
				id := New(prefix)

				if !strings.HasPrefix(id, prefix+"-") {
					t.Fatalf("%q ne commence pas par %q", id, prefix+"-")
				}

				code := strings.TrimPrefix(id, prefix+"-")
				if len(code) != length {
					t.Fatalf("%q : %d caractères après le tiret, attendu %d", id, len(code), length)
				}

				for _, character := range code {
					if !strings.ContainsRune(alphabet, character) {
						t.Fatalf("%q contient un caractère interdit : %q", id, character)
					}
				}
			}
		})
	}
}
