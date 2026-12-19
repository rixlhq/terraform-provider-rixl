---
page_title: "Provider: Rixl - Cloud Video Streaming, HLS Transcoding & Media Infrastructure"
description: |-
  Official Terraform provider for Rixl: declare and automate video streaming pipelines, multi-bitrate HLS transcoding, media feeds, custom domains, IAM access policies, API keys, OAuth client credentials, analytics dashboards, and billing subscriptions via the Rixl REST API.
---

# Rixl Provider

The **Rixl Terraform Provider** enables platform engineers, media architects, and DevOps teams to declare, deploy, and manage video streaming pipelines and media infrastructure as code on [Rixl](https://rixl.com).

Rixl delivers high-performance, developer-first video streaming with automated multi-bitrate HLS (HTTP Live Streaming) transcoding, multi-track audio, localized subtitles (WebVTT/SRT), timecoded chapters, image processing, content syndication feeds, granular IAM policies, and real-time observability telemetry.

Built on the modern **Terraform Plugin Framework** (protocol version 6), the provider is compatible with both **Terraform >= 1.5** and **OpenTofu >= 1.6**. It supports strongly typed models, comprehensive schema validation, sensitive credential protection, and automatic retry handling for asynchronous media processing. Provider settings can be supplied via HCL attributes or environment variables: `RIXL_API_KEY`, `RIXL_BEARER_TOKEN`, and `RIXL_BASE_URL` (defaults to `https://api.rixl.com`).

## Guides & Architectural Walkthroughs

Explore step-by-step guides covering core video streaming and platform automation workflows:

- [Getting Started with Rixl](guides/getting-started) &mdash; Installation, authentication options (API Key vs OAuth2 Bearer), and provisioning your first project.
- [Automated Video Streaming Pipeline](guides/video-streaming-pipeline) &mdash; End-to-end HLS video transcoding, multi-track audio, localized subtitles, and navigation chapters.
- [Custom Domains and Auto-Join Management](guides/custom-domains) &mdash; Organization domain verification, project domain associations, and corporate email auto-join policies.
- [Content Feeds, Playlists, and Media Distribution](guides/content-feeds-and-distribution) &mdash; Structured video channels, curated playlists, rich media posts, image publishing, and automated blog notifications.
- [IAM, RBAC, and Security Automation](guides/iam-and-security) &mdash; Least-privilege access policies, machine-to-machine OAuth2 credentials, API key rotation, and enterprise SSO connections.
- [Observability, Telemetry, and Analytics](guides/monitoring-and-analytics) &mdash; Custom telemetry dashboards, audience retention heatmaps, hot segments, bandwidth consumption, and storage metrics.
- [Importing Existing Resources & State Management](guides/importing-and-state-management) &mdash; Exact import ID formats for all 20 importable resources, declarative `import {}` and `removed {}` blocks, and non-importable resources.
- [API Coverage Matrix](guides/api-coverage) &mdash; Category-by-category index of all 26 resources and 64 data sources with import support status.

## Overview of Resources & Data Sources

| Category | Description | Resources | Data Sources |
| :--- | :--- | :--- | :--- |
| **Video & Media** | Video asset uploading, multi-bitrate HLS transcoding, chapters, multi-language subtitles, alternative audio tracks, and optimized images | [`rixl_video`](resources/video), [`rixl_video_chapters`](resources/video_chapters), [`rixl_subtitle`](resources/subtitle), [`rixl_audio_track`](resources/audio_track), [`rixl_image`](resources/image) | [`rixl_video`](data-sources/video), [`rixl_videos`](data-sources/videos), [`rixl_video_stats`](data-sources/video_stats), [`rixl_video_heatmap`](data-sources/video_heatmap), [`rixl_video_hot_segments`](data-sources/video_hot_segments), [`rixl_top_videos`](data-sources/top_videos), [`rixl_image`](data-sources/image), [`rixl_images`](data-sources/images), [`rixl_image_stats`](data-sources/image_stats), [`rixl_top_images`](data-sources/top_images), [`rixl_chapters`](data-sources/chapters), [`rixl_subtitles`](data-sources/subtitles), [`rixl_audio_tracks`](data-sources/audio_tracks), [`rixl_languages`](data-sources/languages) |
| **Projects & Content** | Isolated environments, content feeds (channels, playlists), posts, and blog subscriptions | [`rixl_project`](resources/project), [`rixl_feed`](resources/feed), [`rixl_post`](resources/post), [`rixl_blog_subscription`](resources/blog_subscription) | [`rixl_project`](data-sources/project), [`rixl_projects`](data-sources/projects), [`rixl_feed`](data-sources/feed), [`rixl_feeds`](data-sources/feeds), [`rixl_feed_stats`](data-sources/feed_stats), [`rixl_top_feeds`](data-sources/top_feeds), [`rixl_post`](data-sources/post), [`rixl_posts`](data-sources/posts), [`rixl_post_stats`](data-sources/post_stats), [`rixl_top_posts`](data-sources/top_posts), [`rixl_blog_subscription`](data-sources/blog_subscription) |
| **Custom Domains** | Organization custom domains, project domain associations, and email auto-join policies | [`rixl_custom_domain`](resources/custom_domain), [`rixl_project_custom_domain`](resources/project_custom_domain), [`rixl_domain_auto_join`](resources/domain_auto_join) | [`rixl_domain`](data-sources/domain), [`rixl_domain_auto_join`](data-sources/domain_auto_join) |
| **Identity & Access Management (IAM)** | Granular RBAC access policies, policy attachments, API keys, OAuth client credentials, and SSO | [`rixl_access_policy`](resources/access_policy), [`rixl_policy_attachment`](resources/policy_attachment), [`rixl_api_key`](resources/api_key), [`rixl_client_credential`](resources/client_credential), [`rixl_auth_provider_connection`](resources/auth_provider_connection) | [`rixl_policy`](data-sources/policy), [`rixl_policies`](data-sources/policies), [`rixl_policy_attachments`](data-sources/policy_attachments), [`rixl_user_policies`](data-sources/user_policies), [`rixl_api_keys`](data-sources/api_keys), [`rixl_client_credentials`](data-sources/client_credentials), [`rixl_providers`](data-sources/providers), [`rixl_passkeys`](data-sources/passkeys), [`rixl_permission_registries`](data-sources/permission_registries) |
| **Organizations & Collaboration** | Multi-tenant organization structure, invitations, member access, and webhook endpoints | [`rixl_organization`](resources/organization), [`rixl_organization_invitation`](resources/organization_invitation), [`rixl_organization_member`](resources/organization_member), [`rixl_webhook_endpoint`](resources/webhook_endpoint) | [`rixl_organization_members`](data-sources/organization_members), [`rixl_memberships`](data-sources/memberships), [`rixl_organization_invitations`](data-sources/organization_invitations), [`rixl_organization_activity`](data-sources/organization_activity), [`rixl_check_membership`](data-sources/check_membership), [`rixl_internal_membership_info`](data-sources/internal_membership_info), [`rixl_user`](data-sources/user), [`rixl_user_info`](data-sources/user_info) |
| **Dashboards & Analytics** | Custom observability dashboards, widgets, bandwidth usage, and storage tracking | [`rixl_dashboard`](resources/dashboard), [`rixl_dashboard_widget`](resources/dashboard_widget) | [`rixl_dashboard`](data-sources/dashboard), [`rixl_dashboards`](data-sources/dashboards), [`rixl_dashboard_datasets`](data-sources/dashboard_datasets), [`rixl_dashboard_stats`](data-sources/dashboard_stats), [`rixl_realtime_stats`](data-sources/realtime_stats), [`rixl_storage_usage`](data-sources/storage_usage), [`rixl_storage_usage_history`](data-sources/storage_usage_history), [`rixl_bandwidth_usage`](data-sources/bandwidth_usage), [`rixl_bandwidth_usage_history`](data-sources/bandwidth_usage_history) |
| **Billing & Subscriptions** | Subscription plan management, payment methods, billing addresses, and usage status | [`rixl_subscription`](resources/subscription), [`rixl_payment_method`](resources/payment_method), [`rixl_billing_address`](resources/billing_address) | [`rixl_subscription`](data-sources/subscription), [`rixl_subscription_history`](data-sources/subscription_history), [`rixl_plan`](data-sources/plan), [`rixl_plans`](data-sources/plans), [`rixl_plan_entitlements`](data-sources/plan_entitlements), [`rixl_invoices`](data-sources/invoices), [`rixl_payment_methods`](data-sources/payment_methods), [`rixl_payment_method_from_payment_intent`](data-sources/payment_method_from_payment_intent), [`rixl_payment_method_from_setup_intent`](data-sources/payment_method_from_setup_intent), [`rixl_billing_address`](data-sources/billing_address), [`rixl_usage_status`](data-sources/usage_status) |

## Example Usage

### API Key Authentication (Recommended for CI/CD and Automation)

```terraform
terraform {
  required_providers {
    rixl = {
      source  = "rixlhq/rixl"
      version = "~> 1.8"
    }
  }
}

provider "rixl" {
  api_key = var.rixl_api_key # or export RIXL_API_KEY
}

# 1. Create a project
resource "rixl_project" "prod" {
  org_id = var.rixl_org_id
  name   = "production-streaming"
}

# 2. Configure an organization custom domain
resource "rixl_custom_domain" "company_domain" {
  org_id = var.rixl_org_id
  domain = "media.example.com"
}

resource "rixl_project_custom_domain" "domain_mapping" {
  org_id        = var.rixl_org_id
  project_id    = rixl_project.prod.id
  custom_domain = rixl_custom_domain.company_domain.domain
}

# 3. Create a content feed
resource "rixl_feed" "main" {
  project_id   = rixl_project.prod.id
  name         = "main-stream"
  description  = "Featured video feed"
  allow_videos = true
  allow_images = true
}

# 4. Upload and transcode a video
resource "rixl_video" "intro" {
  project_id       = rixl_project.prod.id
  name             = "Product Intro"
  file_path        = "${path.module}/media/intro.mp4"
  poster_file_path = "${path.module}/media/poster.jpg"
}

# 5. Attach navigation chapters to the video
resource "rixl_video_chapters" "intro_chapters" {
  project_id = rixl_project.prod.id
  video_id   = rixl_video.intro.id

  chapters = [
    {
      title          = "Introduction"
      start_time_sec = 0.0
    },
    {
      title          = "Overview"
      start_time_sec = 30.5
    },
    {
      title          = "Next Steps"
      start_time_sec = 90.0
    },
  ]
}
```

### Dynamic OAuth2 Bearer Token Authentication

```terraform
provider "rixl" {
  bearer_token = var.rixl_bearer_token # or export RIXL_BEARER_TOKEN
}
```

## Schema

<!-- schema generated by tfplugindocs -->
<!-- schema generated by tfplugindocs -->
## Schema

### Optional

- `api_key` (String, Sensitive) Rixl API key for authenticating requests. May also be set via the `RIXL_API_KEY` environment variable.
- `base_url` (String) Rixl API base URL. Defaults to `https://api.rixl.com`. May also be set via the `RIXL_BASE_URL` environment variable.
- `bearer_token` (String, Sensitive) Rixl OAuth / Bearer token for authenticating requests. May also be set via the `RIXL_BEARER_TOKEN` environment variable.
