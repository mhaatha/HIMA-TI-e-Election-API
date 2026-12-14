CREATE TABLE IF NOT EXISTS sessions (
    session_id VARCHAR(100) NOT NULL,
    user_id INTEGER NOT NULL,
    created_at TIMESTAMP(0) WITHOUT TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    max_age_seconds INTEGER NOT NULL,

    PRIMARY KEY (session_id),
    CONSTRAINT sessions_user_id_foreign
        FOREIGN KEY (user_id)
        REFERENCES users (id)
        ON DELETE CASCADE
);
