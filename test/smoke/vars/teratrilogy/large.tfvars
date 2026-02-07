# Teratrilogy – large tier
gcp_instance_type = "e2-standard-4"
instance_type      = "t3.medium"
aws_region         = "us-east-2"
azure_region       = "eastus"
gcp_region         = "us-east1"
aws_az             = "us-east-2a"
azure_az           = "eastus-1"
gcp_az             = "us-east1-c"
global_tags = {
  "Author"      = "terraquote-smoke"
  "Environment" = "development"
  "Project"     = "teratrilogy"
  "ProjectId"   = "terraquote-smoke"
  "Provisioner" = "terraform"
}
