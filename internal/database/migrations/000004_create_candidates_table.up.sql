CREATE TABLE IF NOT EXISTS candidates (
    id SERIAL NOT NULL,
    number SMALLINT NOT NULL,
    president VARCHAR(255) NOT NULL,
    vice VARCHAR(255) NOT NULL,
    vision TEXT NOT NULL,
    mission TEXT NOT NULL,
    photo_key VARCHAR(255) NOT NULL,
    president_study_program VARCHAR(100) NOT NULL,
    vice_study_program VARCHAR(100) NOT NULL,
    president_nim VARCHAR(14) NOT NULL,
    vice_nim VARCHAR(14) NOT NULL,
    created_at TIMESTAMP(0) WITHOUT TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP(0) WITHOUT TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (id),
    CONSTRAINT candidates_photo_key_unique UNIQUE (photo_key),
    CONSTRAINT candidates_president_nim_unique UNIQUE (president_nim),
    CONSTRAINT candidates_vice_nim_unique UNIQUE (vice_nim)
);
