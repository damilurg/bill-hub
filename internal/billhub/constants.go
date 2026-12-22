package billhub

import "time"

// HTTP request / response size limits (bytes).
const (
	MaxShortJSONBodyBytes   int64 = 8_000
	MaxSmallJSONBodyBytes   int64 = 20_000
	MaxWebhookJSONBodyBytes int64 = 32_000
	MaxReceiptJSONBodyBytes int64 = 2_000_000
	MaxPDFPayloadJSONBytes  int64 = 8 << 20 // ~5 MiB raw PDF encoded as base64 JSON
	MaxPDFFileBytes               = 5 << 20

	MaxHTTPBodySmall  int64 = 1 << 20 // 1 MiB for provider JSON responses
	MaxHTTPBodyMedium int64 = 2 << 20 // 2 MiB for provider HTML / larger JSON responses
	MaxHTTPBodyLarge  int64 = 8 << 20 // 8 MiB for Gazprom SPA JS bundle
)

// Network timeouts and cache windows.
const (
	ProviderHTTPTimeout   = 15 * time.Second
	MydomHTTPTimeout      = 10 * time.Second
	GasBootstrapCacheTTL  = 15 * time.Minute
	MinMydomTokenLength   = 10
	GasOpenWindowStartDay = 10
	HeatWindowStartDay    = 20
	HeatWindowEndDay      = 25
)

// Auth and session limits.
const (
	CookieName              = "bill_hub_session"
	SessionSeconds          = 7 * 24 * 60 * 60
	SessionClockSkewSeconds = 30
	MaxPasswordLength       = 256
	MaxSessionTokenLength   = 2048

	LoginLockoutWindow = 15 * time.Minute
	LoginMaxAttempts   = 8

	scryptN      = 32768
	scryptR      = 8
	scryptP      = 1
	scryptKeyLen = 64
)

// Domain validation bounds.
const (
	MaxAccountMeters       = 12
	MaxMeterLabelRunes     = 80
	MaxReceiptTitleRunes   = 120
	MaxReceiptAccountRunes = 40
	MaxReceiptFileRunes    = 120
	MaxReceiptMetaRunes    = 100
	MaxReceiptNotesRunes   = 500
	MaxReceiptDateRunes    = 10
	MaxReceiptItems        = 40
	MaxReceiptItemName     = 100
	MaxReceiptItemUnit     = 20
	MaxMoneyAmountSom      = 10_000_000
	MaxIntegrationAccLen   = 40
	MaxIntegrationISPAcc   = 60
	MaxIntegrationPhoneLen = 32
	MaxIntegrationPlanLen  = 100
	MaxIntegrationTokenLen = 2048
	MinBillingDay          = 1
	MaxBillingDay          = 28
)

// Database connection pool tuning.
const (
	DBMaxOpenConns    = 10
	DBMaxIdleConns    = 5
	DBConnMaxLifetime = 30 * time.Minute
	DBConnMaxIdleTime = 5 * time.Minute
)

// PDF extraction and decompression safety budgets.
const (
	MaxPDFDecompressedStreamBytes int64 = 4 << 20  // per single FlateDecode object stream
	MaxPDFTotalDecompressedBytes  int64 = 16 << 20 // aggregate budget per PDF to block zip bombs
	MaxPDFBfRangeSpan                   = 512
	MaxPDFPreviewRunes                  = 400
	PDFKernSpaceThreshold               = -220.0
	PDFSameLineYDelta                   = 2.0
	PDFRowGroupYDelta                   = 4.0
	PDFDefaultFontSize                  = 10.0
	PDFMinValidBytes                    = 16
)

// Payment receipt reconciliation scoring and bank-commission tolerances.
const (
	// MatchAmountToleranceSom absorbs small bank commission / rounding differences (up to 1 KGS).
	MatchAmountToleranceSom = 1.0
	// PaidSettlementToleranceSom treats bills paid within 0.50 KGS of billed total as fully settled.
	PaidSettlementToleranceSom = 0.5

	MatchScoreExactAmount   = 50
	MatchScorePartialAmount = 10
	MatchScoreAccount       = 60
	MatchScoreCategory      = 30
	MatchMinConfidenceScore = 50
)
