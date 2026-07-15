package services

import (
	"context"
	"errors"
	"math/big"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/miguelkapicius/gobank/internal/store/pgstore"
)

type AccountService struct {
	pool    *pgxpool.Pool
	queries *pgstore.Queries
}

func NewAccountService(pool *pgxpool.Pool) AccountService {
	return AccountService{
		pool:    pool,
		queries: pgstore.New(pool),
	}
}

func (acs *AccountService) CreatePFAccount(
	ctx context.Context,
	rendaMensal pgtype.Numeric,
	idade int32,
	nomeCompleto,
	celular,
	email,
	categoria string,
) (pgstore.PessoasFisica, error) {
	args := pgstore.CreatePFAccountParams{
		RendaMensal:  rendaMensal,
		Idade:        idade,
		NomeCompleto: nomeCompleto,
		Celular:      celular,
		Email:        email,
		Categoria:    categoria,
		Saldo: pgtype.Numeric{
			Int:   big.NewInt(0),
			Valid: true,
		},
	}

	account, err := acs.queries.CreatePFAccount(ctx, args)

	if err != nil {
		return pgstore.PessoasFisica{}, err
	}

	return account, nil
}

var ErrAccountNotFound = errors.New("account not found")
var ErrAccountTypeNotExists = errors.New("account type not exists")

func (acs *AccountService) GetBalance(ctx context.Context, accountId int64, accountType string) (pgtype.Numeric, error) {
	var balance pgtype.Numeric

	switch accountType {
	case "pf":
		accountBalance, err := acs.queries.GetPFAccountBalance(ctx, accountId)

		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return pgtype.Numeric{}, ErrAccountNotFound
			}

			return pgtype.Numeric{}, err
		}

		balance = accountBalance

	case "pj":
		accountBalance, err := acs.queries.GetPJAccountBalance(ctx, accountId)

		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return pgtype.Numeric{}, ErrAccountNotFound
			}

			return pgtype.Numeric{}, err
		}

		balance = accountBalance

	default:
		return pgtype.Numeric{}, ErrAccountTypeNotExists
	}

	return balance, nil
}

func (acs *AccountService) Deposit(ctx context.Context, accountType string, accountId int64, value pgtype.Numeric) (pgtype.Numeric, error) {

	var balance pgtype.Numeric

	switch accountType {
	case "pf":
		account, err := acs.queries.DepositPFAccount(ctx, pgstore.DepositPFAccountParams{
			ID:    accountId,
			Saldo: value,
		})

		if err != nil {
			return pgtype.Numeric{}, nil
		}

		balance = account.Saldo

	case "pj":

		account, err := acs.queries.DepositPJAccount(ctx, pgstore.DepositPJAccountParams{
			ID:    accountId,
			Saldo: value,
		})

		if err != nil {
			return pgtype.Numeric{}, err
		}

		balance = account.Saldo

	default:
		return pgtype.Numeric{}, ErrAccountTypeNotExists
	}

	return balance, nil
}

func (acs *AccountService) Withdraw(ctx context.Context, accountType string, accountId int64, value pgtype.Numeric) (pgtype.Numeric, error) {

	var balance pgtype.Numeric

	switch accountType {
	case "pf":
		account, err := acs.queries.WithdrawPFAccount(ctx, pgstore.WithdrawPFAccountParams{
			ID:    accountId,
			Saldo: value,
		})

		if err != nil {
			return pgtype.Numeric{}, err
		}

		balance = account.Saldo

	case "pj":
		account, err := acs.queries.WithdrawPJAccount(ctx, pgstore.WithdrawPJAccountParams{
			ID:    accountId,
			Saldo: value,
		})

		if err != nil {
			return pgtype.Numeric{}, err
		}

		balance = account.Saldo
	default:
		return pgtype.Numeric{}, ErrAccountTypeNotExists
	}

	return balance, nil
}
