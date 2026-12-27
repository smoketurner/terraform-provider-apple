package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	tier2At299  = `{ min_quantity = 2, price_point_id = local.sub_points["USA-2.99"] }`
	tier10At199 = `{ min_quantity = 10, price_point_id = local.sub_points["USA-1.99"] }`
)

func priceTiers(tiers string) string {
	return "additional_price_tiers = [" + tiers + "]"
}

func TestAccSubscriptionPriceTiers(t *testing.T) {
	env := newTestEnv(t)
	_, locals := env.testflightApp()
	var subID string
	const price = "apple_subscription_price.usa"
	cfg := func(extra string) string {
		return locals + subscriptionPricesConfig(subscriptionPrice("usa", "4.99", extra))
	}
	const scheduled = "start_date = \"2099-01-01\"\n"
	const list = `
data "apple_subscription_price_tiers" "usa" {
  subscription_id = apple_subscription.monthly.id
  territory       = "USA"
  depends_on      = [apple_subscription_price.usa]
}
data "apple_subscription_price_tiers" "gbr" {
  subscription_id = apple_subscription.monthly.id
  territory       = "GBR"
  depends_on      = [apple_subscription_price.usa]
}
`
	env.run(resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: cfg(scheduled+priceTiers(tier2At299+","+tier10At199)) + list,
				Check: resource.ComposeAggregateTestCheckFunc(
					captureAttr("apple_subscription.monthly", "id", &subID),
					resource.TestCheckResourceAttr(price, "additional_price_tiers.#", "2"),
					resource.TestCheckResourceAttr(price, "additional_price_tiers.1.min_quantity", "10"),
					resource.TestCheckResourceAttr("data.apple_subscription_price_tiers.usa", "tiers.#", "2"),
					resource.TestCheckResourceAttr("data.apple_subscription_price_tiers.usa", "tiers.0.min_quantity", "2"),
					resource.TestCheckResourceAttr("data.apple_subscription_price_tiers.usa", "tiers.0.customer_price", "2.99"),
					resource.TestCheckResourceAttrPair("data.apple_subscription_price_tiers.usa", "tiers.0.price_point_id", price, "additional_price_tiers.0.price_point_id"),
					resource.TestCheckResourceAttr("data.apple_subscription_price_tiers.gbr", "tiers.#", "0"),
				),
			},
			{
				Config:           cfg(scheduled + priceTiers(tier2At299+","+tier10At199)),
				ConfigPlanChecks: expectAction(price, plancheck.ResourceActionNoop),
			},
			{
				ResourceName: price, ImportState: true, ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					return subID + "/" + s.RootModule().Resources[price].Primary.ID, nil
				},
			},
			{
				// Tiers can't be changed, so a change replaces the price.
				Config:           cfg(scheduled + priceTiers(tier2At299)),
				ConfigPlanChecks: expectAction(price, plancheck.ResourceActionDestroyBeforeCreate),
				Check:            resource.TestCheckResourceAttr(price, "additional_price_tiers.#", "1"),
			},
			{
				Config:           cfg(scheduled),
				ConfigPlanChecks: expectAction(price, plancheck.ResourceActionDestroyBeforeCreate),
				Check:            resource.TestCheckNoResourceAttr(price, "additional_price_tiers.#"),
			},
			{
				Config:           cfg(scheduled),
				ConfigPlanChecks: expectAction(price, plancheck.ResourceActionNoop),
			},
		},
	})
}

func TestAccSubscriptionPriceTiersInvalid(t *testing.T) {
	env := newTestEnv(t)
	_, locals := env.testflightApp()
	tier := func(quantity, price string) string {
		return `{ min_quantity = ` + quantity + `, price_point_id = local.sub_points["USA-` + price + `"] }`
	}
	var steps []resource.TestStep
	for _, tc := range []struct{ extra, want string }{
		{priceTiers(""), `at least 1`},
		{priceTiers(tier("2", "2.99") + "," + tier("3", "1.99") + "," + tier("4", "0.99") + "," + tier("5", "0.0") + "," + tier("6", "0.0")), `at\s+most 4`},
		{priceTiers(tier("1", "2.99")), `min_quantity must be at least 2`},
		{priceTiers(tier("5", "2.99") + "," + tier("5", "1.99")), `increase from\s+tier to tier`},
		{priceTiers(tier("5", "2.99") + "," + tier("3", "1.99")), `increase from\s+tier to tier`},
		{"plan_type = \"MONTHLY\"\n" + priceTiers(tier("2", "2.99")), "Only an `UPFRONT` plan"},
		{priceTiers(tier("2", "4.99")), `PRICE_TIERS_NOT_DECREASING`},
	} {
		steps = append(steps, resource.TestStep{
			Config:      locals + subscriptionPricesConfig(subscriptionPrice("usa", "4.99", tc.extra)),
			ExpectError: regexp.MustCompile(tc.want),
		})
	}
	env.run(resource.TestCase{Steps: steps})
}

func TestAccSubscriptionPriceTierEqualizations(t *testing.T) {
	env := newTestEnv(t)
	_, locals := env.testflightApp()
	cfg := func(tiers, extra string) string {
		return locals + subscriptionPricesConfig(`
data "apple_subscription_price_tier_equalizations" "all" {
  subscription_id        = apple_subscription.monthly.id
  price_point_id         = local.sub_points["USA-4.99"]
  additional_price_tiers = [`+tiers+`]
`+extra+`
}

resource "apple_subscription_price" "equalized" {
  subscription_id        = apple_subscription.monthly.id
  price_point_id         = { for p in data.apple_subscription_price_tier_equalizations.all.prices : p.territory => p.price_point_id }["GBR"]
  additional_price_tiers = { for p in data.apple_subscription_price_tier_equalizations.all.prices : p.territory => p.additional_price_tiers }["GBR"]
}
`)
	}
	const data, gbr = "data.apple_subscription_price_tier_equalizations.all", "apple_subscription_price.equalized"
	env.run(resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: cfg(tier2At299+","+tier10At199, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(data, "prices.#", "4"),
					resource.TestCheckResourceAttr(gbr, "territory", "GBR"),
					resource.TestCheckResourceAttr(gbr, "additional_price_tiers.#", "2"),
					resource.TestCheckResourceAttr(gbr, "additional_price_tiers.1.min_quantity", "10"),
				),
			},
			{
				Config: cfg(tier2At299+","+tier10At199, `territories = ["GBR", "JPN"]`),
				Check:  resource.TestCheckResourceAttr(data, "prices.#", "2"),
			},
			{
				Config:      cfg(tier10At199+","+tier2At299, ""),
				ExpectError: regexp.MustCompile(`min_quantity must be at least 2 and increase`),
			},
			{
				Config:      cfg(`{ min_quantity = 2, price_point_id = local.sub_points["USA-4.99"] }`, ""),
				ExpectError: regexp.MustCompile(`PRICE_TIERS_NOT_DECREASING`),
			},
		},
	})
}

func TestAccSubscriptionPriceChangePreview(t *testing.T) {
	env := newTestEnv(t)
	_, locals := env.testflightApp()
	current := subscriptionPrice("usa", "2.99", priceTiers(tier10At199))
	cfg := func(changes string) string {
		return locals + subscriptionPricesConfig(current+`
data "apple_subscription_price_change_preview" "p" {
  subscription_id  = apple_subscription.monthly.id
  proposed_changes = [`+changes+`]
  depends_on       = [apple_subscription_price.usa]
}
`)
	}
	change := func(price, tiers string) string {
		return `{
    territory      = "USA"
    start_date     = "2099-01-01"
    price_point_id = local.sub_points["USA-` + price + `"]
    ` + tiers + `
  }`
	}
	const data = "data.apple_subscription_price_change_preview.p"
	var steps []resource.TestStep
	for _, tc := range []struct{ price, tiers, want string }{
		{"4.99", "", "INCREASE_PRESERVABLE"},
		{"1.99", "", "DECREASE_NOT_PRESERVABLE"},
		{"4.99", priceTiers(`{ min_quantity = 10, price_point_id = local.sub_points["USA-0.99"] }`), "MIXED_NOT_PRESERVABLE"},
		{"2.99", priceTiers(tier10At199), "NO_CHANGE"},
	} {
		steps = append(steps, resource.TestStep{
			Config: cfg(change(tc.price, tc.tiers)),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(data, "change_results.#", "1"),
				resource.TestCheckResourceAttr(data, "change_results.0.territory", "USA"),
				resource.TestCheckResourceAttr(data, "change_results.0.change_type", tc.want),
			),
		})
	}
	steps = append(steps,
		resource.TestStep{Config: cfg(""), ExpectError: regexp.MustCompile(`at least 1`)},
		resource.TestStep{
			Config:      cfg(`{ territory = "GBR", start_date = "2099-01-01", price_point_id = local.sub_points["USA-4.99"] }`),
			ExpectError: regexp.MustCompile(`of this\s+subscription in GBR`),
		},
	)
	env.run(resource.TestCase{Steps: steps})
}
