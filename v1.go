// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package stigg

import (
	"github.com/stiggio/stigg-go/option"
)

// V1Service contains methods and other services that help with interacting with
// the stigg API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewV1Service] method instead.
type V1Service struct {
	Options []option.RequestOption
	// Operations related to plans
	Plans         V1PlanService
	Customers     V1CustomerService
	Subscriptions V1SubscriptionService
	// Operations related to coupons
	Coupons V1CouponService
	// Operations related to usage & metering
	Events  V1EventService
	Credits V1CreditService
	// Operations related to features
	Features V1FeatureService
	// Operations related to addons
	Addons V1AddonService
	// Operations related to usage & metering
	Usage V1UsageService
	// Operations related to products
	Products    V1ProductService
	Contracts   V1ContractService
	EntityTypes V1EntityTypeService
}

// NewV1Service generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewV1Service(opts ...option.RequestOption) (r V1Service) {
	r = V1Service{}
	r.Options = opts
	r.Plans = NewV1PlanService(opts...)
	r.Customers = NewV1CustomerService(opts...)
	r.Subscriptions = NewV1SubscriptionService(opts...)
	r.Coupons = NewV1CouponService(opts...)
	r.Events = NewV1EventService(opts...)
	r.Credits = NewV1CreditService(opts...)
	r.Features = NewV1FeatureService(opts...)
	r.Addons = NewV1AddonService(opts...)
	r.Usage = NewV1UsageService(opts...)
	r.Products = NewV1ProductService(opts...)
	r.Contracts = NewV1ContractService(opts...)
	r.EntityTypes = NewV1EntityTypeService(opts...)
	return
}
