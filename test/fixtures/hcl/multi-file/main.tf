resource "aws_instance" "web" {
  instance_type = "t3.small"
  ami           = "ami-12345678"
}
