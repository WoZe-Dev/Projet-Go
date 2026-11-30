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

-- Commandes des clients. Une commande est créée par un administrateur (statut "en attente")
-- ou au paiement d'un panier (statut "payé").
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

-- Produits d'une commande. Le titre et le prix sont copiés au moment de la commande :
-- si le produit change de prix ou est supprimé plus tard, la commande garde ce qui a été acheté.
CREATE TABLE order_items (
    id SERIAL PRIMARY KEY,
    order_id INTEGER NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    -- Produit d'origine. Pas de clé étrangère pour l'instant : elle sera ajoutée
    -- (REFERENCES products (id) ON DELETE SET NULL) quand la table products sera dans main.
    product_id INTEGER,
    product_reference TEXT NOT NULL,
    title TEXT NOT NULL,
    unit_price NUMERIC(10, 2) NOT NULL CHECK (unit_price >= 0),
    quantity INTEGER NOT NULL CHECK (quantity > 0)
);
