data "apple_subscription_price_change_preview" "usa" {
  subscription_id = apple_subscription.monthly.id
  proposed_changes = [{
    territory      = "USA"
    start_date     = "2027-03-01"
    price_point_id = data.apple_subscription_price_points.usd.price_points[0].id
  }]
}
