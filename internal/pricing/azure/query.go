// Package azure provides Azure Retail Prices API integration for terraquote.
package azure

import (
	"fmt"
	"net/url"
	"strings"
)

// QueryBuilder builds OData queries for the Azure Retail Prices API.
type QueryBuilder struct {
	filters    []string
	skip       int
	top        int
	orderBy    string
	selectFields []string
}

// NewQueryBuilder creates a new OData query builder.
func NewQueryBuilder() *QueryBuilder {
	return &QueryBuilder{
		filters:    []string{},
		skip:       0,
		top:        0,
		orderBy:    "",
		selectFields: []string{},
	}
}

// WithService adds a service name filter.
// Example: WithService("Virtual Machines")
func (qb *QueryBuilder) WithService(serviceName string) *QueryBuilder {
	if serviceName != "" {
		qb.filters = append(qb.filters, fmt.Sprintf("serviceName eq '%s'", escapeODataString(serviceName)))
	}
	return qb
}

// WithRegion adds a region filter.
// Example: WithRegion("eastus")
func (qb *QueryBuilder) WithRegion(region string) *QueryBuilder {
	if region != "" {
		qb.filters = append(qb.filters, fmt.Sprintf("armRegionName eq '%s'", escapeODataString(region)))
	}
	return qb
}

// WithSKU adds a SKU name filter.
// Example: WithSKU("Standard_D2s_v3")
func (qb *QueryBuilder) WithSKU(skuName string) *QueryBuilder {
	if skuName != "" {
		qb.filters = append(qb.filters, fmt.Sprintf("skuName eq '%s'", escapeODataString(skuName)))
	}
	return qb
}

// WithArmSKU adds an ARM SKU name filter.
// Example: WithArmSKU("Standard_D2s_v3")
func (qb *QueryBuilder) WithArmSKU(armSkuName string) *QueryBuilder {
	if armSkuName != "" {
		qb.filters = append(qb.filters, fmt.Sprintf("armSkuName eq '%s'", escapeODataString(armSkuName)))
	}
	return qb
}

// WithServiceFamily adds a service family filter.
// Example: WithServiceFamily("Compute")
func (qb *QueryBuilder) WithServiceFamily(serviceFamily string) *QueryBuilder {
	if serviceFamily != "" {
		qb.filters = append(qb.filters, fmt.Sprintf("serviceFamily eq '%s'", escapeODataString(serviceFamily)))
	}
	return qb
}

// WithType adds a type filter (e.g., "Consumption", "Reservation").
func (qb *QueryBuilder) WithType(priceType string) *QueryBuilder {
	if priceType != "" {
		qb.filters = append(qb.filters, fmt.Sprintf("type eq '%s'", escapeODataString(priceType)))
	}
	return qb
}

// WithPagination adds pagination parameters.
// skip is the number of records to skip, top is the maximum number of records to return.
func (qb *QueryBuilder) WithPagination(skip, top int) *QueryBuilder {
	if skip > 0 {
		qb.skip = skip
	}
	if top > 0 {
		qb.top = top
	}
	return qb
}

// WithOrderBy adds an order by clause.
// Example: WithOrderBy("retailPrice asc")
func (qb *QueryBuilder) WithOrderBy(orderBy string) *QueryBuilder {
	if orderBy != "" {
		qb.orderBy = orderBy
	}
	return qb
}

// WithSelect adds field selection.
// Example: WithSelect("serviceName", "skuName", "retailPrice")
func (qb *QueryBuilder) WithSelect(fields ...string) *QueryBuilder {
	if len(fields) > 0 {
		qb.selectFields = append(qb.selectFields, fields...)
	}
	return qb
}

// BuildQuery constructs the full OData query URL.
// baseURL should be the base URL for the Azure Retail Prices API.
func (qb *QueryBuilder) BuildQuery(baseURL string) (string, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("invalid base URL: %w", err)
	}

	query := u.Query()

	// Build filter expression
	if len(qb.filters) > 0 {
		filterExpr := strings.Join(qb.filters, " and ")
		query.Set("$filter", filterExpr)
	}

	// Add pagination
	if qb.skip > 0 {
		query.Set("$skip", fmt.Sprintf("%d", qb.skip))
	}
	if qb.top > 0 {
		query.Set("$top", fmt.Sprintf("%d", qb.top))
	}

	// Add order by
	if qb.orderBy != "" {
		query.Set("$orderby", qb.orderBy)
	}

	// Add select
	if len(qb.selectFields) > 0 {
		query.Set("$select", strings.Join(qb.selectFields, ","))
	}

	u.RawQuery = query.Encode()
	return u.String(), nil
}

// BuildFilterExpression returns just the filter expression string.
func (qb *QueryBuilder) BuildFilterExpression() string {
	if len(qb.filters) == 0 {
		return ""
	}
	return strings.Join(qb.filters, " and ")
}

// escapeODataString escapes a string for use in OData filter expressions.
// OData strings need single quotes escaped by doubling them.
func escapeODataString(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

// BuildServiceQuery is a convenience method to build a query for a specific service.
func BuildServiceQuery(baseURL, serviceName string) (string, error) {
	return NewQueryBuilder().WithService(serviceName).BuildQuery(baseURL)
}

// BuildServiceAndRegionQuery is a convenience method to build a query for a service and region.
func BuildServiceAndRegionQuery(baseURL, serviceName, region string) (string, error) {
	return NewQueryBuilder().WithService(serviceName).WithRegion(region).BuildQuery(baseURL)
}
