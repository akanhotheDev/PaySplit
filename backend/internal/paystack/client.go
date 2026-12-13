package paystack

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const baseURL = "https://api.paystack.co"

type Client struct {
	secretKey      string
	baseURL        string
	expectedDomain string
	httpClient     *http.Client
}

type Transaction struct {
	ID        int64  `json:"id"`
	Status    string `json:"status"`
	Reference string `json:"reference"`
	Amount    int64  `json:"amount"`
	Currency  string `json:"currency"`
	Channel   string `json:"channel"`
	Domain    string `json:"domain"`
}

type verifyResponse struct {
	Status  bool        `json:"status"`
	Message string      `json:"message"`
	Data    Transaction `json:"data"`
}

func NewClient(secretKey string, httpClient *http.Client) (*Client, error) {
	if !strings.HasPrefix(secretKey, "sk_test_") &&
		!strings.HasPrefix(secretKey, "sk_live_") {
		return nil, errors.New("invalid Paystack secret key")
	}

	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: 10 * time.Second,
		}
	}

	expectedDomain := "live"
	if strings.HasPrefix(secretKey, "sk_test_") {
		expectedDomain = "test"
	}

	return &Client{
		secretKey:      secretKey,
		baseURL:        baseURL,
		expectedDomain: expectedDomain,
		httpClient:     httpClient,
	}, nil
}

func (c *Client) VerifyTransaction(
	ctx context.Context,
	reference string,
) (Transaction, error) {
	if strings.TrimSpace(reference) == "" {
		return Transaction{}, errors.New("transaction reference is required")
	}

	endpoint := c.baseURL + "/transaction/verify/" + url.PathEscape(reference)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Transaction{}, fmt.Errorf("create verification request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.secretKey)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Transaction{}, fmt.Errorf("verify Paystack transaction: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Transaction{}, fmt.Errorf(
			"Paystack verification returned HTTP %d",
			resp.StatusCode,
		)
	}

	var result verifyResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return Transaction{}, fmt.Errorf("decode Paystack response: %w", err)
	}

	if !result.Status {
		return Transaction{}, errors.New("Paystack verification was unsuccessful")
	}

	if result.Data.Reference != reference {
		return Transaction{}, errors.New("Paystack returned a different transaction reference")
	}

	if result.Data.Status != "success" {
		return Transaction{}, errors.New("Paystack transaction was not successful")
	}

	if result.Data.Currency != "NGN" {
		return Transaction{}, errors.New("Paystack transaction currency is not NGN")
	}

	if result.Data.Amount <= 0 {
		return Transaction{}, errors.New("Paystack transaction amount must be positive")
	}

	if result.Data.Domain != c.expectedDomain {
		return Transaction{}, errors.New("Paystack transaction domain does not match API key mode")
	}

	return result.Data, nil
}
