package asctest

import (
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/smoketurner/terraform-provider-apple/internal/asc"
	"github.com/smoketurner/terraform-provider-apple/internal/asc/gen"
)

// Volume pricing tiers. A price has up to four additional tiers, created
// with it and never changed; each has a higher minimum quantity and a lower
// price than the one before
// (https://developer.apple.com/documentation/appstoreconnectapi/configuring-volume-pricing-for-multi-seat-subscriptions).
// Equalizations and change previews are calculated and not saved.

// tierPoint is a tier's index into priceTiers from a number of seats.
type tierPoint struct {
	minQuantity, tier int
}

// checkPriceTiers validates a price's additional tiers with Apple's
// documented error codes, and returns every tier, the first included.
func checkPriceTiers(w http.ResponseWriter, subID, territory string, base int, tiers []gen.ProposedSubscriptionPriceTier) ([]tierPoint, bool) {
	points := []tierPoint{{1, base}}
	fail := func(code, detail string) ([]tierPoint, bool) {
		conflict(w, code, detail, "")
		return nil, false
	}
	if len(tiers) > 4 {
		return fail("TOO_MANY_PRICE_TIERS", "A price can have at most four additional tiers.")
	}
	for _, t := range tiers {
		last := points[len(points)-1]
		owner, tierTerritory, tier, ok := parsePricePoint(t.SubscriptionPricePointId)
		switch {
		case !ok || owner != subID || tierTerritory != territory:
			return fail("ENTITY_ERROR.RELATIONSHIP.INVALID", "There is no price point '"+t.SubscriptionPricePointId+"' of this subscription in "+territory+".")
		case t.MinQuantity < 2:
			return fail("INVALID_PRICE_TIER_QUANTITY", "A tier's minQuantity must be at least 2.")
		case t.MinQuantity <= last.minQuantity:
			return fail("PRICE_TIERS_NOT_ASCENDING", "Tiers must be in ascending order of minQuantity.")
		case tier >= last.tier:
			return fail("PRICE_TIERS_NOT_DECREASING", "Each tier must cost less than the tier before it.")
		}
		points = append(points, tierPoint{t.MinQuantity, tier})
	}
	return points, true
}

// inlinePriceTiers returns the tiers a price create request refers to by
// local ID.
func inlinePriceTiers(w http.ResponseWriter, req *gen.SubscriptionPriceCreateRequest) ([]gen.ProposedSubscriptionPriceTier, bool) {
	included := map[string]gen.ProposedSubscriptionPriceTier{}
	for i, t := range asc.Value(req.Included) {
		id := asc.Value(t.Id)
		if !strings.HasPrefix(id, "${") || !strings.HasSuffix(id, "}") {
			conflict(w, "ENTITY_ERROR.INCLUDED.INVALID_ID", "For inline creation, the id must be a local id with the format '${local-id}'.", fmt.Sprintf("/included/%d/id", i))
			return nil, false
		}
		tier := gen.ProposedSubscriptionPriceTier{MinQuantity: asc.Value(asc.Value(t.Attributes).MinQuantity)}
		if rel := t.Relationships; rel != nil && rel.SubscriptionPricePoint != nil && rel.SubscriptionPricePoint.Data != nil {
			tier.SubscriptionPricePointId = rel.SubscriptionPricePoint.Data.Id
		}
		included[id] = tier
	}
	var tiers []gen.ProposedSubscriptionPriceTier
	if rel := req.Data.Relationships.AdditionalPriceTiers; rel != nil {
		for i, ref := range asc.Value(rel.Data) {
			tier, ok := included[ref.Id]
			if !ok {
				conflict(w, "ENTITY_ERROR.RELATIONSHIP.INVALID", "The tier '"+ref.Id+"' is not included.", fmt.Sprintf("/data/relationships/additionalPriceTiers/data/%d", i))
				return nil, false
			}
			tiers = append(tiers, tier)
		}
	}
	return tiers, true
}

func (s *Server) newPriceTiers(tiers []gen.ProposedSubscriptionPriceTier) []gen.SubscriptionPriceTier {
	var out []gen.SubscriptionPriceTier
	for _, t := range tiers {
		tier := gen.SubscriptionPriceTier{Id: s.newID("T"), Type: gen.SubscriptionPriceTierTypeSubscriptionPriceTiers}
		alloc(&tier.Attributes).MinQuantity = new(t.MinQuantity)
		d := alloc(&alloc(&alloc(&tier.Relationships).SubscriptionPricePoint).Data)
		d.Id, d.Type = t.SubscriptionPricePointId, "subscriptionPricePoints"
		out = append(out, tier)
	}
	return out
}

// withPriceTiers returns a price as listed with include=additionalPriceTiers:
// with the IDs of its tiers, or an empty list.
func (s *Server) withPriceTiers(p gen.SubscriptionPrice) gen.SubscriptionPrice {
	rels := *p.Relationships
	rels.AdditionalPriceTiers = nil
	data := alloc(&alloc(&rels.AdditionalPriceTiers).Data)
	for _, t := range s.subPricing.tiers[p.Id] {
		e := asc.Push(data)
		e.Id, e.Type = t.Id, "subscriptionPriceTiers"
	}
	*data = nonNil(*data)
	p.Relationships = &rels
	return p
}

// writePriceTiers writes a page of tiers. Their price points are left out
// unless included.
func writePriceTiers(w http.ResponseWriter, r *http.Request, tiers []gen.SubscriptionPriceTier, limit *int, includePoints bool) {
	data, links, meta, ok := page(w, r, tiers, limit, maxLimit)
	if !ok {
		return
	}
	resp := gen.SubscriptionPriceTiersResponse{Data: slices.Clone(nonNil(data)), Links: links, Meta: meta}
	for i := range resp.Data {
		if !includePoints {
			resp.Data[i].Relationships = nil
			continue
		}
		subID, territory, tier, _ := parsePricePoint(resp.Data[i].Relationships.SubscriptionPricePoint.Data.Id)
		*asc.Append(&resp.Included) = renderSubscriptionPricePoint(subID, territory, tier)
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) SubscriptionPricesAdditionalPriceTiersGetToManyRelated(w http.ResponseWriter, r *http.Request, id string, params gen.SubscriptionPricesAdditionalPriceTiersGetToManyRelatedParams) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.subPricing.prices[id]; !ok {
		notFound(w, "subscriptionPrices", id)
		return
	}
	writePriceTiers(w, r, s.subPricing.tiers[id], params.Limit, params.Include != nil)
}

func (s *Server) SubscriptionPriceTiersGetCollection(w http.ResponseWriter, r *http.Request, params gen.SubscriptionPriceTiersGetCollectionParams) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var tiers []gen.SubscriptionPriceTier
	for _, id := range sortedKeys(s.subPricing.prices) {
		if slices.Contains(params.FilterSubscription, s.subPricing.priceOwner[id]) &&
			matches(params.FilterTerritory, s.subPricing.prices[id].Relationships.Territory.Data.Id) {
			tiers = append(tiers, s.subPricing.tiers[id]...)
		}
	}
	writePriceTiers(w, r, tiers, params.Limit, params.Include != nil)
}

func (s *Server) SubscriptionPriceTierEqualizationsCreateInstance(w http.ResponseWriter, r *http.Request, _ gen.SubscriptionPriceTierEqualizationsCreateInstanceParams) {
	var req gen.SubscriptionPriceTierEqualizationCreateRequest
	if !decode(w, r, &req) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	subID, pointID := req.Data.Relationships.Subscription.Data.Id, req.Data.Relationships.BasePricePoint.Data.Id
	owner, territory, base, ok := parsePricePoint(pointID)
	if !ok || owner != subID {
		conflict(w, "ENTITY_ERROR.RELATIONSHIP.INVALID", "There is no price point '"+pointID+"' of this subscription.", "/data/relationships/basePricePoint")
		return
	}
	points, ok := checkPriceTiers(w, subID, territory, base, asc.Value(asc.Value(req.Data.Attributes).AdditionalPriceTiers))
	if !ok {
		return
	}
	out := gen.SubscriptionPriceTierEqualization{Id: s.newID("E"), Type: gen.SubscriptionPriceTierEqualizationTypeSubscriptionPriceTierEqualizations}
	prices := &alloc(&out.Attributes).EqualizedPrices
	for _, other := range sortedKeys(fakeTerritories) {
		if other == territory {
			continue
		}
		p := asc.Append(prices)
		p.TerritoryId, p.BasePricePointId = new(other), new(pricePointID(subID, other, base))
		for _, t := range points[1:] {
			*asc.Append(&p.AdditionalPriceTiers) = gen.ProposedSubscriptionPriceTier{MinQuantity: t.minQuantity, SubscriptionPricePointId: pricePointID(subID, other, t.tier)}
		}
	}
	writeJSON(w, http.StatusCreated, gen.SubscriptionPriceTierEqualizationResponse{Data: out, Links: docLinks(r)})
}

// currentPrice returns the tiers of the upfront price in effect in a
// territory, or nil.
func (s *Server) currentPrice(subID, territory string) []tierPoint {
	var current *gen.SubscriptionPrice
	for _, id := range sortedKeys(s.subPricing.prices) {
		p := s.subPricing.prices[id]
		if s.subPricing.priceOwner[id] != subID || p.Relationships.Territory.Data.Id != territory || *p.Attributes.PlanType != gen.SubscriptionPlanTypeUPFRONT {
			continue
		}
		start := p.Attributes.StartDate
		if start != nil && start.After(s.now()) {
			continue
		}
		if current == nil || start != nil && (current.Attributes.StartDate == nil || start.After(current.Attributes.StartDate.Time)) {
			current = p
		}
	}
	if current == nil {
		return nil
	}
	_, _, base, _ := parsePricePoint(current.Relationships.SubscriptionPricePoint.Data.Id)
	points := []tierPoint{{1, base}}
	for _, t := range s.subPricing.tiers[current.Id] {
		_, _, tier, _ := parsePricePoint(t.Relationships.SubscriptionPricePoint.Data.Id)
		points = append(points, tierPoint{*t.Attributes.MinQuantity, tier})
	}
	return points
}

// compareTiers compares two prices at every seat count.
func compareTiers(current, proposed []tierPoint) gen.SubscriptionPriceChangePreviewAttributesChangeResultsChangeType {
	at := func(points []tierPoint, seats int) (tier int) {
		for _, p := range points {
			if p.minQuantity <= seats {
				tier = p.tier
			}
		}
		return tier
	}
	var higher, lower bool
	for _, p := range slices.Concat(current, proposed) {
		was, is := at(current, p.minQuantity), at(proposed, p.minQuantity)
		higher, lower = higher || is > was, lower || is < was
	}
	switch {
	case higher && lower:
		return gen.SubscriptionPriceChangePreviewAttributesChangeResultsChangeTypeMIXEDNOTPRESERVABLE
	case higher:
		return gen.SubscriptionPriceChangePreviewAttributesChangeResultsChangeTypeINCREASEPRESERVABLE
	case lower:
		return gen.SubscriptionPriceChangePreviewAttributesChangeResultsChangeTypeDECREASENOTPRESERVABLE
	}
	return gen.SubscriptionPriceChangePreviewAttributesChangeResultsChangeTypeNOCHANGE
}

func (s *Server) SubscriptionPriceChangePreviewsCreateInstance(w http.ResponseWriter, r *http.Request) {
	var req gen.SubscriptionPriceChangePreviewCreateRequest
	if !decode(w, r, &req) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	subID := req.Data.Relationships.Subscription.Data.Id
	if _, ok := s.subs.subscriptions[subID]; !ok {
		conflict(w, "ENTITY_ERROR.RELATIONSHIP.INVALID", "There is no subscriptions with id '"+subID+"'", "/data/relationships/subscription")
		return
	}
	out := gen.SubscriptionPriceChangePreview{Id: s.newID("V"), Type: gen.SubscriptionPriceChangePreviewTypeSubscriptionPriceChangePreviews}
	results := alloc(&alloc(&out.Attributes).ChangeResults)
	for i, c := range asc.Value(asc.Value(req.Data.Attributes).ProposedChanges) {
		territory, pointID := asc.Value(c.TerritoryId), asc.Value(c.BasePricePointId)
		owner, pointTerritory, base, ok := parsePricePoint(pointID)
		if !ok || owner != subID || pointTerritory != territory {
			conflict(w, "ENTITY_ERROR.ATTRIBUTE.INVALID", "There is no price point '"+pointID+"' of this subscription in "+territory+".", fmt.Sprintf("/data/attributes/proposedChanges/%d", i))
			return
		}
		proposed, ok := checkPriceTiers(w, subID, territory, base, asc.Value(c.AdditionalPriceTiers))
		if !ok {
			return
		}
		// Apple doesn't document the result for a territory without a
		// price; the fake leaves it out.
		current := s.currentPrice(subID, territory)
		if current == nil {
			continue
		}
		e := asc.Push(results)
		e.TerritoryId, e.ChangeType = new(territory), new(compareTiers(current, proposed))
	}
	*results = nonNil(*results)
	writeJSON(w, http.StatusCreated, gen.SubscriptionPriceChangePreviewResponse{Data: out, Links: docLinks(r)})
}
