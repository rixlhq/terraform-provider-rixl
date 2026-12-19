data "rixl_invoices" "all" {
  org_id          = var.rixl_org_id
  paginationlimit = 25
}
