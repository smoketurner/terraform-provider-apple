package provider

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/smoketurner/terraform-provider-apple/internal/asc"
	"github.com/smoketurner/terraform-provider-apple/internal/asc/asctest"
	"github.com/smoketurner/terraform-provider-apple/internal/asc/gen"
)

func bundleIDConfig(identifier, name, extra string) string {
	return `
resource "apple_bundle_id" "test" {
  identifier = "` + identifier + `"
  name       = "` + name + `"
  platform   = "IOS"
` + extra + `
}
`
}

func TestAccBundleID(t *testing.T) {
	env := newTestEnv(t)
	var id string
	env.run(resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: `
resource "apple_bundle_id" "test" {
  identifier = "com.example.app"
  name       = "App"
  platform   = "ANDROID"
}`,
				ExpectError: regexp.MustCompile(`Attribute platform value must be one of`),
			},
			{
				Config: bundleIDConfig("com.example.app", "App", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					captureAttr("apple_bundle_id.test", "id", &id),
					resource.TestCheckResourceAttr("apple_bundle_id.test", "seed_id", asctest.SeedID),
					resource.TestCheckResourceAttr("apple_bundle_id.test", "platform", "IOS"),
				),
			},
			{
				ResourceName:      "apple_bundle_id.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Import by bundle identifier.
				ResourceName:      "apple_bundle_id.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: attrIDFunc("apple_bundle_id.test", "identifier"),
			},
			{
				ResourceName:  "apple_bundle_id.test",
				ImportState:   true,
				ImportStateId: "com.example.missing",
				ExpectError:   regexp.MustCompile(`No resource has the ID or bundle identifier "com.example.missing"`),
			},
			{
				// The name changes in place.
				Config: bundleIDConfig("com.example.app", "Renamed", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("apple_bundle_id.test", plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPtr("apple_bundle_id.test", "id", &id),
					resource.TestCheckResourceAttr("apple_bundle_id.test", "name", "Renamed"),
				),
			},
			{
				// A rename outside Terraform is reverted.
				PreConfig: env.outside(func(ctx context.Context, c *asc.Client) error {
					var body gen.BundleIdUpdateRequest
					body.Data.Type, body.Data.Id = gen.BundleIdUpdateRequestDataTypeBundleIds, id
					asc.Alloc(&body.Data.Attributes).Name = new("Changed")
					out, err := c.BundleIdsUpdateInstanceWithResponse(ctx, id, body)
					return asc.Err(out, err)
				}),
				Config: bundleIDConfig("com.example.app", "Renamed", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("apple_bundle_id.test", plancheck.ResourceActionUpdate)},
				},
			},
			{
				// The identifier and platform force replacement.
				Config: bundleIDConfig("com.example.other", "Renamed", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("apple_bundle_id.test", plancheck.ResourceActionDestroyBeforeCreate)},
				},
			},
			{
				// A bundle ID deleted outside Terraform is created again.
				PreConfig: env.outside(func(ctx context.Context, c *asc.Client) error {
					b, err := bundleIDByIdentifier(ctx, c, "com.example.other")
					if err != nil {
						return err
					}
					out, err := c.BundleIdsDeleteInstanceWithResponse(ctx, b.Id)
					return asc.Err(out, err)
				}),
				Config: bundleIDConfig("com.example.other", "Renamed", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("apple_bundle_id.test", plancheck.ResourceActionCreate)},
				},
			},
		},
	})
}

func bundleIDPlatformConfig(name, platform string) string {
	return `
resource "apple_bundle_id" "test" {
  identifier = "com.example.mac"
  name       = "` + name + `"
  platform   = "` + platform + `"
}
`
}

func bundleIDAction(a plancheck.ResourceActionType) resource.ConfigPlanChecks {
	return resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("apple_bundle_id.test", a)}}
}

// App Store Connect registers a MAC_OS bundle ID as UNIVERSAL. The configured
// platform stays in state, and the difference never replaces the bundle ID.
func TestAccBundleIDUniversalPlatform(t *testing.T) {
	env := newTestEnv(t)
	env.run(resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: bundleIDPlatformConfig("Mac", "MAC_OS"),
				Check:  resource.TestCheckResourceAttr("apple_bundle_id.test", "platform", "MAC_OS"),
			},
			{
				Config:           bundleIDPlatformConfig("Mac", "MAC_OS"),
				ConfigPlanChecks: bundleIDAction(plancheck.ResourceActionNoop),
			},
			{
				Config:           bundleIDPlatformConfig("Renamed", "MAC_OS"),
				ConfigPlanChecks: bundleIDAction(plancheck.ResourceActionUpdate),
				Check:            resource.TestCheckResourceAttr("apple_bundle_id.test", "platform", "MAC_OS"),
			},
			{
				// Any other platform change still replaces it.
				Config:           bundleIDPlatformConfig("Renamed", "IOS"),
				ConfigPlanChecks: bundleIDAction(plancheck.ResourceActionDestroyBeforeCreate),
			},
		},
	})
}

// An import has no configured platform to keep, so UNIVERSAL lands in state.
// Applying a MAC_OS configuration then updates the bundle ID in place.
func TestAccBundleIDImportUniversalPlatform(t *testing.T) {
	env := newTestEnv(t)
	env.run(resource.TestCase{
		Steps: []resource.TestStep{
			{
				PreConfig: env.outside(func(ctx context.Context, c *asc.Client) error {
					var body gen.BundleIdCreateRequest
					body.Data.Type = gen.BundleIdCreateRequestDataTypeBundleIds
					a := &body.Data.Attributes
					a.Identifier, a.Name, a.Platform = "com.example.mac", "Mac", gen.BundleIdPlatformMACOS
					out, err := c.BundleIdsCreateInstanceWithResponse(ctx, body)
					return asc.Err(out, err)
				}),
				Config:             bundleIDPlatformConfig("Mac", "MAC_OS"),
				ResourceName:       "apple_bundle_id.test",
				ImportState:        true,
				ImportStateId:      "com.example.mac",
				ImportStatePersist: true,
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if got := states[0].Attributes["platform"]; got != "UNIVERSAL" {
						return fmt.Errorf("imported platform = %q, want UNIVERSAL", got)
					}
					return nil
				},
			},
			{
				Config:           bundleIDPlatformConfig("Mac", "MAC_OS"),
				ConfigPlanChecks: bundleIDAction(plancheck.ResourceActionUpdate),
				Check:            resource.TestCheckResourceAttr("apple_bundle_id.test", "platform", "MAC_OS"),
			},
		},
	})
}

func TestAccBundleIDSeedAndConflict(t *testing.T) {
	env := newTestEnv(t)
	env.run(resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: bundleIDConfig("com.example.app", "App", `seed_id = "ZZZZZ99999"`),
				Check:  resource.TestCheckResourceAttr("apple_bundle_id.test", "seed_id", "ZZZZZ99999"),
			},
			{
				Config: bundleIDConfig("com.example.app", "App", `seed_id = "ZZZZZ99999"`) + `
resource "apple_bundle_id" "dup" {
  identifier = "com.example.app"
  name       = "Duplicate"
  platform   = "IOS"
}`,
				ExpectError: regexp.MustCompile(`(?s)Unable to create bundle ID: POST /v1/bundleIds: HTTP 409.*is not\s+available`),
			},
		},
	})
}
