package khalti

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
)

type KhaltiClient struct {
	baseURL   string
	secretKey string
	http      *http.Client
}

func NewKhaltiClient() port.KhaltiClientService {
	return &KhaltiClient{
		baseURL:   "https://dev.khalti.com/api/v2/epayment",
		secretKey: os.Getenv("KHALTI_SECRET_KEY"),
		http:      &http.Client{},
	}
}

func (c *KhaltiClient) InitiatePayment(ctx context.Context, req domain.PaymentInitiateRequest) (*domain.PaymentInitiateResponse, error) {
	payload := map[string]any{
		"amount":              req.Amount,
		"purchase_order_id":   req.PurchaseID,
		"purchase_order_name": req.CustomerName,
		"return_url":          req.ReturnURL,
		"website_url":         req.WebsiteURL,
	}

	body, _ := json.Marshal(payload)

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/initiate/", bytes.NewBuffer(body))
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
		return nil, fmt.Errorf("khalti responded with: %d", response.StatusCode)
	}

	var res struct {
		Pidx       string `json:"pidx"`
		PaymentURL string `json:"payment_url"`
	}

	if err := json.NewDecoder(response.Body).Decode(&res); err != nil {
		return nil, err
	}

	return &domain.PaymentInitiateResponse{
		Pidx:       res.Pidx,
		PaymentURL: res.PaymentURL,
	}, nil
}

func (c *KhaltiClient) LookupPayment(ctx context.Context, pidx string) (*domain.PaymentLookupResponse, error) {
	body, _ := json.Marshal(map[string]string{
		"pidx": pidx,
	})

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/lookup/", bytes.NewBuffer(body))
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
		return nil, fmt.Errorf("khalti responded with error code: %d", response.StatusCode)
	}

	var res struct {
		Status string `json:"status"`
		Amount int64  `json:"total_amount"`
		Pidx   string `json:"pidx"`
	}

	if err := json.NewDecoder(response.Body).Decode(&res); err != nil {
		return nil, err
	}

	return &domain.PaymentLookupResponse{
		Status: res.Status,
		Amount: res.Amount,
		Pidx:   res.Pidx,
	}, nil
}
