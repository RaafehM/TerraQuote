terraform {
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 5.0"
    }
  }
}

provider "google" {
  project = "example-project"
  region  = "us-central1"
}

resource "google_storage_bucket" "gcp_logs" {
  name     = "terraquote-multicloud-logs"
  location = "US"
}
