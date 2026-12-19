---
page_title: "Importing Existing Resources & State Management - Terraform Provider for Rixl"
subcategory: "Guides"
description: |-
  Complete reference for importing existing Rixl resources into Terraform or OpenTofu state, exact import ID formats, declarative import and removed blocks, and non-importable resources.
---

# Importing Existing Resources & State Management

You can adopt existing Rixl infrastructure into **Terraform** or **OpenTofu** state without recreating it. This guide documents the exact import ID format for all **20 importable resources**, lists the **6 resources that do not support import**, and shows how to manage state safely using CLI commands and declarative lifecycle blocks.

---

## 1. CLI Import (`terraform import` / `tofu import`)

Pass the resource address and its verified import ID format:

```bash
# Terraform
terraform import rixl_project.vod_prod "org_01hxxxxxxxxx/proj_01hxxxxxxxxx"
terraform import rixl_dashboard.platform_health "dash_01hxxxxxxxxx"
terraform import rixl_webhook_endpoint.events "proj_01hxxxxxxxxx/wh_01hxxxxxxxxx"
terraform import rixl_policy_attachment.uploader_binding "org_01hxxxxxxxxx/pol_01hxxxxxxxxx/att_01hxxxxxxxxx"

# OpenTofu
tofu import rixl_project.vod_prod "org_01hxxxxxxxxx/proj_01hxxxxxxxxx"
tofu import rixl_dashboard.platform_health "dash_01hxxxxxxxxx"
```

After importing, run `terraform plan` (or `tofu plan`) to confirm your HCL configuration matches remote state with no unintended diffs.

---

## 2. Declarative `import` Blocks (Terraform >= 1.5 / OpenTofu >= 1.6)

Declarative `import` blocks make resource adoption reviewable in pull requests and repeatable across environments:

```terraform
import {
  to = rixl_project.vod_prod
  id = "org_01hxxxxxxxxx/proj_01hxxxxxxxxx"
}

import {
  to = rixl_feed.tech_talks
  id = "proj_01hxxxxxxxxx/feed_01hxxxxxxxxx"
}

import {
  to = rixl_project_custom_domain.domain_mapping
  id = "org_01hxxxxxxxxx/proj_01hxxxxxxxxx"
}

import {
  to = rixl_webhook_endpoint.events
  id = "proj_01hxxxxxxxxx/wh_01hxxxxxxxxx"
}
```

Run `terraform plan -generate-config-out=generated.tf` (or `tofu plan -generate-config-out=generated.tf`) to scaffold matching resource blocks automatically, then review and refine the generated HCL before applying.

> **Note:** Once an import has been applied and recorded in state, you can safely remove the `import` block from your configuration.

---

## 3. Complete Import ID Format Reference (20 Importable Resources)

Every import ID format below matches the provider's `ImportState` and `Read` implementations:

| Resource | Import ID Format | Example | Notes |
| :--- | :--- | :--- | :--- |
| [`rixl_access_policy`](../resources/access_policy) | `org_id/id` | `org_01h.../pol_01h...` | Composite ID required |
| [`rixl_api_key`](../resources/api_key) | `org_id/id` | `org_01h.../key_01h...` | Use `org_id/id` so `Read` can list keys in the organization |
| [`rixl_auth_provider_connection`](../resources/auth_provider_connection) | `id` | `prov_01h...` | Single provider connection ID |
| [`rixl_billing_address`](../resources/billing_address) | `org_id` | `org_01h...` | Use `"default"` for the personal/default billing address |
| [`rixl_client_credential`](../resources/client_credential) | `id` | `cred_01h...` | Single client credential ID |
| [`rixl_custom_domain`](../resources/custom_domain) | `org_id/domain` | `org_01h.../media.example.com` | Also accepts `org_id` alone |
| [`rixl_dashboard`](../resources/dashboard) | `id` | `dash_01h...` | Single dashboard ID |
| [`rixl_dashboard_widget`](../resources/dashboard_widget) | `dashboard_id/widget_id` | `dash_01h.../wdg_01h...` | Composite ID required |
| [`rixl_domain_auto_join`](../resources/domain_auto_join) | `org_id` | `org_01h...` | Organization ID |
| [`rixl_feed`](../resources/feed) | `project_id/id` | `proj_01h.../feed_01h...` | Composite ID required |
| [`rixl_organization`](../resources/organization) | `org_id` | `org_01h...` | Organization ID (if `a/b` is passed, uses `a`) |
| [`rixl_organization_invitation`](../resources/organization_invitation) | `org_id/invitation_id` | `org_01h.../inv_01h...` | Composite ID required |
| [`rixl_organization_member`](../resources/organization_member) | `org_id/user_id` | `org_01h.../usr_01h...` | Composite ID required |
| [`rixl_payment_method`](../resources/payment_method) | `payment_method_id` | `pm_01h...` | Single payment method ID (personal/default scope on import) |
| [`rixl_policy_attachment`](../resources/policy_attachment) | `org_id/policy_id/attachment_id` | `org_01h.../pol_01h.../att_01h...` | Three-part ID required for `Read` to locate the attachment |
| [`rixl_post`](../resources/post) | `project_id/id` | `proj_01h.../post_01h...` | Use `project_id/id` so `Read` can fetch the post |
| [`rixl_project`](../resources/project) | `org_id/id` | `org_01h.../proj_01h...` | Composite ID required |
| [`rixl_project_custom_domain`](../resources/project_custom_domain) | `org_id/project_id` | `org_01h.../proj_01h...` | Use `org_id/project_id` so `Read` can fetch the project |
| [`rixl_subscription`](../resources/subscription) | `org_id/id` | `org_01h.../sub_01h...` | Or bare `id` for a personal/default subscription |
| [`rixl_webhook_endpoint`](../resources/webhook_endpoint) | `project_id/endpoint_id` | `proj_01h.../wh_01h...` | Composite ID required |

---

## 4. Resources That Do Not Support Import (6 Resources)

The following **6 resources** do not implement `ImportState` and cannot be imported with `terraform import`, `tofu import`, or `import {}` blocks:

- [`rixl_audio_track`](../resources/audio_track)
- [`rixl_blog_subscription`](../resources/blog_subscription)
- [`rixl_image`](../resources/image)
- [`rixl_subtitle`](../resources/subtitle)
- [`rixl_video`](../resources/video)
- [`rixl_video_chapters`](../resources/video_chapters)

If these assets already exist in Rixl and you want to reference them in configuration, use their corresponding read-only data sources instead (for example, [`data.rixl_video`](../data-sources/video), [`data.rixl_image`](../data-sources/image), [`data.rixl_audio_tracks`](../data-sources/audio_tracks), [`data.rixl_subtitles`](../data-sources/subtitles), [`data.rixl_chapters`](../data-sources/chapters), and [`data.rixl_blog_subscription`](../data-sources/blog_subscription)).

---

## 5. Removing Resources from State Without Destroying

To stop managing a resource in Terraform or OpenTofu while leaving it intact in Rixl:

### Declarative `removed` Block (Terraform >= 1.7 / OpenTofu >= 1.7)

Remove the `resource` block from your configuration and replace it with a `removed` block setting `destroy = false`:

```terraform
removed {
  from = rixl_dashboard.platform_health

  lifecycle {
    destroy = false
  }
}
```

Apply the plan to drop the resource from state without calling the delete API.

### CLI Removal (`terraform state rm` / `tofu state rm`)

On any supported version of Terraform or OpenTofu:

```bash
# Terraform
terraform state rm rixl_dashboard.platform_health

# OpenTofu
tofu state rm rixl_dashboard.platform_health
```

After removing the resource from state, remove its corresponding `resource` block from your HCL files so the next plan does not propose recreating it.

---

## Related Guides

- [Getting Started with Rixl](getting-started) &mdash; Provider installation, authentication, and `RIXL_BASE_URL` configuration.
- [API Coverage Matrix](api-coverage) &mdash; Complete category-by-category index of all 26 resources and 64 data sources.
- [IAM, RBAC, and Security Automation](iam-and-security) &mdash; Managing policies, policy attachments, API keys, and OAuth2 credentials.
