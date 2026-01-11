variable "tags" {
  type    = map(string)
  default = {
    environment = "dev"
    owner       = "terraquote"
  }
}

output "tags_example" {
  value = var.tags
}
