-- Write your migrate up statements here

CREATE TABLE IF NOT EXISTS pessoas_juridicas (
    id BIGSERIAL PRIMARY KEY,
    faturamento NUMERIC(15, 2) NOT NULL,
    idade INTEGER NOT NULL,
    nome_fantasia VARCHAR(255) NOT NULL,
    celular VARCHAR(20) NOT NULL,
    email_corporativo VARCHAR(255) NOT NULL,
    categoria VARCHAR(50) NOT NULL,
    saldo NUMERIC(15, 2) NOT NULL
);

---- create above / drop below ----

DROP TABLE IF EXISTS pessoas_juridicas;

-- Write your migrate down statements here. If this migration is irreversible
-- Then delete the separator line above.
