// Package sshserver rend les applications en ligne de commande (client et administration) accessibles
// avec un client SSH (ssh -p 2222 localhost). Chaque connexion SSH reçoit sa propre application,
// affichée dans le terminal de l'utilisateur, avec son propre client HTTP et donc sa propre session :
// plusieurs utilisateurs peuvent être connectés en même temps.
package sshserver

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"leboncoin/internal/ui"

	tea "charm.land/bubbletea/v2"
	// Hors cours : ssh et wish (Charmbracelet) créent un serveur SSH. Le middleware bubbletea de wish
	// fait tourner une application bubbletea dans chaque connexion, à la place du terminal local.
	"charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/activeterm"
	"charm.land/wish/v2/bubbletea"
	"charm.land/wish/v2/logging"
)

// idleTimeout ferme une connexion SSH restée sans activité (aucune touche) pendant cette durée.
const idleTimeout = 30 * time.Minute

// Serve démarre le serveur SSH de l'application name ("client" ou "admin") à l'adresse address
// (exemple : ":2222") et bloque tant qu'il tourne. newApp crée l'application d'une nouvelle connexion.
//
// Le serveur SSH ne demande ni mot de passe ni clé : on se connecte ensuite dans l'application,
// avec son email et son mot de passe, comme dans le terminal.
func Serve(name, address string, newApp func() ui.App) error {
	keyPath, err := hostKeyPath(name)
	if err != nil {
		return err
	}

	server, err := wish.NewServer(
		wish.WithAddress(address),
		// La clé du serveur est créée au premier démarrage puis réutilisée : le client SSH reconnaît
		// ainsi le serveur aux connexions suivantes.
		wish.WithHostKeyPath(keyPath),
		// Une session oubliée (terminal laissé ouvert) est fermée au bout de idleTimeout
		wish.WithIdleTimeout(idleTimeout),
		// Les middlewares s'exécutent du dernier au premier : chaque connexion est d'abord journalisée,
		// puis refusée si elle n'a pas de terminal (ssh -T), puis reçoit son application.
		wish.WithMiddleware(
			bubbletea.Middleware(func(ssh.Session) (tea.Model, []tea.ProgramOption) {
				return newApp(), nil
			}),
			activeterm.Middleware(),
			logging.Middleware(),
		),
	)
	if err != nil {
		return fmt.Errorf("création du serveur SSH : %w", err)
	}

	log.Printf("Serveur SSH (%s) démarré sur %s", name, address)

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
		return fmt.Errorf("serveur SSH : %w", err)
	}

	return nil
}

// hostKeyPath retourne le fichier de la clé du serveur SSH, dans le dossier de configuration
// de l'utilisateur (dans Docker : le volume "go", qui garde la clé entre deux démarrages).
func hostKeyPath(name string) (string, error) {
	// Hors cours : os.UserConfigDir retourne le dossier de configuration (XDG_CONFIG_HOME sous Linux).
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("dossier de la clé du serveur SSH : %w", err)
	}

	return filepath.Join(configDir, "leboncoin", "ssh_"+name+"_ed25519"), nil
}
