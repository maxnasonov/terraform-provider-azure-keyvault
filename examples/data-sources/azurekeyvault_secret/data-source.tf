# Copyright (c) HashiCorp, Inc.

data "azurekeyvault_secret" "this" {
  vault_name  = "keyvault_example"
  secret_name = "secret_name_example"
}

output "secret" {
  value = data.azurekeyvault_secret.this.value
}
