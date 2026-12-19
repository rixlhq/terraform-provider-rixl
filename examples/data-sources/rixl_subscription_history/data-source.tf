data "rixl_subscription_history" "history" {
  org_id          = var.rixl_org_id
  paginationlimit = 25
}
