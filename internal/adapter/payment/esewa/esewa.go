package esewa

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/brainztechs/edu-quest/internal/common/utils"
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type EsewaClient struct {
	baseURL   string
	secretKey string
	http      *http.Client
}

func NewEsewaClient() port.EsewaClientService {
	return &EsewaClient{
		baseURL:   "https://rc-epay.esewa.com.np/api/epay/main/v2/form",
		secretKey: "8gBm/:&EnhH.1/q",
		http:      &http.Client{},
	}
}

func (c *EsewaClient) InitiatePayment(ctx context.Context, req domain.EsewaPaymentInitiationRequest) (*domain.EsewaPaymentInitiationResponse, error) {
	transactionUUID := uuid.New()
	sig, signedFields := utils.GenerateSignature(req.TotalAmount, transactionUUID.String(), "EPAYTEST", c.secretKey)

	fmt.Println("Amount:", req.Amount)
	fmt.Println("Tax Amount:", req.TaxAmount)
	fmt.Println("Total Amount:", req.TotalAmount)
	fmt.Println("Message: ", signedFields)
	fmt.Println("Signature: ", sig)

	payload := map[string]any{
		"amount":                  req.Amount,
		"failure_url":             req.FailureURL,
		"product_delivery_charge": "0",
		"product_service_charge":  "0",
		"product_code":            "EPAYTEST",
		"signagure":               sig,
		"signed_field_names":      signedFields,
		"success_url":             req.SuccessURL,
		"tax_amount":              req.TaxAmount,
		"total_amount":            req.TotalAmount,
		"transaction_uuid":        transactionUUID.String(),
	}

	body, _ := json.Marshal(payload)

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL,
		bytes.NewBuffer(body),
	)
	if err != nil {
		return nil, err
	}

	request.Header.Set("Authorization", "Key "+c.secretKey)
	request.Header.Set("Content-Type", "application/json")

	response, err := c.http.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if response.StatusCode > 299 {
		b, _ := io.ReadAll(response.Body)
		return nil, fmt.Errorf("esewa responded with %d: %s", response.StatusCode, string(b))
	}

	var res struct {
		Token string `json:"token"`
	}

	if err := json.NewDecoder(response.Body).Decode(&res); err != nil {
		return nil, err
	}

	return &domain.EsewaPaymentInitiationResponse{
		Token: res.Token,
	}, nil
}
