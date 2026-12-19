data "rixl_organization_activity" "recent" {
  org_id    = var.rixl_org_id
  page_size = 25
}
