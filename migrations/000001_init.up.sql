CREATE TABLE IF NOT EXISTS users (
    id   SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    role TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS candidates (
    id         SERIAL PRIMARY KEY,
    full_name  TEXT NOT NULL,
    position   TEXT NOT NULL,
    email      TEXT UNIQUE NOT NULL,
    phone      TEXT,
    status     TEXT NOT NULL DEFAULT 'new',
    created_by INTEGER REFERENCES users(id),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS candidate_comments (
    id           SERIAL PRIMARY KEY,
    candidate_id INTEGER NOT NULL REFERENCES candidates(id) ON DELETE CASCADE,
    user_id      INTEGER NOT NULL REFERENCES users(id),
    text         TEXT NOT NULL,
    created_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_candidates_status_position ON candidates(status, position, created_at);
CREATE UNIQUE INDEX IF NOT EXISTS idx_candidates_email ON candidates(email);
CREATE INDEX IF NOT EXISTS idx_comments_candidate ON candidate_comments(candidate_id, created_at);

INSERT INTO users (name, role)
SELECT 'Администратор', 'admin'
WHERE NOT EXISTS (SELECT 1 FROM users WHERE role = 'admin');

INSERT INTO users (name, role)
SELECT 'HR-Менеджер', 'hr'
WHERE NOT EXISTS (SELECT 1 FROM users WHERE role = 'hr');

INSERT INTO users (name, role)
SELECT 'Техлид', 'manager'
WHERE NOT EXISTS (SELECT 1 FROM users WHERE role = 'manager');
