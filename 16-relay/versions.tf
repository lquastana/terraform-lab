terraform {
  required_version = ">= 1.12"

  cloud {
    organization = "lquastana-lab"
    workspaces {
      project = "relay"
      tags    = ["relay"] # Q10: name OR tags, never path/prefix
    }
  }

  required_providers {
    random = {
      source  = "hashicorp/random"
      version = "~> 3.6"
    }
  }
}