package setsig

import (
	"context"
	"net/http"
)

// BillingService manages tenant credits and cost estimation.
type BillingService struct {
	client *Client
}

// GetBalance returns the current credit balance and account tier.
func (s *BillingService) GetBalance(ctx context.Context) (*BillingBalance, error) {
	var resp BillingBalance
	err := s.client.doRequest(ctx, http.MethodGet, "/v1/billing/balance", nil, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// EstimateCost calculates dynamic credit consumption taking geolocational multipliers and features into account.
func (s *BillingService) EstimateCost(ctx context.Context, req EstimateCostRequest) (*EstimateCostResponse, error) {
	var resp EstimateCostResponse
	err := s.client.doRequest(ctx, http.MethodPost, "/v1/billing/estimate", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

