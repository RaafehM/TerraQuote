# Feature Roadmap

**Last Updated:** 2025-01-11

Planned features and timeline for terraquote.

## Current Phase: Core Implementation

### Phase 1: Foundation ✅ Complete

- [x] Terraform plan JSON parser
- [x] Pricing cache (SQLite)
- [x] Basic cost estimation engine
- [x] CLI framework and commands
- [x] Core AWS resource handlers (EC2, S3, RDS)

### Phase 2: Multi-Cloud Support ✅ Complete

- [x] Azure resource handlers
- [x] GCP resource handlers
- [x] Multi-cloud plan support
- [x] Provider-specific pricing APIs

### Phase 3: Resource Coverage ✅ Complete

- [x] Comprehensive AWS handlers (EBS, Lambda, DynamoDB, ELB, CloudFront, EKS)
- [x] Comprehensive Azure handlers (AKS, App Service, SQL Database, Cosmos DB)
- [x] Comprehensive GCP handlers (GKE, Cloud Run, Cloud SQL, BigQuery)
- [x] Coverage reporting and tracking
- [x] Handler development guide

### Phase 4: Usage-Based Cost Modeling ✅ Complete

- [x] Usage profile parser (YAML/JSON)
- [x] Preset usage profiles (low, medium, high)
- [x] Usage cost calculation engine
- [x] Handler integration for usage keys
- [x] Fixed vs usage cost breakdown in output
- [x] CLI flags for usage modeling
- [x] Scenario comparison

### Phase 5: CI/CD Integration (Next)

- [ ] GitHub Actions integration
- [ ] GitLab CI integration
- [ ] Cost threshold enforcement
- [ ] Output format options (JSON, GitHub comments, etc.)

## Future Phases

### Phase 6: Advanced Features

- [ ] Cost optimization suggestions
- [ ] Historical cost tracking
- [ ] Custom pricing profiles
- [ ] Usage pattern analysis

### Phase 5: Enterprise Features

- [ ] Multi-account support
- [ ] Cost allocation tags
- [ ] Reporting and dashboards
- [ ] API server mode

## Timeline

Timeline will be updated as implementation progresses. See [Implementation Plans](context/README.md) for detailed task tracking.

---

**Related Documentation:**
- [Implementation Plans](context/README.md) - Detailed task tracking
- [Product Specification](architecture/product-specification.md) - Complete feature list
