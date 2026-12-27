data "apple_subscription_price_points" "usa" {
  subscription_id = apple_subscription.monthly.id
  territories     = ["USA"]
}

locals {
  usa = { for p in data.apple_subscription_price_points.usa.price_points : p.customer_price => p.id }
}

data "apple_subscription_price_tier_equalizations" "all" {
  subscription_id = apple_subscription.monthly.id
  price_point_id  = local.usa["9.99"]
  additional_price_tiers = [
    { min_quantity = 2, price_point_id = local.usa["8.99"] },
    { min_quantity = 10, price_point_id = local.usa["7.99"] },
  ]
}

resource "apple_subscription_price" "equalized" {
  for_each = { for p in data.apple_subscription_price_tier_equalizations.all.prices : p.territory => p }

  subscription_id        = apple_subscription.monthly.id
  price_point_id         = each.value.price_point_id
  additional_price_tiers = each.value.additional_price_tiers
}
