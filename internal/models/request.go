package models

// BatchBalanceRequest represents a batch balance lookup request
type BatchBalanceRequest struct {
	Addresses []string        `json:"addresses" binding:"required,min=1"`
	Options   *RequestOptions `json:"options,omitempty"`
}

// RequestOptions allows filtering chains and tokens
type RequestOptions struct {
	Chains []string `json:"chains,omitempty"` // Filter specific chains
	Tokens []string `json:"tokens,omitempty"` // Filter specific tokens
}

// Validate validates the batch request
func (r *BatchBalanceRequest) Validate(maxAddresses int) error {
	if len(r.Addresses) == 0 {
		return ErrNoAddresses
	}

	if len(r.Addresses) > maxAddresses {
		return ErrTooManyAddresses
	}

	// Validate each address is not empty
	for _, addr := range r.Addresses {
		if addr == "" {
			return ErrInvalidAddress
		}
	}

	return nil
}

// ShouldIncludeChain checks if a chain should be included based on options
func (r *BatchBalanceRequest) ShouldIncludeChain(chain string) bool {
	if r.Options == nil || len(r.Options.Chains) == 0 {
		return true
	}

	for _, c := range r.Options.Chains {
		if c == chain {
			return true
		}
	}

	return false
}

// ShouldIncludeToken checks if a token should be included based on options
func (r *BatchBalanceRequest) ShouldIncludeToken(token string) bool {
	if r.Options == nil || len(r.Options.Tokens) == 0 {
		return true
	}

	for _, t := range r.Options.Tokens {
		if t == token {
			return true
		}
	}

	return false
}
