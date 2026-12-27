data "apple_subscription_price_tiers" "usa" {
  subscription_id = apple_subscription.monthly.id
  territory       = "USA"
}
