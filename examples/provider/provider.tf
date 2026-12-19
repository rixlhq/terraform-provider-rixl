terraform {
  required_providers {
    rixl = {
      source  = "rixlhq/rixl"
      version = "~> 1.8"
    }
  }
}

provider "rixl" {
  # Credentials and endpoint can also be supplied via RIXL_API_KEY,
  # RIXL_BEARER_TOKEN, and RIXL_BASE_URL (defaults to https://api.rixl.com).
  api_key = var.rixl_api_key
}
