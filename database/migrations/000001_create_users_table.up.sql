
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE users(
    id BIGSERIAL PRIMARY KEY,
    name varchar(255) NOT NULL,
    email varchar(255) NOT NULL,
    password text NOT NULL,
    role varchar(50) NOT NULL DEFAULT 'user',
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    public_id UUID NOT NULL DEFAULT gen_random_uuid(), -- ini akan menghasilkan public uuid secara otomatis dan acak
    CONSTRAINT user_public_id_unique UNIQUE(public_id)
)