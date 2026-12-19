data "rixl_memberships" "active" {
  state = "MEMBERSHIP_STATE_ACTIVE"
  limit = 25
}
