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
    seller_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
