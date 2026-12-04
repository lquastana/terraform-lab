variable "app" {
  type        = string
  description = "The name of the application."
  default     = "relay"
}

variable "env" {
  type        = string
  description = "The environment in which the application is deployed."
  validation {
    condition     = contains(["dev", "staging", "prod"], var.env)
    error_message = "The environment must be one of: dev, staging, prod."
  }
}

