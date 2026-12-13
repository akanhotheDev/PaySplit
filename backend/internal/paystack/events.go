package paystack

import (
	"encoding/json"
	"errors"
)

type WebhookEvent struct {
	Event string      `json:"event"`
	Data  WebhookData `json:"data"`
}

type WebhookData struct {
	Status        string               `json:"status"`
	Reference     string               `json:"reference"`
	Amount        int64                `json:"amount"`
	Currency      string               `json:"currency"`
	Authorization WebhookAuthorization `json:"authorization"`
}

type WebhookAuthorization struct {
	Channel                   string `json:"channel"`
	ReceiverBankAccountNumber string `json:"receiver_bank_account_number"`
	ReceiverBank              string `json:"receiver_bank"`
}

func ParseDVAChargeSuccess(body []byte) (WebhookData, error) {
	var event WebhookEvent

	if err := json.Unmarshal(body, &event); err != nil {
		return WebhookData{}, errors.New("invalid Paystack webhook JSON")
	}

	if event.Event != "charge.success" {
		return WebhookData{}, errors.New("unsupported Paystack event")
	}

	data := event.Data

	if data.Status != "success" {
		return WebhookData{}, errors.New("Paystack charge was not successful")
	}
	if data.Reference == "" || data.Amount <= 0 {
		return WebhookData{}, errors.New("Paystack transaction reference and positive amount are required")
	}
	if data.Currency != "NGN" {
		return WebhookData{}, errors.New("Paystack transaction currency is not NGN")
	}
	if data.Authorization.Channel != "dedicated_nuban" {
		return WebhookData{}, errors.New("Paystack transaction is not a dedicated virtual account payment")
	}
	if data.Authorization.ReceiverBankAccountNumber == "" {
		return WebhookData{}, errors.New("Paystack receiving account number is missing")
	}

	return data, nil
}
