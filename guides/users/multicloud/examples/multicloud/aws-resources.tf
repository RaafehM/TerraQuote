provider "aws" {
  region = "us-east-1"
}

resource "aws_instance" "aws_app" {
  ami           = "ami-1234567890abcdef0"
  instance_type = "t3.micro"
}
