-- +goose Up
CREATE TABLE couple_invites (
    id BIGSERIAL PRIMARY KEY,
    couple_id BIGINT NOT NULL,
    email TEXT NOT NULL,
    token TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    accepted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (couple_id) REFERENCES couples(id) ON DELETE CASCADE
);

CREATE INDEX idx_couple_invites_token ON couple_invites(token);
CREATE INDEX idx_couple_invites_email ON couple_invites(email);

-- +goose Down
DROP TABLE IF EXISTS couple_invites;
