package usage

// PresetProfiles provides predefined usage profiles for common scenarios.
// These profiles provide reasonable defaults for low, medium, and high usage patterns.
var PresetProfiles = map[string]*Profile{
	"low":    LowProfile(),
	"medium": MediumProfile(),
	"high":   HighProfile(),
}

// LowProfile returns a usage profile with minimal usage assumptions.
// Suitable for development/test environments with low data transfer and few requests.
func LowProfile() *Profile {
	return &Profile{
		ResourceTypes: map[string]map[string]float64{
			// S3 usage (per bucket)
			"aws_s3_bucket": {
				"storage_gb":       10,   // 10 GB storage
				"put_requests":     1000, // 1K PUT requests
				"get_requests":     10000, // 10K GET requests
				"data_transfer_gb": 1,    // 1 GB data transfer out
			},
			// Lambda usage (per function)
			"aws_lambda_function": {
				"invocations":        100000,      // 100K invocations
				"duration_gb_seconds": 10,          // 10 GB-seconds
			},
			// DynamoDB usage (per table)
			"aws_dynamodb_table": {
				"read_requests":  100000, // 100K read request units
				"write_requests": 10000,  // 10K write request units
				"storage_gb":     1,      // 1 GB storage
			},
			// RDS usage (per instance)
			"aws_db_instance": {
				"io_requests":         1000000, // 1M I/O requests
				"backup_storage_gb":   10,      // 10 GB backup storage
			},
			// Data transfer (global)
			"data_transfer": {
				"outbound_gb":     5,  // 5 GB outbound
				"cross_region_gb": 1,  // 1 GB cross-region
				"internet_gb":     2,  // 2 GB internet egress
			},
		},
	}
}

// MediumProfile returns a usage profile with moderate usage assumptions.
// Suitable for staging environments with average data transfer and moderate requests.
func MediumProfile() *Profile {
	return &Profile{
		ResourceTypes: map[string]map[string]float64{
			// S3 usage (per bucket)
			"aws_s3_bucket": {
				"storage_gb":       100,   // 100 GB storage
				"put_requests":     10000, // 10K PUT requests
				"get_requests":     100000, // 100K GET requests
				"data_transfer_gb": 10,    // 10 GB data transfer out
			},
			// Lambda usage (per function)
			"aws_lambda_function": {
				"invocations":        1000000,   // 1M invocations
				"duration_gb_seconds": 100,     // 100 GB-seconds
			},
			// DynamoDB usage (per table)
			"aws_dynamodb_table": {
				"read_requests":  1000000, // 1M read request units
				"write_requests": 100000,  // 100K write request units
				"storage_gb":     10,      // 10 GB storage
			},
			// RDS usage (per instance)
			"aws_db_instance": {
				"io_requests":         10000000, // 10M I/O requests
				"backup_storage_gb":   50,       // 50 GB backup storage
			},
			// Data transfer (global)
			"data_transfer": {
				"outbound_gb":     50,  // 50 GB outbound
				"cross_region_gb": 10,  // 10 GB cross-region
				"internet_gb":     20,  // 20 GB internet egress
			},
		},
	}
}

// HighProfile returns a usage profile with high usage assumptions.
// Suitable for production peak loads with high data transfer and many requests.
func HighProfile() *Profile {
	return &Profile{
		ResourceTypes: map[string]map[string]float64{
			// S3 usage (per bucket)
			"aws_s3_bucket": {
				"storage_gb":       1000,   // 1 TB storage
				"put_requests":     100000,  // 100K PUT requests
				"get_requests":     1000000, // 1M GET requests
				"data_transfer_gb": 100,     // 100 GB data transfer out
			},
			// Lambda usage (per function)
			"aws_lambda_function": {
				"invocations":        10000000,  // 10M invocations
				"duration_gb_seconds": 1000,     // 1K GB-seconds
			},
			// DynamoDB usage (per table)
			"aws_dynamodb_table": {
				"read_requests":  10000000, // 10M read request units
				"write_requests": 1000000,  // 1M write request units
				"storage_gb":     100,      // 100 GB storage
			},
			// RDS usage (per instance)
			"aws_db_instance": {
				"io_requests":         100000000, // 100M I/O requests
				"backup_storage_gb":   500,        // 500 GB backup storage
			},
			// Data transfer (global)
			"data_transfer": {
				"outbound_gb":     500,  // 500 GB outbound
				"cross_region_gb": 100,  // 100 GB cross-region
				"internet_gb":     200,  // 200 GB internet egress
			},
		},
	}
}

// GetPresetProfile returns a preset profile by name, or nil if not found.
func GetPresetProfile(name string) *Profile {
	return PresetProfiles[name]
}

// HasPresetProfile returns true if a preset profile with the given name exists.
func HasPresetProfile(name string) bool {
	_, ok := PresetProfiles[name]
	return ok
}

// ListPresetProfiles returns a list of all available preset profile names.
func ListPresetProfiles() []string {
	names := make([]string, 0, len(PresetProfiles))
	for name := range PresetProfiles {
		names = append(names, name)
	}
	return names
}
