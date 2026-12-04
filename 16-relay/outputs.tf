output "instance_name" {
  value = random_pet.instance.id
}

output "deploy" {
  value = terraform_data.deploy.output
}