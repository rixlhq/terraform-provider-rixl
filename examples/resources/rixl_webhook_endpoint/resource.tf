resource "rixl_webhook_endpoint" "events" {
  project_id  = rixl_project.production.id
  url         = "https://example.com/rixl/webhooks"
  event_types = ["image.ready", "image.failed"]
}
