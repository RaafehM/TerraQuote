// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// KeyVaultCertificateHandler handles cost estimation for Azure Key Vault Certificates.
// Certificates have no direct cost - costs come from the parent Key Vault (operations).
type KeyVaultCertificateHandler struct {
	*handlers.BaseHandler
}

// NewKeyVaultCertificateHandler creates a new Azure Key Vault Certificate handler.
func NewKeyVaultCertificateHandler() *KeyVaultCertificateHandler {
	return &KeyVaultCertificateHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_key_vault_certificate",
			[]string{},             // No usage keys - costs come from vault
			[]string{"operations"}, // Operations cost is usage-based
		),
	}
}

// EstimateCost returns $0 with ConfidenceExact for Key Vault Certificate.
// Certificates have no direct cost - costs come from the parent Key Vault.
// Operations on certificates are charged at the vault level and require usage profile.
func (h *KeyVaultCertificateHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "Key Vault Certificate has no direct cost. Operations are charged at the vault level. Provide usage profile with 'operations' key to estimate operation costs.",
	}, nil
}
