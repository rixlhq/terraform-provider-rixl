resource "rixl_organization_invitation" "engineer" {
  org_id = var.rixl_org_id
  email  = "engineer@example.com"
  role   = "MEMBERSHIP_ROLE_MEMBER"
}
