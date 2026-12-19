package provider

import (
	"context"
	"strings"

	"github.com/rixlhq/rixl-go/sdk/memberships"
	"github.com/rixlhq/rixl-go/sdk/models"
)

func (r *organizationMemberResource) findMember(ctx context.Context, orgID, userID string) (any, error) {
	params := &memberships.ListOrganizationMembersParams{
		Limit: new(int32(100)),
	}

	listResp, err := r.client.Memberships.ListOrganizationMembers(ctx, orgID, params)
	if err != nil {
		return nil, err
	}

	for i := range listResp.Members {
		member := listResp.Members[i]
		if member.UserID != nil && *member.UserID == userID {
			return member, nil
		}
	}
	return nil, nil
}

func (r *organizationMemberResource) updateMember(ctx context.Context, orgID, userID, role, state string) error {
	body := map[string]any{}
	var mask []string
	if role != "" {
		body["role"] = models.AuthV1MembershipRole(role)
		mask = append(mask, "role")
	}
	if state != "" {
		body["state"] = models.AuthV1MembershipState(state)
		mask = append(mask, "state")
	}
	if len(mask) == 0 {
		return nil
	}
	body["update_mask"] = strings.Join(mask, ",")
	_, err := r.client.Memberships.UpdateMember(ctx, orgID, userID, body)
	return err
}
