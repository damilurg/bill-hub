package billhub

// Standard simple responses.

type OKResponse struct {
	OK bool `json:"ok"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type HealthResponse struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
	Timezone  string `json:"timezone"`
}

// Auth DTOs.

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Readings & submission DTOs.

type SaveReadingRequest struct {
	Provider string         `json:"provider"`
	Period   string         `json:"period"`
	Values   map[string]any `json:"values"`
}

type SaveReadingResponse struct {
	OK     bool   `json:"ok"`
	Status string `json:"status"`
}

type SubmitReadingRequest struct {
	Confirmed bool   `json:"confirmed"`
	ID        string `json:"id"`
	Version   string `json:"version"`
}

// State & export DTOs.

type StateResponse struct {
	Accounts     []Account                 `json:"accounts"`
	Readings     []Reading                 `json:"readings"`
	Receipts     []Receipt                 `json:"receipts"`
	Integrations map[string]map[string]any `json:"integrations"`
	EnvHints     map[string]bool           `json:"envHints"`
}

type ExportPayload struct {
	Format     int       `json:"format"`
	Standard   string    `json:"standard"`
	Currency   string    `json:"currency"`
	Timezone   string    `json:"timezone"`
	ExportedAt string    `json:"exportedAt"`
	Accounts   []Account `json:"accounts"`
	Readings   []Reading `json:"readings"`
	Receipts   []Receipt `json:"receipts"`
}

// Integrations DTOs.

type IntegrationsResponse struct {
	Integrations map[string]map[string]any `json:"integrations"`
	EnvHints     map[string]bool           `json:"envHints"`
}

type SaveIntegrationRequest struct {
	Kind   string         `json:"kind"`
	Config map[string]any `json:"config"`
}

type SaveIntegrationResponse struct {
	OK       bool            `json:"ok"`
	Kind     string          `json:"kind"`
	Config   map[string]any  `json:"config"`
	Updated  string          `json:"updated"`
	EnvHints map[string]bool `json:"envHints"`
}

// Receipts CRUD DTOs.

type SaveReceiptResponse struct {
	OK      bool    `json:"ok"`
	Receipt Receipt `json:"receipt"`
}

type DeleteReceiptRequest struct {
	ID string `json:"id"`
}

type DeleteReceiptResponse struct {
	OK      bool   `json:"ok"`
	Deleted string `json:"deleted"`
}

// Provider channel diagnostics DTOs.

type WaterChannelStatus struct {
	Name     string              `json:"name"`
	Provider string              `json:"provider"`
	OK       bool                `json:"ok"`
	Account  string              `json:"account"`
	Address  string              `json:"address,omitempty"`
	Meters   []WaterInquiryMeter `json:"meters"`
	Detail   string              `json:"detail"`
}

type GasChannelStatus struct {
	Name     string `json:"name"`
	Provider string `json:"provider"`
	OK       bool   `json:"ok"`
	Account  string `json:"account"`
	Status   string `json:"status"`
	Detail   string `json:"detail"`
}

type ElectricityChannelStatus struct {
	OK       bool   `json:"ok"`
	Account  string `json:"account"`
	Provider string `json:"provider"`
	Status   string `json:"status"`
	Detail   string `json:"detail"`
}

type ProviderChannelsMap struct {
	Water       WaterChannelStatus       `json:"water"`
	Gas         GasChannelStatus         `json:"gas"`
	Electricity ElectricityChannelStatus `json:"electricity"`
}

type ProviderChannelsResponse struct {
	OK        bool                `json:"ok"`
	Timestamp string              `json:"timestamp"`
	Channels  ProviderChannelsMap `json:"channels"`
}

// Receipt sync, PDF import, reconciliation & payment webhook DTOs.

type SyncReceiptsRequest struct {
	Category string `json:"category"`
	Period   string `json:"period"`
	Account  string `json:"account"`
	Phone    string `json:"phone"`
	Token    string `json:"token"`
	Live     bool   `json:"live"`
}

type SyncReceiptsResponse struct {
	OK       bool                 `json:"ok"`
	Message  string               `json:"message"`
	Receipts []Receipt            `json:"receipts"`
	Receipt  *Receipt             `json:"receipt"`
	Homeline *HomelineBillingInfo `json:"homeline"`
}

type ParsePDFRequest struct {
	FileName string `json:"fileName"`
	FileData string `json:"fileData"`
	Period   string `json:"period"`
	Save     bool   `json:"save"`
}

type ParsePDFResponse struct {
	OK       bool                  `json:"ok"`
	Kind     string                `json:"kind,omitempty"`
	Matched  *bool                 `json:"matched,omitempty"`
	Payment  *ParsedPaymentReceipt `json:"payment,omitempty"`
	Parsed   *ParsedPDFReceipt     `json:"parsed,omitempty"`
	Receipt  *Receipt              `json:"receipt,omitempty"`
	Receipts any                   `json:"receipts,omitempty"`
	Message  string                `json:"message,omitempty"`
}

type ReconcileRequest struct {
	Period string `json:"period"`
}

type ReconcileCheck struct {
	Provider string `json:"provider"`
	Status   string `json:"status"`
	Amount   string `json:"amount,omitempty"`
	Balance  string `json:"balance,omitempty"`
	Detail   string `json:"detail"`
}

type ReconcileResponse struct {
	OK      bool             `json:"ok"`
	Updated []Receipt        `json:"updated"`
	Checks  []ReconcileCheck `json:"checks"`
	Message string           `json:"message"`
}

type IngestPaymentRequest struct {
	Text          string `json:"text"`
	Bank          string `json:"bank"`
	Amount        string `json:"amount"`
	Account       string `json:"account"`
	TransactionID string `json:"transactionId"`
	PaidDate      string `json:"paidDate"`
	CategoryHint  string `json:"category"`
}

type IngestPaymentResponse struct {
	OK      bool                 `json:"ok"`
	Matched bool                 `json:"matched"`
	Payment ParsedPaymentReceipt `json:"payment"`
	Receipt *Receipt             `json:"receipt,omitempty"`
	Message string               `json:"message"`
}
