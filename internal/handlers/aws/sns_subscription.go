// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// SNSSubscriptionHandler handles cost estimation for AWS SNS subscriptions.
// SNS subscriptions themselves are free - costs come from the topic (messages).
type SNSSubscriptionHandler struct {
	*handlers.BaseHandler
}

// NewSNSSubscriptionHandler creates a new SNS Subscription handler.
func NewSNSSubscriptionHandler() *SNSSubscriptionHandler {
	return &SNSSubscriptionHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_sns_topic_subscription",
			[]string{},           // No usage keys needed - costs come from topic
			[]string{"messages"}, // Usage cost key for reference
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS SNS subscription.
// SNS subscriptions are free - costs are incurred by the topic when messages are published.
func (h *SNSSubscriptionHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	return &handlers.Estimate{
		Cost:       0,
		Confidence: handlers.ConfidenceExact,
		Source:     lookup.SourceBundled,
		Details:    "SNS subscription is free - costs come from the topic (messages)",
	}, nil
}
