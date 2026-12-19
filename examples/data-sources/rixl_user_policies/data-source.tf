data "rixl_user_policies" "member" {
  org_id    = var.rixl_org_id
  member_id = var.rixl_member_id
}
