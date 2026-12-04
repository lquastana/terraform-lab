resource "random_pet" "instance" {
  prefix    = "${var.app}-${var.env}"
  length    = 2
  separator = "-"
}


# main.tf (lines 8-12)
resource "terraform_data" "deploy" {
  input = {
    app      = var.app
    env      = var.env
    instance = random_pet.instance.id
  }
}