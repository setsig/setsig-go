package setsig

import (
	"context"
	"fmt"
	"net/http"
)

// SessionsService coordinates physical presence verification and audit inspection.
type SessionsService struct {
	client *Client
}

// Verify verifies physical presence with telemetry, dynamic QR TOTP, and hardware attestation.
func (s *SessionsService) Verify(ctx context.Context, req VerifySessionRequest, reqOpts ...RequestOptions) (*VerifySessionResponse, error) {
	if req.Attestation != nil && req.Attestation.Platform == "" && req.Attestation.Provider != "" {
		req.Attestation.Platform = req.Attestation.Provider
	}
	if req.ClientBinding.UserIdentityHash == "" && req.ClientBinding.UserHash != "" {
		req.ClientBinding.UserIdentityHash = req.ClientBinding.UserHash
	}
	var resp VerifySessionResponse
	err := s.client.doRequest(ctx, http.MethodPost, "/v1/sessions/verify", req, &resp, reqOpts...)
	if err != nil {
		return nil, err
	}
	if resp.DistanceMeters == 0 && resp.Verification != nil {
		resp.DistanceMeters = resp.Verification.DistanceMeters
	}
	return &resp, nil
}

// VerifyIntent generates a presigned URL for direct cloud visual proof upload.
func (s *SessionsService) VerifyIntent(ctx context.Context, req VerifyIntentRequest) (*VerifyIntentResponse, error) {
	var resp VerifyIntentResponse
	err := s.client.doRequest(ctx, http.MethodPost, "/v1/sessions/verify-intent", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves details of an append-only verified session record.
func (s *SessionsService) Get(ctx context.Context, sessionID string) (*VerifySessionResponse, error) {
	path := fmt.Sprintf("/v1/sessions/%s", sessionID)
	var resp VerifySessionResponse
	err := s.client.doRequest(ctx, http.MethodGet, path, nil, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

