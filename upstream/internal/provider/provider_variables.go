//go:build !preview

package provider

import (
	"os"

	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// baseURLVariables are the provider settings that fill a templated base URL, one per variable the
// API description declares (a Cloud availability zone). A provider alias per value reaches several.
type baseURLVariables struct {
	AvailabilityZone types.String `tfsdk:"availability_zone"`
}

func baseURLVariableAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"availability_zone": schema.StringAttribute{Optional: true, Description: "The zone, such as us-west-2a. Each zone is separate, so pick the zone the resource is in. Falls back to the BETTERSTACK_AVAILABILITY_ZONE environment variable."},
	}
}

// values are the configured settings, each falling back to its environment variable.
func (v baseURLVariables) values() map[string]string {
	out := map[string]string{}
	if value := v.AvailabilityZone.ValueString(); value != "" {
		out["availability_zone"] = value
	} else if value := os.Getenv("BETTERSTACK_AVAILABILITY_ZONE"); value != "" {
		out["availability_zone"] = value
	}
	return out
}
