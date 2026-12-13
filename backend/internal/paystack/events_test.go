package paystack

import "testing"

func TestParseDVAChargeSuccess(t *testing.T) {
	body := []byte(`{
		"event":"charge.success",
		"data":{
			"status":"success",
			"reference":"salary-123",
			"amount":50000000,
			"currency":"NGN",
			"authorization":{
				"channel":"dedicated_nuban",
				"receiver_bank_account_number":"9930000902",
				"receiver_bank":"Test Bank"
			}
		}
	}`)

	data, err := ParseDVAChargeSuccess(body)
	if err != nil {
		t.Fatal(err)
	}

	if data.Reference != "salary-123" ||
		data.Amount != 50000000 ||
		data.Authorization.ReceiverBankAccountNumber != "9930000902" {
		t.Fatalf("unexpected parsed event: %+v", data)
	}
}

func TestParseDVAChargeSuccessRejectsInvalidEvents(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"malformed JSON", `{`},
		{"wrong event", `{"event":"charge.failed"}`},
		{"unsuccessful charge", `{"event":"charge.success","data":{"status":"failed"}}`},
		{"wrong currency", `{"event":"charge.success","data":{"status":"success","reference":"r1","amount":100,"currency":"USD","authorization":{"channel":"dedicated_nuban","receiver_bank_account_number":"123"}}}`},
		{"wrong channel", `{"event":"charge.success","data":{"status":"success","reference":"r1","amount":100,"currency":"NGN","authorization":{"channel":"card","receiver_bank_account_number":"123"}}}`},
		{"missing receiving account", `{"event":"charge.success","data":{"status":"success","reference":"r1","amount":100,"currency":"NGN","authorization":{"channel":"dedicated_nuban"}}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ParseDVAChargeSuccess([]byte(tt.body)); err == nil {
				t.Fatal("expected invalid event to be rejected")
			}
		})
	}
}
