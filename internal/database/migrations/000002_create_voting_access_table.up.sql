CREATE TABLE IF NOT EXISTS voting_access (
    user_id INTEGER NOT NULL,
    hashed VARCHAR(255) NOT NULL,

    PRIMARY KEY (user_id),
    CONSTRAINT voting_access_hashed_unique UNIQUE (hashed),
    CONSTRAINT voting_access_user_id_foreign
        FOREIGN KEY (user_id)
        REFERENCES users (id)
        ON DELETE CASCADE
);
