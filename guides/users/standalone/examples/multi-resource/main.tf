provider "aws" {
  region = "us-west-2"
}

resource "aws_instance" "app" {
  ami           = "ami-1234567890abcdef0"
  instance_type = "t3.medium"
}

resource "aws_ebs_volume" "data" {
  availability_zone = "us-west-2a"
  size              = 100
  type              = "gp3"
}

resource "aws_db_instance" "db" {
  allocated_storage    = 20
  engine               = "postgres"
  engine_version       = "14.11"
  instance_class       = "db.t3.micro"
  username             = "appuser"
  password             = "P@ssword123!"
  skip_final_snapshot  = true
}

resource "aws_s3_bucket" "logs" {
  bucket = "terraquote-sample-logs"
}
