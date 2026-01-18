// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// KeyVaultSecretHandler handles cost estimation for Azure Key Vault Secrets.
// Secrets have no direct cost - costs come from the parent Key Vault (operations + storage).
type KeyVaultSecretHandler struct {
	*handlers.BaseHandler
}

// NewKeyVaultSecretHandler creates a new Azure Key Vault Secret handler.
func NewKeyVaultSecretHandler() *KeyVaultSecretHandler {
	return &KeyVaultSecretHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_key_vault_secret",
			[]string{},             // No usage keys - costs come from vault
			[]string{"operations"}, // Operations cost is usage-based
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Key Vault Secret.
// Secrets have no direct cost - costs come from the parent Key Vault.
// Operations on secrets are charged at the vault level and require usage profile.
func (h *KeyVaultSecretHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Key Vault Secret has no direct cost. Operations are charged at the vault level. Provide usage profile with 'operations' key to estimate operation costs.",
	}, nil
}
