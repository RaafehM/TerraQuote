resource "aws_instance" "example" {
  instance_type = "t3.micro"
  ami           = "ami-12345678"
}
