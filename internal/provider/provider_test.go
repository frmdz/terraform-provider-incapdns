package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestConfigure(t *testing.T) {
	ctx := context.Background()

	var schema provider.SchemaResponse
	New("test")().Schema(ctx, provider.SchemaRequest{}, &schema)
	objectType := schema.Schema.Type().TerraformType(ctx)

	null := tftypes.NewValue(tftypes.String, nil)
	text := func(s string) tftypes.Value { return tftypes.NewValue(tftypes.String, s) }

	tests := []struct {
		name    string
		baseURL tftypes.Value
		valid   bool
	}{
		{"default", null, true},
		{"local", text("http://127.0.0.1:1/dns/"), true},
		{"without scheme", text("api.imperva.com/dns/"), false},
		{"empty", text(""), false},
		{"unknown", tftypes.NewValue(tftypes.String, tftypes.UnknownValue), false},
	}

	for _, test := range tests {
		config := tfsdk.Config{Schema: schema.Schema, Raw: tftypes.NewValue(objectType, map[string]tftypes.Value{
			"api_id": text("id"), "api_key": text("key"), "base_url": test.baseURL,
		})}

		var resp provider.ConfigureResponse
		New("test")().Configure(ctx, provider.ConfigureRequest{Config: config}, &resp)

		if resp.Diagnostics.HasError() == test.valid {
			t.Errorf("%s: %v", test.name, resp.Diagnostics)
		}
		if (resp.ResourceData != nil) != test.valid {
			t.Errorf("%s: client %v", test.name, resp.ResourceData)
		}
	}
}
