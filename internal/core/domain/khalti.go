package domain

type PaymentInitiateRequest struct {
	Amount        int64  `json:"amount"`
	PurchaseID    string `json:"purchase_id"`
	CustomerName  string `json:"customer_name"`
	CustomerEmail string `json:"customer_email"`
	ReturnURL     string `json:"return_url"`
	WebsiteURL    string `json:"website_url"`
}

type PaymentInitiateResponse struct {
	Pidx       string `json:"pidx"`
	PaymentURL string `json:"payment_url"`
}

type PaymentLookupResponse struct {
	Status string `json:"status"`
	Amount int64  `json:"total_amount"`
	Pidx   string `json:"pidx"`
}
