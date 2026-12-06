CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    confirmed BOOLEAN NOT NULL DEFAULT FALSE,
    -- 'client' pour les clients, 'admin' pour les administrateurs
    role TEXT NOT NULL DEFAULT 'client' CHECK (role IN ('client', 'admin')),
    -- Code envoyé par email à l'inscription, vidé une fois le compte confirmé
    confirmation_code TEXT UNIQUE,
    -- Code envoyé par email pour réinitialiser le mot de passe
    reset_code TEXT,
    reset_code_expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Compte administrateur créé au premier démarrage.
-- Email : admin@admin.fr / mot de passe : admin1234 (hash bcrypt ci-dessous)
INSERT INTO users (email, password_hash, confirmed, role)
VALUES ('admin@admin.fr', '$2a$10$23jR82YjLisT4oGG/rKStupUR6n7ovwywN7Oux5YAo3wKn03.y41O', TRUE, 'admin');

-- Une session est créée à chaque connexion. Le client envoie le token
-- dans le header Authorization pour prouver qu'il est connecté.
CREATE TABLE sessions (
    token TEXT PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL
);

-- Annonces publiées par les utilisateurs sur la plateforme.
CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    -- Identifiant métier généré automatiquement (ex : PDT-7D2K8N)
    reference TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    price NUMERIC(10, 2) NOT NULL CHECK (price >= 0),
    category TEXT NOT NULL,
    condition TEXT NOT NULL,
    location TEXT NOT NULL,
    -- Administrateur qui a ajouté le produit. Si son compte est supprimé, le produit reste en vente
    -- (ON DELETE SET NULL) : supprimer un compte ne doit pas vider le catalogue.
    seller_id INTEGER REFERENCES users (id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Panier d'un utilisateur. Un seul panier par compte (user_id UNIQUE), créé la première fois
-- que l'utilisateur ouvre son panier ou y ajoute un produit. Il est gardé en base :
-- l'utilisateur le retrouve à chaque connexion.
CREATE TABLE baskets (
    id SERIAL PRIMARY KEY,
    -- Identifiant métier généré automatiquement (ex : BSK-1KH8E7)
    reference TEXT NOT NULL UNIQUE,
    user_id INTEGER NOT NULL UNIQUE REFERENCES users (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Produits du panier avec leur quantité. Un produit n'apparaît qu'une fois par panier (clé primaire double).
-- Si le produit est supprimé, il disparaît aussi des paniers (ON DELETE CASCADE).
CREATE TABLE basket_items (
    basket_id INTEGER NOT NULL REFERENCES baskets (id) ON DELETE CASCADE,
    product_id INTEGER NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    quantity INTEGER NOT NULL CHECK (quantity BETWEEN 1 AND 99),
    PRIMARY KEY (basket_id, product_id)
);

-- Commandes des clients. Une commande est créée par un administrateur (statut "en attente")
-- ou au paiement du panier (statut "payé", le panier est alors vidé).
CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    -- Identifiant métier affiché au client (ex : CMD-1F2S8B)
    reference TEXT NOT NULL UNIQUE,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    status TEXT NOT NULL DEFAULT 'en_attente'
        CHECK (status IN ('en_attente', 'paye', 'en_livraison', 'livre', 'annule')),
    -- Raison obligatoire quand la commande est annulée, vide sinon
    cancel_reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK ((status = 'annule') = (cancel_reason IS NOT NULL))
);

-- Produits d'une commande. Le titre et le prix TTC (unit_price) sont copiés au moment de la commande :
-- si le produit change de prix ou est supprimé plus tard, la commande garde ce qui a été acheté.
CREATE TABLE order_items (
    id SERIAL PRIMARY KEY,
    order_id INTEGER NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    -- Produit d'origine. ON DELETE SET NULL : si le produit est supprimé, la ligne de commande reste
    -- (avec sa référence, son titre et son prix copiés) et product_id devient vide.
    product_id INTEGER REFERENCES products (id) ON DELETE SET NULL,
    product_reference TEXT NOT NULL,
    title TEXT NOT NULL,
    unit_price NUMERIC(10, 2) NOT NULL CHECK (unit_price >= 0),
    quantity INTEGER NOT NULL CHECK (quantity > 0)
);
