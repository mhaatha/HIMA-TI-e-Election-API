CREATE TABLE IF NOT EXISTS votes_summary (
    candidate_id INTEGER NOT NULL,
    total INTEGER NOT NULL DEFAULT 0,

    PRIMARY KEY (candidate_id),
    CONSTRAINT votes_summary_candidate_id_foreign
        FOREIGN KEY (candidate_id)
        REFERENCES candidates (id)
        ON DELETE CASCADE
);
