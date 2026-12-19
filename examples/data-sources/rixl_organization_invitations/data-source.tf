data "rixl_organization_invitations" "pending" {
  org_id = var.rixl_org_id
  state  = "INVITATION_STATE_PENDING"
}
