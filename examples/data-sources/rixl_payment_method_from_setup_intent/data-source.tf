data "rixl_payment_method_from_setup_intent" "current" {
  setup_intent_id = var.rixl_setup_intent_id
}
