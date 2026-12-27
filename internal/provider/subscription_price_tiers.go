package provider

import (
	"cmp"
	"context"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/smoketurner/terraform-provider-apple/internal/asc"
	"github.com/smoketurner/terraform-provider-apple/internal/asc/gen"
)

// Volume pricing: a subscription price has up to four additional tiers, each
// a lower price per seat from a minimum number of seats
// (https://developer.apple.com/documentation/appstoreconnectapi/configuring-volume-pricing-for-multi-seat-subscriptions).

const (
	maxPriceTiers = 4

	minQuantityDoc  = "Lowest number of seats the tier applies to, at least 2."
	tierPricePtDoc  = "ID of the price point that sets the tier's price per seat."
	tiersRulesDoc   = "at most 4, in ascending order of `min_quantity`, each with a lower price than the one before"
	proposedTierDoc = "Volume pricing tiers: " + tiersRulesDoc + "."
)

type priceTierModel struct {
	MinQuantity  types.Int64  `tfsdk:"min_quantity"`
	PricePointID types.String `tfsdk:"price_point_id"`
}

// priceTierValidators check a list of tiers without asking App Store Connect.
func priceTierValidators() []validator.List {
	return []validator.List{listvalidator.SizeBetween(1, maxPriceTiers), tierOrderValidator{}}
}

// tierOrderValidator requires each min_quantity to be at least 2 and higher
// than the one before.
type tierOrderValidator struct{}

func (tierOrderValidator) Description(context.Context) string {
	return "min_quantity must be at least 2 and increase from tier to tier"
}

func (v tierOrderValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v tierOrderValidator) ValidateList(ctx context.Context, req validator.ListRequest, resp *validator.ListResponse) {
	last := int64(1)
	for i, e := range req.ConfigValue.Elements() {
		tier, ok := e.(types.Object)
		if !ok {
			continue
		}
		q, ok := tier.Attributes()["min_quantity"].(types.Int64)
		if !ok || q.IsNull() || q.IsUnknown() {
			continue
		}
		if q.ValueInt64() <= last {
			resp.Diagnostics.AddAttributeError(req.Path.AtListIndex(i).AtName("min_quantity"), "Invalid price tiers", v.Description(ctx)+".")
			return
		}
		last = q.ValueInt64()
	}
}

func proposedTiers(tiers []priceTierModel) *[]gen.ProposedSubscriptionPriceTier {
	if len(tiers) == 0 {
		return nil
	}
	out := make([]gen.ProposedSubscriptionPriceTier, len(tiers))
	for i, t := range tiers {
		out[i] = gen.ProposedSubscriptionPriceTier{MinQuantity: int(t.MinQuantity.ValueInt64()), SubscriptionPricePointId: t.PricePointID.ValueString()}
	}
	return &out
}

func allPriceTiers(ctx context.Context, c *asc.Client, first *gen.SubscriptionPriceTiersResponse) ([]gen.SubscriptionPriceTier, error) {
	return asc.All(ctx, c, first,
		func(p *gen.SubscriptionPriceTiersResponse) []gen.SubscriptionPriceTier { return p.Data },
		func(p *gen.SubscriptionPriceTiersResponse) *string { return p.Links.Next })
}

func tierQuantity(t *gen.SubscriptionPriceTier) types.Int64 {
	if a := t.Attributes; a != nil && a.MinQuantity != nil {
		return types.Int64Value(int64(*a.MinQuantity))
	}
	return types.Int64Null()
}

func tierPricePoint(t *gen.SubscriptionPriceTier) types.String {
	if rel := t.Relationships; rel != nil && rel.SubscriptionPricePoint != nil && rel.SubscriptionPricePoint.Data != nil {
		return types.StringValue(rel.SubscriptionPricePoint.Data.Id)
	}
	return types.StringNull()
}

// readPriceTiers returns a price's additional tiers in ascending order.
func readPriceTiers(ctx context.Context, c *asc.Client, priceID string) ([]priceTierModel, error) {
	out, err := c.SubscriptionPricesAdditionalPriceTiersGetToManyRelatedWithResponse(ctx, priceID, &gen.SubscriptionPricesAdditionalPriceTiersGetToManyRelatedParams{
		Include: &[]gen.SubscriptionPricesAdditionalPriceTiersGetToManyRelatedParamsInclude{gen.SubscriptionPricesAdditionalPriceTiersGetToManyRelatedParamsIncludeSubscriptionPricePoint},
		Limit:   new(listAll),
	})
	if err := asc.Err(out, err); err != nil {
		return nil, err
	}
	all, err := allPriceTiers(ctx, c, out.JSON200)
	if err != nil {
		return nil, err
	}
	var tiers []priceTierModel
	for i := range all {
		tiers = append(tiers, priceTierModel{MinQuantity: tierQuantity(&all[i]), PricePointID: tierPricePoint(&all[i])})
	}
	slices.SortFunc(tiers, func(a, b priceTierModel) int {
		return cmp.Compare(a.MinQuantity.ValueInt64(), b.MinQuantity.ValueInt64())
	})
	return tiers, nil
}

// ---- data.apple_subscription_price_tiers ----

type subscriptionPriceTierData struct {
	ID            types.String `tfsdk:"id"`
	MinQuantity   types.Int64  `tfsdk:"min_quantity"`
	PricePointID  types.String `tfsdk:"price_point_id"`
	CustomerPrice types.String `tfsdk:"customer_price"`
	Proceeds      types.String `tfsdk:"proceeds"`
}

type subscriptionPriceTiersData struct {
	SubscriptionID types.String                `tfsdk:"subscription_id"`
	Territory      types.String                `tfsdk:"territory"`
	Tiers          []subscriptionPriceTierData `tfsdk:"tiers"`
}

var newSubscriptionPriceTiersDataSource = listDataSource("subscription_price_tiers",
	"Lists the volume pricing tiers of a subscription's prices in one territory, not counting the first tier, which "+
		"is the price itself. App Store Connect doesn't say which price a tier belongs to, so the tiers of a current "+
		"and a scheduled price are listed together.",
	map[string]dsschema.Attribute{
		"subscription_id": dsschema.StringAttribute{MarkdownDescription: "App Store Connect ID of the subscription.", Required: true},
		"territory": dsschema.StringAttribute{MarkdownDescription: "Territory of the prices, e.g. `USA`.", Required: true,
			Validators: []validator.String{territoryValidator}},
		"tiers": listOf("The tiers.", map[string]dsschema.Attribute{
			"id":             dsComputed("App Store Connect ID of the tier."),
			"min_quantity":   dsComputedInt("Lowest number of seats the tier applies to."),
			"price_point_id": dsComputed(tierPricePtDoc),
			"customer_price": dsComputed("Price customers pay per seat, in the territory's currency, e.g. `0.99`."),
			"proceeds":       dsComputed("Proceeds per seat, in the territory's currency."),
		}),
	},
	func(ctx context.Context, c *asc.Client, m *subscriptionPriceTiersData, diags *diag.Diagnostics) {
		points := map[string]pricePointData{}
		out, err := c.SubscriptionPriceTiersGetCollectionWithResponse(ctx, &gen.SubscriptionPriceTiersGetCollectionParams{
			FilterSubscription: []string{m.SubscriptionID.ValueString()},
			FilterTerritory:    &[]string{m.Territory.ValueString()},
			Include:            &[]gen.SubscriptionPriceTiersGetCollectionParamsInclude{gen.SubscriptionPriceTiersGetCollectionParamsIncludeSubscriptionPricePoint},
			Limit:              new(listAll),
		})
		var all []gen.SubscriptionPriceTier
		if err = asc.Err(out, err); err == nil {
			all, err = asc.All(ctx, c, out.JSON200,
				func(p *gen.SubscriptionPriceTiersResponse) []gen.SubscriptionPriceTier {
					for _, item := range subscriptionPricePointItems(asc.Value(p.Included)) {
						points[item.ID.ValueString()] = item
					}
					return p.Data
				},
				func(p *gen.SubscriptionPriceTiersResponse) *string { return p.Links.Next })
		}
		if err != nil {
			apiError(diags, "list subscription price tiers", err)
			return
		}
		m.Tiers = []subscriptionPriceTierData{}
		for i := range all {
			id := tierPricePoint(&all[i])
			point := points[id.ValueString()]
			m.Tiers = append(m.Tiers, subscriptionPriceTierData{ID: types.StringValue(all[i].Id), MinQuantity: tierQuantity(&all[i]),
				PricePointID: id, CustomerPrice: point.CustomerPrice, Proceeds: point.Proceeds})
		}
	})

// ---- data.apple_subscription_price_tier_equalizations ----

// dsPriceTiers is the tiers argument of a data source.
func dsPriceTiers(required bool) dsschema.ListNestedAttribute {
	return dsschema.ListNestedAttribute{
		MarkdownDescription: proposedTierDoc,
		Required:            required,
		Optional:            !required,
		Validators:          priceTierValidators(),
		NestedObject: dsschema.NestedAttributeObject{Attributes: map[string]dsschema.Attribute{
			"min_quantity":   dsschema.Int64Attribute{MarkdownDescription: minQuantityDoc, Required: true},
			"price_point_id": dsschema.StringAttribute{MarkdownDescription: tierPricePtDoc, Required: true},
		}},
	}
}

type equalizedPriceData struct {
	Territory            types.String     `tfsdk:"territory"`
	PricePointID         types.String     `tfsdk:"price_point_id"`
	AdditionalPriceTiers []priceTierModel `tfsdk:"additional_price_tiers"`
}

type tierEqualizationsData struct {
	SubscriptionID       types.String         `tfsdk:"subscription_id"`
	PricePointID         types.String         `tfsdk:"price_point_id"`
	AdditionalPriceTiers []priceTierModel     `tfsdk:"additional_price_tiers"`
	Territories          types.Set            `tfsdk:"territories"`
	Prices               []equalizedPriceData `tfsdk:"prices"`
}

var newSubscriptionPriceTierEqualizationsDataSource = listDataSource("subscription_price_tier_equalizations",
	"Converts a price with volume pricing tiers in one territory to equivalent prices in the other territories, for "+
		"setting each territory's `apple_subscription_price`. Nothing is saved.",
	map[string]dsschema.Attribute{
		"subscription_id":        dsschema.StringAttribute{MarkdownDescription: "App Store Connect ID of the subscription.", Required: true},
		"price_point_id":         dsschema.StringAttribute{MarkdownDescription: "ID of the price point for one seat, which sets the base territory.", Required: true},
		"additional_price_tiers": dsPriceTiers(true),
		"territories":            dsFilter("Only prices in these territories, e.g. `GBR`."),
		"prices": listOf("The equivalent price of each territory other than the base territory.", map[string]dsschema.Attribute{
			"territory":      dsComputed("Territory of the price, e.g. `GBR`."),
			"price_point_id": dsComputed("ID of the price point for one seat."),
			"additional_price_tiers": listOf("The volume pricing tiers, for the argument of `apple_subscription_price`.", map[string]dsschema.Attribute{
				"min_quantity":   dsComputedInt("Lowest number of seats the tier applies to."),
				"price_point_id": dsComputed(tierPricePtDoc),
			}),
		}),
	},
	func(ctx context.Context, c *asc.Client, m *tierEqualizationsData, diags *diag.Diagnostics) {
		var body gen.SubscriptionPriceTierEqualizationCreateRequest
		body.Data.Type = gen.SubscriptionPriceTierEqualizationCreateRequestDataTypeSubscriptionPriceTierEqualizations
		asc.Alloc(&body.Data.Attributes).AdditionalPriceTiers = proposedTiers(m.AdditionalPriceTiers)
		rel := &body.Data.Relationships
		rel.Subscription.Data.Id = m.SubscriptionID.ValueString()
		rel.Subscription.Data.Type = gen.SubscriptionPriceTierEqualizationCreateRequestDataRelationshipsSubscriptionDataTypeSubscriptions
		rel.BasePricePoint.Data.Id = m.PricePointID.ValueString()
		rel.BasePricePoint.Data.Type = gen.SubscriptionPriceTierEqualizationCreateRequestDataRelationshipsBasePricePointDataTypeSubscriptionPricePoints
		out, err := c.SubscriptionPriceTierEqualizationsCreateInstanceWithResponse(ctx, nil, body)
		if err := asc.Err(out, err); err != nil {
			apiError(diags, "equalize subscription price tiers", err)
			return
		}
		m.Prices = []equalizedPriceData{}
		for _, p := range asc.Value(asc.Value(out.JSON201.Data.Attributes).EqualizedPrices) {
			if !passes(ctx, m.Territories, asc.Value(p.TerritoryId), diags) {
				continue
			}
			price := equalizedPriceData{Territory: stringValue(p.TerritoryId), PricePointID: stringValue(p.BasePricePointId)}
			for _, t := range asc.Value(p.AdditionalPriceTiers) {
				price.AdditionalPriceTiers = append(price.AdditionalPriceTiers,
					priceTierModel{MinQuantity: types.Int64Value(int64(t.MinQuantity)), PricePointID: types.StringValue(t.SubscriptionPricePointId)})
			}
			m.Prices = append(m.Prices, price)
		}
	})

// ---- data.apple_subscription_price_change_preview ----

type proposedChangeData struct {
	Territory            types.String     `tfsdk:"territory"`
	StartDate            types.String     `tfsdk:"start_date"`
	PricePointID         types.String     `tfsdk:"price_point_id"`
	AdditionalPriceTiers []priceTierModel `tfsdk:"additional_price_tiers"`
}

type changeResultData struct {
	Territory  types.String `tfsdk:"territory"`
	ChangeType types.String `tfsdk:"change_type"`
}

type priceChangePreviewData struct {
	SubscriptionID  types.String         `tfsdk:"subscription_id"`
	ProposedChanges []proposedChangeData `tfsdk:"proposed_changes"`
	ChangeResults   []changeResultData   `tfsdk:"change_results"`
}

var newSubscriptionPriceChangePreviewDataSource = listDataSource("subscription_price_change_preview",
	"Compares proposed subscription prices with the current ones, to see how they affect existing subscribers before "+
		"setting them with `apple_subscription_price`. Nothing is saved.",
	map[string]dsschema.Attribute{
		"subscription_id": dsschema.StringAttribute{MarkdownDescription: "App Store Connect ID of the subscription.", Required: true},
		"proposed_changes": dsschema.ListNestedAttribute{
			MarkdownDescription: "The proposed prices.",
			Required:            true,
			Validators:          []validator.List{listvalidator.SizeAtLeast(1)},
			NestedObject: dsschema.NestedAttributeObject{Attributes: map[string]dsschema.Attribute{
				"territory": dsschema.StringAttribute{MarkdownDescription: "Territory of the price, e.g. `USA`.", Required: true,
					Validators: []validator.String{territoryValidator}},
				"start_date": dsschema.StringAttribute{MarkdownDescription: "First day of the price, e.g. `2026-12-01`.", Required: true,
					Validators: []validator.String{dateValidator}},
				"price_point_id":         dsschema.StringAttribute{MarkdownDescription: "ID of the price point for one seat.", Required: true},
				"additional_price_tiers": dsPriceTiers(false),
			}},
		},
		"change_results": listOf("The effect of each proposed price.", map[string]dsschema.Attribute{
			"territory": dsComputed("Territory of the price, e.g. `USA`."),
			"change_type": dsComputed("`INCREASE_PRESERVABLE` for a higher price, the only change where `preserve_current_price` " +
				"keeps existing subscribers' price; `DECREASE_NOT_PRESERVABLE` for a lower price; `MIXED_NOT_PRESERVABLE` for a " +
				"price higher for some seat counts and lower for others; or `NO_CHANGE`."),
		}),
	},
	func(ctx context.Context, c *asc.Client, m *priceChangePreviewData, diags *diag.Diagnostics) {
		var body gen.SubscriptionPriceChangePreviewCreateRequest
		body.Data.Type = gen.SubscriptionPriceChangePreviewCreateRequestDataTypeSubscriptionPriceChangePreviews
		body.Data.Relationships.Subscription.Data.Id = m.SubscriptionID.ValueString()
		body.Data.Relationships.Subscription.Data.Type = gen.SubscriptionPriceChangePreviewCreateRequestDataRelationshipsSubscriptionDataTypeSubscriptions
		changes := asc.Alloc(&asc.Alloc(&body.Data.Attributes).ProposedChanges)
		for _, p := range m.ProposedChanges {
			change := asc.Push(changes)
			change.TerritoryId, change.BasePricePointId = knownString(p.Territory), knownString(p.PricePointID)
			change.StartDate, change.AdditionalPriceTiers = parseDate(p.StartDate), proposedTiers(p.AdditionalPriceTiers)
		}
		out, err := c.SubscriptionPriceChangePreviewsCreateInstanceWithResponse(ctx, body)
		if err := asc.Err(out, err); err != nil {
			apiError(diags, "preview subscription price change", err)
			return
		}
		m.ChangeResults = []changeResultData{}
		for _, r := range asc.Value(asc.Value(out.JSON201.Data.Attributes).ChangeResults) {
			m.ChangeResults = append(m.ChangeResults, changeResultData{Territory: stringValue(r.TerritoryId), ChangeType: stringValue(r.ChangeType)})
		}
	})

// validateTierPlanType rejects tiers on a monthly plan, which customers
// can't buy in quantity.
func validateTierPlanType(tiers types.List, planType types.String, diags *diag.Diagnostics) {
	if !tiers.IsNull() && !tiers.IsUnknown() && planType.ValueString() == string(gen.SubscriptionPlanTypeMONTHLY) {
		diags.AddAttributeError(path.Root("additional_price_tiers"), "Invalid price tiers", "Only an `UPFRONT` plan can have volume pricing tiers.")
	}
}
