data "rixl_payment_method_from_payment_intent" "current" {
  payment_intent_id = var.rixl_payment_intent_id
}
