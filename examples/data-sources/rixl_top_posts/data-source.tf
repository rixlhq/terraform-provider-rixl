data "rixl_top_posts" "popular" {
  feed_id = var.rixl_feed_id
  limit   = 10
}
