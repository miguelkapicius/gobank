package api

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/miguelkapicius/gobank/internal/jsonutils"
	"github.com/miguelkapicius/gobank/internal/usecase/account"
)

func (api *Api) handleCreatePFAccount(w http.ResponseWriter, r *http.Request) {
	data, problems, err := jsonutils.DecodeValidJson[account.CreatePFAccountReq](r)

	if err != nil {
		jsonutils.EncodeJson(w, r, http.StatusUnprocessableEntity, problems)
		return
	}

	account, err := api.AccountService.CreatePFAccount(
		r.Context(),
		data.RendaMensal,
		data.Idade,
		data.NomeCompleto,
		data.Celular,
		data.Email,
		data.Categoria,
	)

	if err != nil {
		jsonutils.EncodeJson(w, r, http.StatusInternalServerError, map[string]any{
			"message": "failed to create account try again later",
		})
		slog.Error("failed to create account try again later", "Error:", err)
		return
	}

	jsonutils.EncodeJson(w, r, http.StatusCreated, map[string]any{
		"message": "account created successfully",
		"account": account,
	})
}

func (api *Api) handleAccountBalance(w http.ResponseWriter, r *http.Request) {
	accountType := chi.URLParam(r, "account_type")
	accountIdRaw := chi.URLParam(r, "account_id")

	accountId, err := strconv.Atoi(accountIdRaw)

	if err != nil {
		jsonutils.EncodeJson(w, r, http.StatusBadRequest, map[string]any{
			"message": "failed to convert account id",
		})
		return
	}

	balance, err := api.AccountService.GetBalance(r.Context(), int64(accountId), accountType)

	if err != nil {
		jsonutils.EncodeJson(w, r, http.StatusBadRequest, map[string]any{
			"error": err.Error(),
		})
		return
	}

	jsonutils.EncodeJson(w, r, http.StatusOK, map[string]any{
		"balance": balance,
	})

}

func (api *Api) handleDeposit(w http.ResponseWriter, r *http.Request) {

	data, problems, err := jsonutils.DecodeValidJson[account.DepositReq](r)

	if err != nil {
		jsonutils.EncodeJson(w, r, http.StatusUnprocessableEntity, map[string]any{
			"error": problems,
		})
		return
	}

	accountType := chi.URLParam(r, "account_type")
	accountIdRaw := chi.URLParam(r, "account_id")

	accountId, err := strconv.Atoi(accountIdRaw)

	if err != nil {
		jsonutils.EncodeJson(w, r, http.StatusBadRequest, map[string]any{
			"message": "failed to convert account id",
		})
		return
	}

	balance, err := api.AccountService.Deposit(r.Context(), accountType, int64(accountId), data.Saldo)

	if err != nil {
		jsonutils.EncodeJson(w, r, http.StatusBadRequest, map[string]any{
			"error": err,
		})
	}

	jsonutils.EncodeJson(w, r, http.StatusOK, map[string]any{
		"balance": balance,
	})
}

func (api *Api) handleWithdraw(w http.ResponseWriter, r *http.Request) {

	data, problems, err := jsonutils.DecodeValidJson[account.WithdrawReq](r)

	if err != nil {
		jsonutils.EncodeJson(w, r, http.StatusUnprocessableEntity, map[string]any{
			"error": problems,
		})
		return
	}

	accountType := chi.URLParam(r, "account_type")
	accountIdRaw := chi.URLParam(r, "account_id")

	accountId, err := strconv.Atoi(accountIdRaw)

	if err != nil {
		jsonutils.EncodeJson(w, r, http.StatusBadRequest, map[string]any{
			"message": "failed to convert account id",
		})
		return
	}

	balance, err := api.AccountService.Withdraw(r.Context(), accountType, int64(accountId), data.Saldo)

	if err != nil {
		jsonutils.EncodeJson(w, r, http.StatusBadRequest, map[string]any{
			"error": err,
		})
		return
	}

	jsonutils.EncodeJson(w, r, http.StatusOK, map[string]any{
		"balance": balance,
	})
}
