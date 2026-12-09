package provider

import (
	"context"
	"terraform-provider-incapdns/internal/generated/resource_managed_domain"
	"terraform-provider-incapdns/internal/models"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestDomainDataIsOneObject(t *testing.T) {
	ctx := context.Background()
	r := &managedDomainsResource{}

	var s resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &s)

	// start from a version 0 state, with "data" as a list
	prior := resource_managed_domain.ManagedDomainResourceSchema(ctx)
	priorType := prior.Type().TerraformType(ctx).(tftypes.Object)
	values := map[string]tftypes.Value{}
	for key, attributeType := range priorType.AttributeTypes {
		values[key] = tftypes.NewValue(attributeType, nil)
	}
	values["domainid"] = tftypes.NewValue(tftypes.Number, 7)

	old := tfsdk.State{Schema: prior, Raw: tftypes.NewValue(priorType, values)}
	upgraded := resource.UpgradeStateResponse{State: tfsdk.State{Schema: s.Schema}}
	r.UpgradeState(ctx)[0].StateUpgrader(ctx, resource.UpgradeStateRequest{State: &old}, &upgraded)

	var model managedDomainsResourceModel
	upgraded.Diagnostics.Append(upgraded.State.Get(ctx, &model)...)
	if upgraded.Diagnostics.HasError() || model.Domainid.ValueInt64() != 7 || !model.Data.IsNull() {
		t.Fatalf("%+v, %v", model, upgraded.Diagnostics)
	}

	diags := saveDomain(ctx, &upgraded.State, model, []models.PrimaryDomainResponse{{Id: 7, Name: "example.com", Type_: "Primary"}})
	diags.Append(upgraded.State.Get(ctx, &model)...)
	if diags.HasError() {
		t.Fatal(diags)
	}
	if got := model.Data.Attributes()["type"]; !got.Equal(types.StringValue("Primary")) {
		t.Errorf("type: %v", got)
	}
}
