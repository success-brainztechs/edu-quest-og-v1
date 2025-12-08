package domain

type EsewaPaymentInitiationRequest struct {
	Amount                string `json:"amount"`
	FailureURL            string `json:"failure_url"`
	ProductDeliveryCharge string `json:"product_delivery_charge"`
	ProductServiceCharge  string `json:"product_service_charge"`
	ProductCode           string `json:"product_code"`
	Signature             string `json:"signature"`
	SignedFieldNames      string `json:"signed_field_names"`
	SuccessURL            string `json:"success_url"`
	TaxAmount             string `json:"tax_amount"`
	TotalAmount           string `json:"total_amount"`
	TransactionUUID       string `json:"transaction_uuid"`
}

type EsewaPaymentInitiationResponse struct {
	Token string `json:"token"`
}

type EsewaPaymentCompletionResponse struct {
	TransactionCode  string `json:"transaction_code"`
	Status           string `json:"status"`
	TotalAmount      string `json:"total_amount"`
	TransactionUUID  string `json:"transaction_uuid"`
	ProductCode      string `json:"product_code"`
	SignedFieldNames string `json:"signed_field_names"`
	Signature        string `json:"signature"`
	PaymentURL       string `json:"payment_url"`
}

type EsewaPaymentStatusCheckingResponse struct {
	ProductCode     string `json:"product_code"`
	TransactionUUID string `json:"transaction_uuid"`
	TotalAmount     string `json:"total_amount"`
	Status          string `json:"status"`
	RefId           string `json:"ref_id"`
}
