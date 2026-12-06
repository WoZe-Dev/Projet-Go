# leboncoin - plateforme d'achat en ligne de commande

Projet Go : une plateforme d'achat sur le thème de leboncoin.

## Lancer le projet

1. Démarrer la base de données, le serveur d'emails, le serveur et les serveurs SSH :
   ```bash
   docker compose up -d
   ```
2. Lancer l'application client :
   ```bash
   docker compose run --rm client
   ```
3. Lancer l'application d'administration :
   ```bash
   docker compose run --rm admin
   ```
   Compte administrateur : `admin@admin.fr` / `admin1234`
4. Lire les emails envoyés (codes de confirmation et de réinitialisation) : http://localhost:8026
5. Ou utiliser les applications avec un client SSH (démarrées par `docker compose up -d`) :
   ```bash
   ssh -p 2222 localhost   # application client
   ssh -p 2223 localhost   # application d'administration
   ```
   Le serveur SSH ne demande pas de mot de passe : on se connecte ensuite dans l'application, comme dans le terminal. Plusieurs utilisateurs peuvent être connectés en même temps, chacun avec sa propre session. Les ports SSH ne sont ouverts que sur cette machine (`localhost`), et une session sans activité est fermée au bout de 30 minutes.

   Au premier démarrage, les serveurs SSH compilent l'application (`go run`) : `ssh` répond « Connection refused » pendant quelques secondes. Si cela dure, regarder les erreurs avec `docker compose logs client-ssh` (ou `admin-ssh`).

| Action | Commande |
|--------|----------|
| Arrêter le projet | `docker compose down` |
| Arrêter et vider la base | `docker compose down -v` |

La base est créée par `database/init.sql` au premier démarrage. Après une mise à jour de ce fichier, il faut vider la base avec `docker compose down -v`.

`docker compose down -v` supprime aussi la clé des serveurs SSH : au démarrage suivant, ils en créent une nouvelle et `ssh` signale que la clé a changé. Il suffit alors d'oublier l'ancienne clé :
```bash
ssh-keygen -R "[localhost]:2222"
ssh-keygen -R "[localhost]:2223"
```

## Fonctionnalités

- **Authentification** : inscription, confirmation par code reçu par email, connexion, déconnexion, mot de passe oublié
- **Recherche d'un produit** (onglet « Rechercher » du client) : par nom, description, catégorie, prix HT et prix TTC (minimum et maximum). Le prix TTC est calculé avec une TVA de 20 %.
- **Panier** (client connecté) : touche `a` dans l'onglet « Annonces » pour ajouter un produit, onglet « Panier » pour changer les quantités (`+`/`-` ou `entrée`), retirer un produit (`d`) ou vider le panier (`v`). Le total TTC est affiché, la livraison est gratuite. Le panier est enregistré sur le serveur et lié au compte, avec un identifiant métier (`BSK-1KH8E7`).
- **Paiement** (onglet « Panier ») : touche `p` pour payer le panier par carte bancaire (numéro, date d'expiration `MM/AA`, CVC). Les informations de la carte sont vérifiées (clé de Luhn, date, CVC) mais jamais enregistrées. Un paiement accepté crée une commande au statut « payé » et vide le panier. Si le total du panier a changé depuis son affichage, le paiement est refusé.
  - Carte de test acceptée : `4242 4242 4242 4242`
  - Carte de test refusée par la banque : `4000 0000 0000 0002`
- **Commandes** (onglet « Mes commandes » du client) : liste des commandes avec leur date, leur statut (en attente, payé, en cours de livraison, livré, annulé avec la raison) et leur total TTC, détail d'une commande avec `entrée`. Une commande « en attente » se paie avec `p`. Chaque commande a un identifiant métier (`CMD-1F2S8B`) et garde les prix TTC payés.
- **Gestion des commandes** (administrateur, onglet « Commandes ») : liste des commandes de tous les clients, changement de statut (`s`, raison obligatoire pour une annulation) et création d'une commande « en attente » pour un client (`n`)
- **Gestion des produits** (administrateur) : liste des produits, fiche détaillée, création, modification et suppression
- **Gestion des utilisateurs** (administrateur) : liste des comptes, création, modification (email, rôle, mot de passe), suppression et confirmation d'un compte
- **Interface SSH** : les applications client et administration sont aussi accessibles en SSH (ports 2222 et 2223), avec toutes leurs fonctionnalités (paquet `internal/sshserver`, avec `wish` de Charmbracelet)
