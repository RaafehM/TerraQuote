variable "region" {
  type    = string
  default = "us-east-2"
}

variable "instance_type" {
  type    = string
  default = "t3.small"
}

variable "volume_size" {
  type    = number
  default = 50
}

provider "aws" {
  region = var.region
}

resource "aws_instance" "web" {
  ami           = "ami-1234567890abcdef0"
  instance_type = var.instance_type
}

resource "aws_ebs_volume" "data" {
  availability_zone = "${var.region}a"
  size              = var.volume_size
  type              = "gp3"
}
