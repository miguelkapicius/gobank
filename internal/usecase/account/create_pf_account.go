package account

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/miguelkapicius/gobank/internal/validator"
)

type CreatePFAccountReq struct {
	RendaMensal  pgtype.Numeric `json:"renda_mensal"`
	Idade        int32          `json:"idade"`
	NomeCompleto string         `json:"nome_completo"`
	Celular      string         `json:"celular"`
	Email        string         `json:"email"`
	Categoria    string         `json:"categoria"`
}

func (req CreatePFAccountReq) Valid(ctx context.Context) validator.Evaluator {
	var eval validator.Evaluator

	eval.CheckField(validator.NotBlank(req.NomeCompleto), "nome_completo", "this field cannot be blank")
	eval.CheckField(validator.NotBlank(req.Celular), "celular", "this field cannot be blank")
	eval.CheckField(validator.MaxChars(req.Celular, 20), "celular", "this field must be a maximum 20 caracteres")
	eval.CheckField(validator.NotBlank(req.Categoria), "categoria", "this field cannot be blank")
	eval.CheckField(validator.Matches(req.Email, validator.EmailRX), "email", "must be a valid email")

	return eval
}

type DepositReq struct {
	Saldo pgtype.Numeric `json:"saldo"`
}

func (req DepositReq) Valid(ctx context.Context) validator.Evaluator {
	var eval validator.Evaluator

	eval.CheckField(validator.MinChars(req.Saldo.Int.String(), 1), "saldo", "must be highest")
	return eval
}

type WithdrawReq struct {
	Saldo pgtype.Numeric `json:"saldo"`
}

func (req WithdrawReq) Valid(ctx context.Context) validator.Evaluator {
	var eval validator.Evaluator

	eval.CheckField(validator.MinChars(req.Saldo.Int.String(), 1), "saldo", "must be highest")
	return eval
}
