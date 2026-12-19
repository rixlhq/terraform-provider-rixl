---
page_title: "API Coverage Matrix - Terraform Provider for Rixl"
subcategory: "Guides"
description: |-
  Complete category-by-category coverage matrix of all 26 managed resources and 64 data sources in the Rixl Terraform Provider, including import support status.
---

# API Coverage Matrix

The **Rixl Terraform Provider** currently exposes **26 managed resources** (20 importable, 6 non-importable) and **64 data sources** across 7 capability areas matching the Registry sidebar subcategories.

| Summary Metric | Count |
| :--- | :---: |
| **Total Managed Resources** | 26 |
| **Importable Resources** | 20 |
| **Non-Importable Resources** | 6 |
| **Total Data Sources** | 64 |
| **Categories** | 7 |

For exact import ID formats and declarative `import {}` / `removed {}` examples, see the [Importing Existing Resources & State Management](importing-and-state-management) guide.

---

## 1. Video & Media

| Type | Name | Capability Area | Import Support |
| :--- | :--- | :--- | :--- |
| Resource | [`rixl_video`](../resources/video) | Video upload and multi-bitrate HLS transcoding | No |
| Resource | [`rixl_video_chapters`](../resources/video_chapters) | Timecoded player navigation chapters | No |
| Resource | [`rixl_subtitle`](../resources/subtitle) | Multi-language WebVTT/SRT subtitles | No |
| Resource | [`rixl_audio_track`](../resources/audio_track) | Alternate audio dubs and commentary tracks | No |
| Resource | [`rixl_image`](../resources/image) | Optimized image asset upload and thumbhashes | No |
| Data Source | [`rixl_video`](../data-sources/video) | Read a single video asset | N/A |
| Data Source | [`rixl_videos`](../data-sources/videos) | List video assets in a project | N/A |
| Data Source | [`rixl_video_stats`](../data-sources/video_stats) | Read video playback statistics | N/A |
| Data Source | [`rixl_video_heatmap`](../data-sources/video_heatmap) | Read viewer retention heatmap data | N/A |
| Data Source | [`rixl_video_hot_segments`](../data-sources/video_hot_segments) | Read most-replayed video segments | N/A |
| Data Source | [`rixl_top_videos`](../data-sources/top_videos) | List top-performing videos | N/A |
| Data Source | [`rixl_image`](../data-sources/image) | Read a single image asset | N/A |
| Data Source | [`rixl_images`](../data-sources/images) | List image assets in a project | N/A |
| Data Source | [`rixl_image_stats`](../data-sources/image_stats) | Read image delivery statistics | N/A |
| Data Source | [`rixl_top_images`](../data-sources/top_images) | List top-performing images | N/A |
| Data Source | [`rixl_chapters`](../data-sources/chapters) | List chapters attached to a video | N/A |
| Data Source | [`rixl_subtitles`](../data-sources/subtitles) | List subtitles attached to a video | N/A |
| Data Source | [`rixl_audio_tracks`](../data-sources/audio_tracks) | List audio tracks attached to a video | N/A |
| Data Source | [`rixl_languages`](../data-sources/languages) | List supported subtitle and audio languages | N/A |

---

## 2. Projects & Content

| Type | Name | Capability Area | Import Support |
| :--- | :--- | :--- | :--- |
| Resource | [`rixl_project`](../resources/project) | Project workspace and environment isolation | Yes (`org_id/id`) |
| Resource | [`rixl_feed`](../resources/feed) | Content syndication feeds, channels, and playlists | Yes (`project_id/id`) |
| Resource | [`rixl_post`](../resources/post) | Rich media posts published to feeds | Yes (`project_id/id`) |
| Resource | [`rixl_blog_subscription`](../resources/blog_subscription) | Subscriber notification preferences | No |
| Data Source | [`rixl_project`](../data-sources/project) | Read a single project | N/A |
| Data Source | [`rixl_projects`](../data-sources/projects) | List projects in an organization | N/A |
| Data Source | [`rixl_feed`](../data-sources/feed) | Read a single feed | N/A |
| Data Source | [`rixl_feeds`](../data-sources/feeds) | List feeds in a project | N/A |
| Data Source | [`rixl_feed_stats`](../data-sources/feed_stats) | Read feed engagement statistics | N/A |
| Data Source | [`rixl_top_feeds`](../data-sources/top_feeds) | List top-performing feeds | N/A |
| Data Source | [`rixl_post`](../data-sources/post) | Read a single post | N/A |
| Data Source | [`rixl_posts`](../data-sources/posts) | List posts in a project or feed | N/A |
| Data Source | [`rixl_post_stats`](../data-sources/post_stats) | Read post engagement statistics | N/A |
| Data Source | [`rixl_top_posts`](../data-sources/top_posts) | List top-performing posts | N/A |
| Data Source | [`rixl_blog_subscription`](../data-sources/blog_subscription) | Read blog subscription status | N/A |

---

## 3. Custom Domains

| Type | Name | Capability Area | Import Support |
| :--- | :--- | :--- | :--- |
| Resource | [`rixl_custom_domain`](../resources/custom_domain) | Organization custom domain registration and DNS verification | Yes (`org_id/domain`) |
| Resource | [`rixl_project_custom_domain`](../resources/project_custom_domain) | Custom domain association with a project | Yes (`org_id/project_id`) |
| Resource | [`rixl_domain_auto_join`](../resources/domain_auto_join) | Corporate email domain auto-join setting | Yes (`org_id`) |
| Data Source | [`rixl_domain`](../data-sources/domain) | Read custom domain verification status and token | N/A |
| Data Source | [`rixl_domain_auto_join`](../data-sources/domain_auto_join) | Read domain auto-join policy state | N/A |

---

## 4. Identity & Access Management (IAM)

| Type | Name | Capability Area | Import Support |
| :--- | :--- | :--- | :--- |
| Resource | [`rixl_access_policy`](../resources/access_policy) | Least-privilege RBAC access policies | Yes (`org_id/id`) |
| Resource | [`rixl_policy_attachment`](../resources/policy_attachment) | Bindings between access policies and identities | Yes (`org_id/policy_id/attachment_id`) |
| Resource | [`rixl_api_key`](../resources/api_key) | Organization API keys for programmatic access | Yes (`org_id/id`) |
| Resource | [`rixl_client_credential`](../resources/client_credential) | Machine-to-machine OAuth2 client credentials | Yes (`id`) |
| Resource | [`rixl_auth_provider_connection`](../resources/auth_provider_connection) | Social and enterprise SSO provider connections | Yes (`id`) |
| Data Source | [`rixl_policy`](../data-sources/policy) | Read a single access policy | N/A |
| Data Source | [`rixl_policies`](../data-sources/policies) | List access policies in an organization | N/A |
| Data Source | [`rixl_policy_attachments`](../data-sources/policy_attachments) | List attachments for an access policy | N/A |
| Data Source | [`rixl_user_policies`](../data-sources/user_policies) | List access policies assigned to a user | N/A |
| Data Source | [`rixl_api_keys`](../data-sources/api_keys) | List API keys in an organization | N/A |
| Data Source | [`rixl_client_credentials`](../data-sources/client_credentials) | List OAuth2 client credentials | N/A |
| Data Source | [`rixl_providers`](../data-sources/providers) | List configured auth/SSO providers | N/A |
| Data Source | [`rixl_passkeys`](../data-sources/passkeys) | List registered passkeys | N/A |
| Data Source | [`rixl_permission_registries`](../data-sources/permission_registries) | List available IAM permission scopes | N/A |

---

## 5. Organizations & Collaboration

| Type | Name | Capability Area | Import Support |
| :--- | :--- | :--- | :--- |
| Resource | [`rixl_organization`](../resources/organization) | Multi-tenant organization management | Yes (`org_id`) |
| Resource | [`rixl_organization_invitation`](../resources/organization_invitation) | Organization member invitations | Yes (`org_id/invitation_id`) |
| Resource | [`rixl_organization_member`](../resources/organization_member) | Organization member roles and access | Yes (`org_id/user_id`) |
| Resource | [`rixl_webhook_endpoint`](../resources/webhook_endpoint) | Event-driven webhook endpoint subscriptions | Yes (`project_id/endpoint_id`) |
| Data Source | [`rixl_organization_members`](../data-sources/organization_members) | List members in an organization | N/A |
| Data Source | [`rixl_memberships`](../data-sources/memberships) | List memberships for the current user | N/A |
| Data Source | [`rixl_organization_invitations`](../data-sources/organization_invitations) | List pending organization invitations | N/A |
| Data Source | [`rixl_organization_activity`](../data-sources/organization_activity) | Read organization activity log | N/A |
| Data Source | [`rixl_check_membership`](../data-sources/check_membership) | Verify membership status | N/A |
| Data Source | [`rixl_internal_membership_info`](../data-sources/internal_membership_info) | Read internal membership metadata | N/A |
| Data Source | [`rixl_user`](../data-sources/user) | Read user profile details | N/A |
| Data Source | [`rixl_user_info`](../data-sources/user_info) | Read authenticated user identity info | N/A |

---

## 6. Dashboards & Analytics

| Type | Name | Capability Area | Import Support |
| :--- | :--- | :--- | :--- |
| Resource | [`rixl_dashboard`](../resources/dashboard) | Custom observability dashboards | Yes (`id`) |
| Resource | [`rixl_dashboard_widget`](../resources/dashboard_widget) | Charts and widgets within a dashboard | Yes (`dashboard_id/widget_id`) |
| Data Source | [`rixl_dashboard`](../data-sources/dashboard) | Read a single dashboard | N/A |
| Data Source | [`rixl_dashboards`](../data-sources/dashboards) | List accessible dashboards | N/A |
| Data Source | [`rixl_dashboard_datasets`](../data-sources/dashboard_datasets) | List available analytics datasets and metrics | N/A |
| Data Source | [`rixl_dashboard_stats`](../data-sources/dashboard_stats) | Read dashboard statistics summary | N/A |
| Data Source | [`rixl_realtime_stats`](../data-sources/realtime_stats) | Read real-time streaming telemetry | N/A |
| Data Source | [`rixl_storage_usage`](../data-sources/storage_usage) | Read current media storage consumption | N/A |
| Data Source | [`rixl_storage_usage_history`](../data-sources/storage_usage_history) | Read historical media storage usage | N/A |
| Data Source | [`rixl_bandwidth_usage`](../data-sources/bandwidth_usage) | Read current bandwidth consumption | N/A |
| Data Source | [`rixl_bandwidth_usage_history`](../data-sources/bandwidth_usage_history) | Read historical bandwidth usage | N/A |

---

## 7. Billing & Subscriptions

| Type | Name | Capability Area | Import Support |
| :--- | :--- | :--- | :--- |
| Resource | [`rixl_subscription`](../resources/subscription) | Organization or personal billing subscriptions | Yes (`org_id/id`) |
| Resource | [`rixl_payment_method`](../resources/payment_method) | Payment methods attached to a billing account | Yes (`payment_method_id`) |
| Resource | [`rixl_billing_address`](../resources/billing_address) | Billing address and tax details | Yes (`org_id`) |
| Data Source | [`rixl_subscription`](../data-sources/subscription) | Read active subscription details | N/A |
| Data Source | [`rixl_subscription_history`](../data-sources/subscription_history) | Read subscription change history | N/A |
| Data Source | [`rixl_plan`](../data-sources/plan) | Read a single billing plan | N/A |
| Data Source | [`rixl_plans`](../data-sources/plans) | List available billing plans | N/A |
| Data Source | [`rixl_plan_entitlements`](../data-sources/plan_entitlements) | Read feature entitlements for the active plan | N/A |
| Data Source | [`rixl_invoices`](../data-sources/invoices) | List invoices and payment status | N/A |
| Data Source | [`rixl_payment_methods`](../data-sources/payment_methods) | List saved payment methods | N/A |
| Data Source | [`rixl_payment_method_from_payment_intent`](../data-sources/payment_method_from_payment_intent) | Look up payment method from a payment intent | N/A |
| Data Source | [`rixl_payment_method_from_setup_intent`](../data-sources/payment_method_from_setup_intent) | Look up payment method from a setup intent | N/A |
| Data Source | [`rixl_billing_address`](../data-sources/billing_address) | Read current billing address | N/A |
| Data Source | [`rixl_usage_status`](../data-sources/usage_status) | Read billing usage and quota status | N/A |

---

## Related Guides

- [Getting Started with Rixl](getting-started) &mdash; Initial setup and authentication configuration.
- [Importing Existing Resources & State Management](importing-and-state-management) &mdash; Detailed import examples, `import {}` and `removed {}` blocks.
- [Automated Video Streaming Pipeline](video-streaming-pipeline) &mdash; End-to-end HLS streaming workflow.
- [IAM, RBAC, and Security Automation](iam-and-security) &mdash; Least-privilege policies, OAuth2 credentials, and SSO.
- [Observability, Telemetry, and Analytics](monitoring-and-analytics) &mdash; Dashboards, heatmaps, storage, and bandwidth metrics.
