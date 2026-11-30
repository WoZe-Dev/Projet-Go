package auth

import (
	"testing"

	"leboncoin/internal/api"
)

func TestValidateAccount(t *testing.T) {
	tests := []struct {
		name    string
		email   string
		role    string
		wantErr bool
	}{
		{"client valide", "alice@test.fr", api.RoleClient, false},
		{"administrateur valide", "bob@test.fr", api.RoleAdmin, false},
		{"email sans @", "alice.test.fr", api.RoleClient, true},
		{"email avec deux @", "alice@@test.fr", api.RoleClient, true},
		{"email avec un espace", "alice @test.fr", api.RoleClient, true},
		{"email vide", "", api.RoleClient, true},
		{"rôle inconnu", "alice@test.fr", "vendeur", true},
		{"rôle vide", "alice@test.fr", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateAccount(tt.email, tt.role)
			if tt.wantErr && err == nil {
				t.Error("une erreur était attendue")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("erreur inattendue : %v", err)
			}
		})
	}
}

func TestValidPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		want     bool
	}{
		{"trop court", "1234567", false},
		{"8 caractères", "12345678", true},
		{"72 caractères", string(make([]byte, 72)), true},
		{"73 caractères", string(make([]byte, 73)), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validPassword(tt.password); got != tt.want {
				t.Errorf("validPassword(%d caractères) = %t, attendu %t", len(tt.password), got, tt.want)
			}
		})
	}
}
