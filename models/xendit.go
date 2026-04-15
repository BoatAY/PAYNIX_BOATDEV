package models

import (
	"encoding/json"
	"time"
)

type WebhookEnvelope[T any] struct {
	Event      string `json:"event"`
	BusinessID string `json:"business_id"`
	APIVersion string `json:"api_version,omitempty"`
	Created    string `json:"created"`
	Data       T      `json:"data"`
}

/* ===========================
   SHARED MODELS
=========================== */

type BankAccount struct {
	AccountNumber     string `json:"account_number"`
	AccountHolderName string `json:"account_holder_name"`
	BankCode          string `json:"bank_code"`
}

type ReceiptNotification struct {
	EmailTo []string `json:"email_to"`
	EmailCC []string `json:"email_cc"`
}

/* ===========================
   PAYMENT WEBHOOK
=========================== */

type PaymentWebhook = WebhookEnvelope[PaymentData]

type PaymentData struct {
	ID                string          `json:"id"`
	Amount            int             `json:"amount"`
	Country           string          `json:"country"`
	Created           string          `json:"created"`
	Currency          string          `json:"currency"`
	PaymentRequestID  string          `json:"payment_request_id"`
	ReferenceID       string          `json:"reference_id"`
	Status            string          `json:"status"`
	CustomerID        *string         `json:"customer_id"`
	Description       *string         `json:"description"`
	PaymentMethod     PaymentMethod   `json:"payment_method"`
	Metadata          map[string]any  `json:"metadata"`
	PaymentDetail     json.RawMessage `json:"payment_detail"`
	FailureCode       *string         `json:"failure_code"`
	ChannelProperties json.RawMessage `json:"channel_properties"`
	Updated           string          `json:"updated"`
}

type PaymentMethod struct {
	ID                 string          `json:"id"`
	Type               string          `json:"type"`
	Reusability        string          `json:"reusability"`
	Status             string          `json:"status"`
	BusinessID         string          `json:"business_id,omitempty"`
	Country            string          `json:"country,omitempty"`
	OverTheCounter     *OverTheCounter `json:"over_the_counter,omitempty"`
	Card               json.RawMessage `json:"card,omitempty"`
	DirectBankTransfer json.RawMessage `json:"direct_bank_transfer,omitempty"`
	DirectDebit        json.RawMessage `json:"direct_debit,omitempty"`
	Ewallet            json.RawMessage `json:"ewallet,omitempty"`
	QRCode             json.RawMessage `json:"qr_code,omitempty"`
	QR                 json.RawMessage `json:"qr,omitempty"`
	VirtualAccount     json.RawMessage `json:"virtual_account,omitempty"`
	BillingInformation json.RawMessage `json:"billing_information,omitempty"`
	Actions            []any           `json:"actions,omitempty"`
	Description        string          `json:"description,omitempty"`
	Metadata           map[string]any  `json:"metadata"`
	Created            string          `json:"created"`
	Updated            string          `json:"updated"`
}

type OverTheCounter struct {
	ChannelCode       string               `json:"channel_code"`
	ChannelProperties OTCChannelProperties `json:"channel_properties"`
}

type OTCChannelProperties struct {
	CustomerName string `json:"customer_name"`
	ExpiresAt    string `json:"expires_at"`
	PaymentCode  string `json:"payment_code"`
}

/* ===========================
   FIXED VIRTUAL ACCOUNT
=========================== */

type FVAPaid struct {
	Updated                  string `json:"updated"`
	Created                  string `json:"created"`
	PaymentID                string `json:"payment_id"`
	CallbackVirtualAccountID string `json:"callback_virtual_account_id"`
	OwnerID                  string `json:"owner_id"`
	ExternalID               string `json:"external_id"`
	AccountNumber            string `json:"account_number"`
	BankCode                 string `json:"bank_code"`
	Amount                   int    `json:"amount"`
	TransactionTimestamp     string `json:"transaction_timestamp"`
	MerchantCode             string `json:"merchant_code"`
	ID                       string `json:"id"`
}

type FVACreate struct {
	ID             string    `json:"id"`
	OwnerID        string    `json:"owner_id"`
	ExternalID     string    `json:"external_id"`
	MerchantCode   string    `json:"merchant_code"`
	AccountNumber  string    `json:"account_number"`
	BankCode       string    `json:"bank_code"`
	Name           string    `json:"name"`
	IsClosed       bool      `json:"is_closed"`
	ExpirationDate time.Time `json:"expiration_date"`
	IsSingleUse    bool      `json:"is_single_use"`
	Status         string    `json:"status"`
	Created        time.Time `json:"created"`
	Updated        time.Time `json:"updated"`
}

/* ===========================
   BATCH DISBURSEMENT
=========================== */

type BatchDisbursementItem struct {
	BankAccountNumber string    `json:"bank_account_number"`
	BankAccountName   string    `json:"bank_account_name"`
	EmailTo           string    `json:"email_to"`
	ID                string    `json:"id"`
	Status            string    `json:"status"`
	BankReference     string    `json:"bank_reference"`
	ValidName         string    `json:"valid_name"`
	ExternalID        string    `json:"external_id"`
	Description       string    `json:"description"`
	BankCode          string    `json:"bank_code"`
	Amount            float64   `json:"amount"`
	Created           time.Time `json:"created"`
	Updated           time.Time `json:"updated"`
}

type BatchDisbursementSend struct {
	Disbursements        []BatchDisbursementItem `json:"disbursements"`
	TotalDisbursedCount  int                     `json:"total_disbursed_count"`
	TotalDisbursedAmount float64                 `json:"total_disbursed_amount"`
	TotalErrorCount      int                     `json:"total_error_count"`
	TotalErrorAmount     float64                 `json:"total_error_amount"`
	ID                   string                  `json:"id"`
	Status               string                  `json:"status"`
	ApproverID           string                  `json:"approver_id"`
	ApprovedAt           time.Time               `json:"approved_at"`
	TotalUploadedCount   int                     `json:"total_uploaded_count"`
	TotalUploadedAmount  float64                 `json:"total_uploaded_amount"`
	Reference            string                  `json:"reference"`
	UserID               string                  `json:"user_id"`
	Created              time.Time               `json:"created"`
	Updated              time.Time               `json:"updated"`
}

/* ===========================
   PAYOUT WEBHOOK
=========================== */

type PayoutWebhook = WebhookEnvelope[PayoutDataV2]

type PayoutDataV2 struct {
	ID                   string              `json:"id"`
	Created              time.Time           `json:"created"`
	Updated              time.Time           `json:"updated"`
	ReferenceID          string              `json:"reference_id"`
	BusinessID           string              `json:"business_id"`
	ChannelCode          string              `json:"channel_code"`
	ChannelProperties    BankAccount         `json:"channel_properties"`
	Currency             string              `json:"currency"`
	Amount               int                 `json:"amount"`
	Description          string              `json:"description"`
	ReceiptNotification  ReceiptNotification `json:"receipt_notification"`
	Status               string              `json:"status"`
	EstimatedArrivalTime time.Time           `json:"estimated_arrival_time"`
	Metadata             map[string]any      `json:"metadata"`
}

/* ===========================
   Credit Card WEBHOOK
=========================== */

type CardAuthenticationWebhook = WebhookEnvelope[CardAuthenticationData]

type CardAuthenticationData struct {
	ID             string   `json:"id"`
	ExternalID     string   `json:"external_id"`
	Amount         int      `json:"amount"`
	CardData       CardData `json:"card_data"`
	Status         string   `json:"status"`
	ECI            string   `json:"eci"`
	ThreeDSResult  string   `json:"three_ds_result"`
	ThreeDSVersion string   `json:"three_ds_version"`
}

type CardData struct {
	MaskedCardNumber string `json:"masked_card_number"`
	ExpMonth         string `json:"exp_month"`
	ExpYear          string `json:"exp_year"`
}

type CardTokenizationWebhook = WebhookEnvelope[CardTokenizationData]

type CardTokenizationData struct {
	ID         string `json:"id"`
	Status     string `json:"status"`
	ExternalID string `json:"external_id"`

	MaskedCardNumber    string `json:"masked_card_number"`
	CardExpirationMonth string `json:"card_expiration_month"`
	CardExpirationYear  string `json:"card_expiration_year"`

	CardInfo CardInfo `json:"card_info"`
}

type CardInfo struct {
	Bank        string `json:"bank"`
	Country     string `json:"country"`
	Type        string `json:"type"`
	Brand       string `json:"brand"`
	Fingerprint string `json:"fingerprint"`
}

/* ===========================
   Debit Card WEBHOOK
=========================== */

type LinkedAccountTokenWebhook struct {
	Event       string               `json:"event"`
	ID          string               `json:"id"`
	ChannelCode string               `json:"channel_code"`
	Type        string               `json:"type"`
	Timestamp   time.Time            `json:"timestamp"`
	Accounts    []LinkedAccountEntry `json:"accounts"`
}

type LinkedAccountEntry struct {
	ID             string `json:"id"`
	AccountDetails string `json:"account_details"`
	AccountHash    string `json:"account_hash"`
	Currency       string `json:"currency"`
	AccountType    string `json:"account_type"`
	Description    string `json:"description"`
}

type DirectDebitPaymentWebhook struct {
	Event           string         `json:"event"`
	ID              string         `json:"id"`
	BusinessID      string         `json:"business_id"`
	ReferenceID     string         `json:"reference_id"`
	PaymentMethodID string         `json:"payment_method_id"`
	ChannelCode     string         `json:"channel_code"`
	Currency        string         `json:"currency"`
	Amount          int            `json:"amount"`
	Description     string         `json:"description"`
	Status          string         `json:"status"`
	Metadata        map[string]any `json:"metadata"`
	Timestamp       time.Time      `json:"timestamp"`
	Created         time.Time      `json:"created"`
	Updated         time.Time      `json:"updated"`
}

type PaymentMethodExpiryWebhook struct {
	Event               string    `json:"event"`
	ID                  string    `json:"id"`
	BusinessID          string    `json:"business_id"`
	CustomerID          string    `json:"customer_id"`
	ExpirationTimestamp string    `json:"expiration_timestamp"`
	Timestamp           time.Time `json:"timestamp"`
}

type InvoiceWebhook struct {
	ID                     string    `json:"id"`
	ExternalID             string    `json:"external_id"`
	UserID                 string    `json:"user_id"`
	IsHigh                 bool      `json:"is_high"`
	PaymentMethod          string    `json:"payment_method"`
	Status                 string    `json:"status"`
	MerchantName           string    `json:"merchant_name"`
	Amount                 int       `json:"amount"`
	PaidAmount             int       `json:"paid_amount"`
	BankCode               string    `json:"bank_code"`
	PaidAt                 time.Time `json:"paid_at"`
	PayerEmail             string    `json:"payer_email"`
	Description            string    `json:"description"`
	AdjustedReceivedAmount int       `json:"adjusted_received_amount"`
	FeesPaidAmount         int       `json:"fees_paid_amount"`
	Updated                time.Time `json:"updated"`
	Created                time.Time `json:"created"`
	Currency               string    `json:"currency"`
	PaymentChannel         string    `json:"payment_channel"`
	PaymentDestination     string    `json:"payment_destination"`
}

/* ===========================
   REPORT WEBHOOK
=========================== */

type ReportWebhook = WebhookEnvelope[ReportData]

type ReportData struct {
	ID         string       `json:"id"`
	Type       string       `json:"type"`
	Status     string       `json:"status"`
	Filter     ReportFilter `json:"filter"`
	Format     string       `json:"format"`
	Currency   string       `json:"currency"`
	URL        string       `json:"url"`
	BusinessID string       `json:"business_id"`
	Created    string       `json:"created"`
	Updated    string       `json:"updated"`
}

type ReportFilter struct {
	From string `json:"from"`
	To   string `json:"to"`
}

/* ===========================
   CAPTURE WEBHOOK
=========================== */

type CaptureWebhook = WebhookEnvelope[CaptureData]

type CaptureData struct {
	ID                string          `json:"id"`
	PaymentRequestID  string          `json:"payment_request_id"`
	ReferenceID       string          `json:"reference_id"`
	Currency          string          `json:"currency"`
	AuthorizedAmount  int             `json:"authorized_amount"`
	CapturedAmount    int             `json:"captured_amount"`
	Status            string          `json:"status"`
	PaymentMethod     PaymentMethod   `json:"payment_method"`
	ChannelProperties json.RawMessage `json:"channel_properties"`
	Created           string          `json:"created"`
	Updated           string          `json:"updated"`
	Metadata          map[string]any  `json:"metadata"`
}

type CaptureWebhookV3 = WebhookEnvelope[CaptureDataV3]

type CaptureDataV3 struct {
	PaymentID        string          `json:"payment_id"`
	BusinessID       string          `json:"business_id"`
	ReferenceID      string          `json:"reference_id"`
	PaymentRequestID string          `json:"payment_request_id"`
	CustomerID       string          `json:"customer_id"`
	Type             string          `json:"type"`
	Country          string          `json:"country"`
	Currency         string          `json:"currency"`
	RequestAmount    int             `json:"request_amount"`
	CaptureMethod    string          `json:"capture_method"`
	ChannelCode      string          `json:"channel_code"`
	Status           string          `json:"status"`
	Captures         []CaptureItem   `json:"captures"`
	PaymentDetails   json.RawMessage `json:"payment_details"` // 👈 keep flexible
	Created          string          `json:"created"`
	Updated          string          `json:"updated"`
}

type CaptureItem struct {
	CaptureID        string `json:"capture_id"`
	CaptureTimestamp string `json:"capture_timestamp"`
	CaptureAmount    int    `json:"capture_amount"`
}

/* ===========================
   REFUND WEBHOOK
=========================== */

type RefundWebhook = WebhookEnvelope[RefundData]

type RefundData struct {
	ID                string         `json:"id"`
	PaymentID         string         `json:"payment_id"`
	InvoiceID         string         `json:"invoice_id"`
	Amount            string         `json:"amount"` // NOTE: string in payload
	PaymentMethodType string         `json:"payment_method_type"`
	ChannelCode       string         `json:"channel_code"`
	Currency          string         `json:"currency"`
	Status            string         `json:"status"`
	Reason            string         `json:"reason"`
	ReferenceID       string         `json:"reference_id"`
	FailureCode       *string        `json:"failure_code"`
	RefundFeeAmount   *string        `json:"refund_fee_amount"`
	Created           string         `json:"created"`
	Updated           string         `json:"updated"`
	Metadata          map[string]any `json:"metadata"`
}

/* ===========================
   Payment Request WEBHOOK
=========================== */

type PaymentRequestWebhook = WebhookEnvelope[PaymentRequestData]

type PaymentRequestData struct {
	PaymentRequestID  string         `json:"payment_request_id"`
	BusinessID        string         `json:"business_id"`
	ReferenceID       string         `json:"reference_id"`
	Description       string         `json:"description"`
	Country           string         `json:"country"`
	Currency          string         `json:"currency"`
	Status            string         `json:"status"`
	CaptureMethod     string         `json:"capture_method"`
	ChannelCode       string         `json:"channel_code"`
	CustomerID        *string        `json:"customer_id"`
	RequestAmount     int            `json:"request_amount"`
	ChannelProperties map[string]any `json:"channel_properties"` // keep flexible
	Type              string         `json:"type"`
	Actions           []any          `json:"actions"`
	Created           string         `json:"created"`
	Updated           string         `json:"updated"`
}

/* ===========================
   Payment Token  WEBHOOK
=========================== */

type PaymentTokenWebhookV3 = WebhookEnvelope[PaymentTokenDataV3]

type PaymentTokenDataV3 struct {
	Status         string          `json:"status"`
	PaymentTokenID string          `json:"payment_token_id"`
	ReferenceID    string          `json:"reference_id"`
	Currency       string          `json:"currency"`
	Country        string          `json:"country"`
	Created        string          `json:"created"`
	Updated        string          `json:"updated"`
	ChannelCode    string          `json:"channel_code"`
	ChannelProps   ChannelPropsV3  `json:"channel_properties"`
	TokenDetails   json.RawMessage `json:"token_details"` // flexible
}

type ChannelPropsV3 struct {
	CardDetails      CardDetails `json:"card_details"`
	SkipThreeDS      bool        `json:"skip_three_ds"`
	SuccessReturnURL string      `json:"success_return_url"`
	FailureReturnURL string      `json:"failure_return_url"`
	CardOnFileType   string      `json:"card_on_file_type"`
}

type CardDetails struct {
	MaskedCardNumber string `json:"masked_card_number"`
	ExpiryMonth      string `json:"expiry_month"`
	ExpiryYear       string `json:"expiry_year"`
	Fingerprint      string `json:"fingerprint"`
	Type             string `json:"type"`
	Network          string `json:"network"`
	Country          string `json:"country"`
	Issuer           string `json:"issuer"`
}

/* ===========================
	Recurring WEBHOOK
=========================== */

type RecurringPlanWebhook = WebhookEnvelope[RecurringPlanData]

type RecurringPlanData struct {
	ID                  string                   `json:"id"`
	Created             string                   `json:"created"`
	Updated             string                   `json:"updated"`
	ReferenceID         string                   `json:"reference_id"`
	CustomerID          string                   `json:"customer_id"`
	RecurringAction     string                   `json:"recurring_action"`
	PaymentMethods      []RecurringPaymentMethod `json:"payment_methods"`
	Currency            string                   `json:"currency"`
	Amount              int                      `json:"amount"`
	ScheduleID          string                   `json:"schedule_id"`
	Schedule            RecurringSchedule        `json:"schedule"`
	ImmediateActionType string                   `json:"immediate_action_type"`
	FailedCycleAction   string                   `json:"failed_cycle_action"`
	NotificationConfig  NotificationConfig       `json:"notification_config"`
	Status              string                   `json:"status"`
	Metadata            map[string]any           `json:"metadata"`
}

type RecurringPaymentMethod struct {
	PaymentMethodID string `json:"payment_method_id"`
	Rank            int    `json:"rank"`
}

type RecurringSchedule struct {
	ReferenceID                string `json:"reference_id"`
	Interval                   string `json:"interval"`
	IntervalCount              int    `json:"interval_count"`
	Created                    string `json:"created"`
	Updated                    string `json:"updated"`
	TotalRecurrence            int    `json:"total_recurrence"`
	AnchorDate                 string `json:"anchor_date"`
	RetryInterval              string `json:"retry_interval"`
	RetryIntervalCount         int    `json:"retry_interval_count"`
	TotalRetry                 int    `json:"total_retry"`
	FailedAttemptNotifications []int  `json:"failed_attempt_notifcations"`
}

type NotificationConfig struct {
	RecurringCreated   []string `json:"recurring_created"`
	RecurringSucceeded []string `json:"recurring_succeeded"`
	RecurringFailed    []string `json:"recurring_failed"`
}

/* ===========================
	QR WEBHOOK
=========================== */

type QRPaymentWebhook = WebhookEnvelope[QRPaymentData]

type QRPaymentData struct {
	ID            string          `json:"id"`
	BusinessID    string          `json:"business_id"`
	Currency      string          `json:"currency"`
	Amount        int             `json:"amount"`
	Status        string          `json:"status"`
	Created       string          `json:"created"`
	QRID          string          `json:"qr_id"`
	QRString      string          `json:"qr_string"`
	ReferenceID   string          `json:"reference_id"`
	Type          string          `json:"type"`
	ChannelCode   string          `json:"channel_code"`
	ExpiresAt     string          `json:"expires_at"`
	Metadata      map[string]any  `json:"metadata"`
	PaymentDetail QRPaymentDetail `json:"payment_detail"`
}

type QRPaymentDetail struct {
	ReceiptID string `json:"receipt_id"`
	Source    string `json:"source"`
}

/* ===========================
	Paymeny session WEBHOOK
=========================== */

type PaymentSessionWebhook = WebhookEnvelope[PaymentSessionData]

type PaymentSessionData struct {
	ID                     string         `json:"id"`
	AllowedPaymentChannels []string       `json:"allowed_payment_channels"`
	Amount                 int            `json:"amount"`
	ChannelProperties      ChannelPropsPS `json:"channel_properties"`
	Country                string         `json:"country"`
	Created                string         `json:"created"`
	Currency               string         `json:"currency"`
	CustomerID             string         `json:"customer_id"`
	Description            string         `json:"description"`
	ExpiresAt              string         `json:"expires_at"`
	Locale                 string         `json:"locale"`
	Metadata               map[string]any `json:"metadata"`
	Mode                   string         `json:"mode"`
	PaymentLinkURL         string         `json:"payment_link_url"`
	PaymentRequestID       string         `json:"payment_request_id"`
	PaymentTokenID         string         `json:"payment_token_id"`
	ReferenceID            string         `json:"reference_id"`
	SuccessReturnURL       string         `json:"success_return_url"`
	CancelReturnURL        string         `json:"cancel_return_url"`
	SessionType            string         `json:"session_type"`
	Status                 string         `json:"status"`
	Updated                string         `json:"updated"`
}

type ChannelPropsPS struct {
	Cards CardChannelProps `json:"cards"`
}

type CardChannelProps struct {
	BinWhitelist   []string `json:"bin_whitelist"`
	MidLabel       string   `json:"mid_label"`
	CardOnFileType string   `json:"cardonfile_type"`
}

/* ===========================
	Payout v3 WEBHOOK
=========================== */

type PayoutWebhookV3 = WebhookEnvelope[PayoutDataV3]

type PayoutDataV3 struct {
	PayoutID             string         `json:"payout_id"`
	Status               string         `json:"status"`
	ReferenceID          string         `json:"reference_id"`
	Type                 string         `json:"type"`
	SourceCurrency       string         `json:"source_currency"`
	SourceAmount         int            `json:"source_amount"`
	RecipientCurrency    string         `json:"recipient_currency"`
	RecipientAmount      int            `json:"recipient_amount"`
	Sender               Party          `json:"sender"`
	Recipient            RecipientParty `json:"recipient"`
	SourceOfFund         string         `json:"source_of_fund"`
	PurposeCode          string         `json:"purpose_code"`
	Description          string         `json:"description"`
	Created              string         `json:"created"`
	Updated              string         `json:"updated"`
	EstimatedArrivalTime string         `json:"estimated_arrival_time"`
	BusinessID           string         `json:"business_id"`
	Metadata             map[string]any `json:"metadata"`
}

type Address struct {
	City        string `json:"city"`
	Country     string `json:"country"`
	PostalCode  int    `json:"postal_code"`
	StreetLine1 string `json:"street_line1"`
}

type IndividualDetail struct {
	DateOfBirth string `json:"date_of_birth"`
	GivenNames  string `json:"given_names"`
	Nationality string `json:"nationality"`
	Surname     string `json:"surname"`
}

type Party struct {
	Addresses        []Address        `json:"addresses"`
	IndividualDetail IndividualDetail `json:"individual_detail"`
	KYCDocuments     map[string]any   `json:"kyc_documents"`
	Type             string           `json:"type"`
}

type RecipientParty struct {
	Addresses        []Address         `json:"addresses"`
	IdentityAccounts []IdentityAccount `json:"identity_accounts"`
	IndividualDetail IndividualDetail  `json:"individual_detail"`
	MobileNumber     string            `json:"mobile_number"`
	Relationship     string            `json:"relationship"`
	RoutingType1     string            `json:"routing_type_1"`
	RoutingValue1    string            `json:"routing_value_1"`
	Type             string            `json:"type"`
}

type IdentityAccount struct {
	Company    string         `json:"company"`
	Properties map[string]any `json:"properties"`
	Type       string         `json:"type"`
}

/* ===========================
	Payout Link WEBHOOK
=========================== */

type PayoutLinkWebhook = WebhookEnvelope[PayoutLinkData]

type PayoutLinkData struct {
	ID          string `json:"id"`
	Created     string `json:"created"`
	Updated     string `json:"updated"`
	ReferenceID string `json:"reference_id"`
	BusinessID  string `json:"business_id"`

	RecipientContactType   string `json:"recipient_contact_type"`
	RecipientContactDetail string `json:"recipient_contact_detail"`

	IdempotencyKey    string `json:"idempotency_key"`
	PasscodeExpiresAt string `json:"passcode_expires_at"`

	Currency  string `json:"currency"`
	ExpiresAt string `json:"expires_at"`
	Status    string `json:"status"`

	SigningEntity string `json:"signing_entity"`

	RecipientDetailSnapshot RecipientDetailSnapshot `json:"recipient_detail_snapshot"`
}

type RecipientDetailSnapshot struct {
	BankCode          string `json:"bank_code"`
	AccountType       string `json:"account_type"`
	AccountNumber     string `json:"account_number"`
	AccountHolderName string `json:"account_holder_name"`
}
