-- Pessoa Fisica

-- name: CreatePFAccount :one
INSERT INTO pessoas_fisicas (
    renda_mensal, idade, nome_completo, celular, email, categoria, saldo
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING *;

-- name: GetPFAccount :one
SELECT * FROM pessoas_fisicas
WHERE id = $1;

-- name: GetPFAccountBalance :one
SELECT saldo FROM pessoas_fisicas
WHERE id = $1;

-- name: DepositPFAccount :one
UPDATE pessoas_fisicas
SET saldo = saldo + $2
WHERE id = $1
RETURNING *;

-- name: WithdrawPFAccount :one
UPDATE pessoas_fisicas
SET saldo = saldo - $2
WHERE id = $1 AND saldo >= $2
RETURNING *;

-- name: DeletePFAccount :exec
DELETE FROM pessoas_fisicas
WHERE id = $1;

-- Pessoa Juridica

-- name: CreatePJAccount :one
INSERT INTO pessoas_juridicas (
    faturamento, idade, nome_fantasia, celular, email_corporativo, categoria, saldo
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING *;

-- name: GetPJAccount :one
SELECT * FROM pessoas_juridicas
WHERE id = $1;

-- name: GetPJAccountBalance :one
SELECT saldo FROM pessoas_juridicas
WHERE id = $1;

-- name: DepositPJAccount :one
UPDATE pessoas_juridicas
SET saldo = saldo + $2
WHERE id = $1
RETURNING *;

-- name: WithdrawPJAccount :one
UPDATE pessoas_juridicas
SET saldo = saldo - $2
WHERE id = $1 AND saldo >= $2
RETURNING *;

-- name: DeletePJAccount :exec
DELETE FROM pessoas_juridicas
WHERE id = $1;
