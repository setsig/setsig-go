package setsig

import (
	"encoding/json"
	"time"
)

// TokenFormat defines the visual output format for a generated dynamic token.
type TokenFormat string

const (
	TokenFormatRaw     TokenFormat = "raw"
	TokenFormatDataURL TokenFormat = "data_url"
	TokenFormatSVG     TokenFormat = "svg"
)

// GenerateTokenRequest contains parameters to generate a dynamic presence QR token.
type GenerateTokenRequest struct {
	VenueID           string            `json:"venue_id"`
	TTLSeconds        int               `json:"ttl_seconds,omitempty"`
	BindToClientToken string            `json:"bind_to_client_token,omitempty"`
	Format            TokenFormat       `json:"format,omitempty"`
	Metadata          map[string]string `json:"metadata,omitempty"`
}

// GenerateTokenResponse contains the generated token payload and visual renderings.
type GenerateTokenResponse struct {
	TokenID      string    `json:"token_id"`
	VenueID      string    `json:"venue_id"`
	QRPayload    string    `json:"qr_payload"`
	TTLRemaining int       `json:"ttl_remaining"`
	ExpiresAt    time.Time `json:"expires_at"`
	QRDataURL    string    `json:"qr_data_url,omitempty"`
	QRSVG        string    `json:"qr_svg,omitempty"`
}

// UnmarshalJSON accepts expires_at as either a Unix timestamp integer (setsig-backend) or RFC3339 string.
func (g *GenerateTokenResponse) UnmarshalJSON(data []byte) error {
	type Alias GenerateTokenResponse
	aux := &struct {
		ExpiresAt json.RawMessage `json:"expires_at"`
		*Alias
	}{
		Alias: (*Alias)(g),
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if len(aux.ExpiresAt) > 0 && string(aux.ExpiresAt) != "null" {
		var unixSec int64
		if err := json.Unmarshal(aux.ExpiresAt, &unixSec); err == nil {
			g.ExpiresAt = time.Unix(unixSec, 0).UTC()
		} else {
			var t time.Time
			if err := json.Unmarshal(aux.ExpiresAt, &t); err == nil {
				g.ExpiresAt = t
			}
		}
	}
	return nil
}

// ClientBinding binds a verification session to a client device token and user hash.
type ClientBinding struct {
	ClientToken      string `json:"client_token"`
	UserRef          string `json:"user_ref,omitempty"`
	UserIdentityHash string `json:"user_identity_hash,omitempty"`
	UserHash         string `json:"user_hash,omitempty"`
}

// Telemetry holds device location and sensor telemetry for geofence verification.
type Telemetry struct {
	Latitude       float64  `json:"latitude"`
	Longitude      float64  `json:"longitude"`
	AccuracyMeters float64  `json:"accuracy_meters"`
	AltitudeMeters *float64 `json:"altitude_meters,omitempty"`
}

// Attestation carries hardware attestation proof (ios_app_attest, google_play_integrity, or web_none).
type Attestation struct {
	Platform string `json:"platform,omitempty"`
	Provider string `json:"provider,omitempty"`
	Token    string `json:"token"`
}

// VerifySessionRequest specifies the client telemetry and tokens for physical verification.
type VerifySessionRequest struct {
	QRPayload     string              `json:"qr_payload"`
	ClientBinding ClientBinding       `json:"client_binding"`
	Telemetry     Telemetry           `json:"telemetry"`
	Attestation   *Attestation        `json:"attestation,omitempty"`
	VisualProof   *VisualProofPayload `json:"visual_proof,omitempty"`
}

// VisualProofPayload represents client photo telemetry for forensic binding.
type VisualProofPayload struct {
	ImageHashSHA256 string  `json:"image_hash_sha256"`
	StorageKey      string  `json:"storage_key"`
	CapturedAt      string  `json:"captured_at"`
	LivenessScore   float64 `json:"liveness_score,omitempty"`
}

// VerifyIntentRequest payload to acquire presigned visual proof upload URL.
type VerifyIntentRequest struct {
	VenueID     string `json:"venue_id"`
	ClientToken string `json:"client_token"`
	ContentType string `json:"content_type,omitempty"`
	SessionID   string `json:"session_id,omitempty"`
}

// VerifyIntentResponse provides presigned upload coordinates.
type VerifyIntentResponse struct {
	SessionID  string `json:"session_id,omitempty"`
	UploadURL  string `json:"upload_url"`
	StorageKey string `json:"storage_key"`
	ExpiresIn  int    `json:"expires_in_seconds"`
	Provider   string `json:"provider,omitempty"`
}

// VerificationStatus represents the cryptographic evaluation result from setsig-backend.
type VerificationStatus struct {
	GeofenceStatus       string  `json:"geofence_status"`
	DistanceMeters       float64 `json:"distance_meters"`
	ReplayAttackRisk     string  `json:"replay_attack_risk"`
	MockLocationDetected bool    `json:"mock_location_detected"`
	HardwareAttestation  string  `json:"hardware_attestation"`
	VisualProofVerified  bool    `json:"visual_proof_verified"`
}

// ProofData contains non-repudiable signature and trusted server timestamp.
type ProofData struct {
	Signature    string `json:"signature"`
	NTPTimestamp string `json:"ntp_timestamp"`
}

// VisualProofSummary encapsulates forensic visual verification results.
type VisualProofSummary struct {
	Status            string    `json:"status"`
	URL               string    `json:"url,omitempty"`
	ImageHashSHA256   string    `json:"image_hash_sha256,omitempty"`
	StorageKey        string    `json:"storage_key,omitempty"`
	LivenessScore     float64   `json:"liveness_score"`
	VisualTamperScore float64   `json:"visual_tamper_score"`
	Verified          bool      `json:"verified,omitempty"`
	CapturedAt        time.Time `json:"captured_at"`
	AnalysisNotes     []string  `json:"analysis_notes,omitempty"`
}

// VerifySessionResponse represents the outcome of physical presence validation.
type VerifySessionResponse struct {
	SessionID      string              `json:"session_id"`
	TenantID       string              `json:"tenant_id,omitempty"`
	VenueID        string              `json:"venue_id,omitempty"`
	Status         string              `json:"status"` // verified, rejected
	VerifiedAt     time.Time           `json:"verified_at,omitempty"`
	DistanceMeters float64             `json:"distance_meters,omitempty"`
	RiskScore      float64             `json:"risk_score,omitempty"`
	Verification   *VerificationStatus `json:"verification,omitempty"`
	Proof          *ProofData          `json:"proof,omitempty"`
	VisualProof    *VisualProofSummary `json:"visual_proof,omitempty"`
	ClaimTokens    []string            `json:"claim_tokens,omitempty"`
}

// Venue represents a physical perimeter enrolled in setsig.
type Venue struct {
	ID                string                 `json:"id"`
	TenantID          string                 `json:"tenant_id"`
	ReferenceID       string                 `json:"reference_id,omitempty"`
	Name              string                 `json:"name"`
	CountryCode       string                 `json:"country_code,omitempty"`
	Latitude          float64                `json:"latitude"`
	Longitude         float64                `json:"longitude"`
	RadiusMeters      float64                `json:"radius_meters"`
	HardwareProfile   string                 `json:"hardware_profile,omitempty"`
	HardwareConfig    map[string]interface{} `json:"hardware_config,omitempty"`
	StrictAttestation bool                   `json:"strict_attestation"`
	StrictVisualProof bool                   `json:"strict_visual_proof"`
	VisualProofPrompt string                 `json:"visual_proof_prompt,omitempty"`
	DynamicSeedSecret string                 `json:"dynamic_seed_secret,omitempty"`
	Status            string                 `json:"status"`
	CreatedAt         time.Time              `json:"created_at"`
	UpdatedAt         time.Time              `json:"updated_at"`
}

// CreateVenueRequest holds parameters to enroll a new venue.
type CreateVenueRequest struct {
	Name              string                 `json:"name"`
	ReferenceID       string                 `json:"reference_id,omitempty"`
	CountryCode       string                 `json:"country_code,omitempty"`
	Latitude          float64                `json:"latitude"`
	Longitude         float64                `json:"longitude"`
	RadiusMeters      float64                `json:"radius_meters"`
	HardwareProfile   string                 `json:"hardware_profile,omitempty"`
	HardwareConfig    map[string]interface{} `json:"hardware_config,omitempty"`
	StrictAttestation bool                   `json:"strict_attestation"`
	StrictVisualProof bool                   `json:"strict_visual_proof"`
	VisualProofPrompt string                 `json:"visual_proof_prompt,omitempty"`
}

// UpdateVenueRequest allows partial updates to an existing venue.
type UpdateVenueRequest struct {
	Name              *string                 `json:"name,omitempty"`
	ReferenceID       *string                 `json:"reference_id,omitempty"`
	CountryCode       *string                 `json:"country_code,omitempty"`
	RadiusMeters      *float64                `json:"radius_meters,omitempty"`
	HardwareProfile   *string                 `json:"hardware_profile,omitempty"`
	HardwareConfig    *map[string]interface{} `json:"hardware_config,omitempty"`
	StrictAttestation *bool                   `json:"strict_attestation,omitempty"`
	StrictVisualProof *bool                   `json:"strict_visual_proof,omitempty"`
	VisualProofPrompt *string                 `json:"visual_proof_prompt,omitempty"`
}

// RotateSecretResponse delivers the new secret seed preview after secret rotation.
type RotateSecretResponse struct {
	Status            string `json:"status"`
	NewSecretPreview  string `json:"new_secret_preview"`
	OldKeyInvalidated bool   `json:"old_key_invalidated"`
	RotatedAt         string `json:"rotated_at"`
}

// TerminalSessionRequest implements v0.55 Section 5.3 Gatekeeper Terminal authentication.
type TerminalSessionRequest struct {
	TerminalKey string `json:"terminal_key"`
	VenueID     string `json:"venue_id"`
}

// TerminalSessionResponse returned upon successful kiosk/turnstile terminal login.
type TerminalSessionResponse struct {
	Status               string `json:"status"`
	TerminalSessionToken string `json:"terminal_session_token"`
	VenueName            string `json:"venue_name"`
	TOTPIntervalSeconds  int    `json:"totp_interval_seconds"`
	Scope                string `json:"scope"`
}

// ListVenuesOptions provides pagination for listing venues.
type ListVenuesOptions struct {
	Limit  int `json:"limit,omitempty"`
	Offset int `json:"offset,omitempty"`
}

// ListVenuesResponse represents the paginated list of venues.
type ListVenuesResponse struct {
	Venues []Venue `json:"venues"`
	Total  int     `json:"total"`
}

// BillingBalance provides current credits and tier info.
type BillingBalance struct {
	BalanceCredits int64  `json:"balance_credits"`
	Currency       string `json:"currency"`
	Tier           string `json:"tier"`
	AutoTopup      bool   `json:"auto_topup"`
}

// EstimateCostRequest computes dynamic credit consumption.
type EstimateCostRequest struct {
	CountryCode       string `json:"country_code"`
	StrictAttestation bool   `json:"strict_attestation"`
	StrictVisualProof bool   `json:"strict_visual_proof"`
	Quantity          int    `json:"quantity"`
}

// EstimateCostResponse provides tiered calculation results.
type EstimateCostResponse struct {
	UnitCostCredits  int64   `json:"unit_cost_credits"`
	TotalCostCredits int64   `json:"total_cost_credits"`
	GeoMultiplier    float64 `json:"geo_multiplier"`
	Currency         string  `json:"currency"`
}

// WebhookEvent represents an incoming webhook payload delivered by setsig infrastructure.
type WebhookEvent struct {
	ID        string          `json:"id"`
	Event     string          `json:"event"`
	Timestamp int64           `json:"timestamp"`
	Data      json.RawMessage `json:"data"`
}

// APIResponseEnvelope is standard JSON wrapper returned by the backend.
type APIResponseEnvelope[T any] struct {
	Data    T      `json:"data"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
	Code    string `json:"code,omitempty"`
}
