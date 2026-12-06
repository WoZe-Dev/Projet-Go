# leboncoin - plateforme d'achat en ligne de commande

Projet Go : une plateforme d'achat sur le thème de leboncoin.

## Lancer le projet

1. Démarrer la base de données, le serveur d'emails et le serveur :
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

| Action | Commande |
|--------|----------|
| Arrêter le projet | `docker compose down` |
| Arrêter et vider la base | `docker compose down -v` |

La base est créée par `database/init.sql` au premier démarrage. Après une mise à jour de ce fichier, il faut vider la base avec `docker compose down -v`.

## Fonctionnalités

- **Authentification** : inscription, confirmation par code reçu par email, connexion, déconnexion, mot de passe oublié
- **Recherche d'un produit** (onglet « Rechercher » du client) : par nom, description, catégorie, prix HT et prix TTC (minimum et maximum). Le prix TTC est calculé avec une TVA de 20 %.
- **Gestion des produits** (administrateur) : liste des produits, fiche détaillée, création, modification et suppression
- **Gestion des utilisateurs** (administrateur) : liste des comptes, création, modification (email, rôle, mot de passe), suppression et confirmation d'un compte
