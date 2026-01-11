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

resource "google_compute_instance" "vm" {
  name         = "terraquote-vm"
  machine_type = "e2-medium"
  zone         = "us-central1-a"

  boot_disk {
    initialize_params {
      image = "debian-cloud/debian-11"
      size  = 20
    }
  }

  network_interface {
    network = "default"
  }
}

resource "google_storage_bucket" "logs" {
  name     = "terraquote-gcp-only-logs"
  location = "US"
}
