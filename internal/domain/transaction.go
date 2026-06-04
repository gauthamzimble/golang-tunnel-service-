// Package domain contains the core business models for the pos-transport service.
//
// In Hexagonal Architecture, the "domain" is the innermost layer.
// It defines WHAT data looks like — but NOT how it's stored or transported.
// Nothing in this package should import from adapters, ports, or external libraries.
package domain

// --------------------------------------------------------------------------
// Request Models  (what Postman / Flutter sends us)
// --------------------------------------------------------------------------

// RequestHeader carries metadata about the incoming request.
// Think of it like the "envelope" around a letter — it tells us
// where the request wants to go and how to track it.
type RequestHeader struct {
	RequestID string `json:"request_id"` // unique ID so we can trace this request
	Method    string `json:"method"`     // HTTP method (POST, GET …)
	Path      string `json:"path"`       // target path on the backend
}

// Extensions holds any extra, custom key-value pairs the caller wants
// to attach.  Using a map keeps it flexible — new fields can be added
// without changing the struct.
type Extensions struct {
	CustomerID string `json:"customerId,omitempty"`
}

// RequestPayload is the actual business data inside the request.
// This is the "letter" inside the envelope.
type RequestPayload struct {
	OrgID          string     `json:"orgId"`
	MerchID        string     `json:"merchId"`
	LifecycleRefID string     `json:"lifecycleRefId"`
	RequestType    string     `json:"requestType"`
	ServiceID      string     `json:"serviceId"`
	Extensions     Extensions `json:"extensions"`
	TotalAmt       float64    `json:"totalAmt"`
	Currency       string     `json:"currency"`
	PaymentType    string     `json:"paymentType"`
}

// TransactionRequest is the top-level object we expect from the caller.
// It combines the header (metadata) and the payload (business data).
type TransactionRequest struct {
	Header  RequestHeader  `json:"header"`
	Payload RequestPayload `json:"payload"`
}

// --------------------------------------------------------------------------
// Response Models  (what we send back to Postman / Flutter)
// --------------------------------------------------------------------------

// ResponseHeader mirrors the request header so the caller can correlate
// responses with their original requests.
type ResponseHeader struct {
	RequestID string `json:"request_id"`
	Status    any    `json:"status"` // Using 'any' so it accepts both "SUCCESS" and 202
}

// ResponsePayload carries the backend's answer.
type ResponsePayload struct {
	Message        string  `json:"message"`
	LifecycleRefID string  `json:"lifecycleRefId"`
	ApprovedAmt    float64 `json:"approvedAmt,omitempty"`
}

// TransactionResponse is what we return to the caller.
type TransactionResponse struct {
	Header  ResponseHeader  `json:"header"`
	Payload ResponsePayload `json:"payload"`
}

// --------------------------------------------------------------------------
// Error Response  (returned when something goes wrong)
// --------------------------------------------------------------------------

// ErrorResponse is a simple, consistent error envelope.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}
