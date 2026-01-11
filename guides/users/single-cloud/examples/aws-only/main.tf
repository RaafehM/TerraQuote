provider "aws" {
  region = "us-east-1"
}

resource "aws_instance" "app" {
  ami           = "ami-1234567890abcdef0"
  instance_type = "t3.small"
}

resource "aws_s3_bucket" "logs" {
  bucket = "terraquote-aws-only-logs"
}
