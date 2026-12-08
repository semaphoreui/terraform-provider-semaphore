package provider

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type secretFixture struct {
	typ, name string
	id        types.Int64
}

// planSecretIDs runs the modifier on every planned secret, as the framework
// does during plan, starting from a plan where all ids are unknown.
func planSecretIDs(t *testing.T, prior []secretFixture, planned []secretFixture) []types.Int64 {
	t.Helper()
	ctx := context.Background()
	schema := ProjectEnvironmentSchema().GetResource(ctx)
	elemType := schema.GetAttributes()["secrets"].GetType().(types.ListType).ElemType

	toList := func(secrets []secretFixture) types.List {
		models := make([]ProjectEnvironmentSecretModel, len(secrets))
		for i, s := range secrets {
			models[i] = ProjectEnvironmentSecretModel{
				ID: s.id, Type: types.StringValue(s.typ), Name: types.StringValue(s.name),
				Value: types.StringValue("v"), ValueWo: types.StringNull(), ValueWoVersion: types.Int64Null(),
			}
		}
		list, diags := types.ListValueFrom(ctx, elemType, models)
		if diags.HasError() {
			t.Fatal(diags)
		}
		return list
	}
	env := func(secrets types.List) ProjectEnvironmentModel {
		return ProjectEnvironmentModel{
			ID: types.Int64Value(1), ProjectID: types.Int64Value(1), Name: types.StringValue("env"),
			Secrets: secrets,
		}
	}

	state := tfsdk.State{Schema: schema}
	if diags := state.Set(ctx, env(toList(prior))); diags.HasError() {
		t.Fatal(diags)
	}
	unknownIDs := make([]secretFixture, len(planned))
	for i, s := range planned {
		unknownIDs[i] = secretFixture{typ: s.typ, name: s.name, id: types.Int64Unknown()}
	}
	plan := tfsdk.Plan{Schema: schema}
	if diags := plan.Set(ctx, env(toList(unknownIDs))); diags.HasError() {
		t.Fatal(diags)
	}

	ids := make([]types.Int64, len(planned))
	for i := range planned {
		p := path.Root("secrets").AtListIndex(i).AtName("id")
		req := planmodifier.Int64Request{
			Path: p, State: state, Plan: plan,
			StateValue: types.Int64Null(), PlanValue: types.Int64Unknown(), ConfigValue: types.Int64Null(),
		}
		if i < len(prior) {
			req.StateValue = prior[i].id
		}
		resp := &planmodifier.Int64Response{PlanValue: req.PlanValue}
		secretIDFromStateByName{}.PlanModifyInt64(ctx, req, resp)
		if resp.Diagnostics.HasError() {
			t.Fatal(resp.Diagnostics)
		}
		ids[i] = resp.PlanValue
	}
	return ids
}

func assertPlannedIDs(t *testing.T, got []types.Int64, want ...attr.Value) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d ids, want %d", len(got), len(want))
	}
	for i := range want {
		if !got[i].Equal(want[i]) {
			t.Errorf("secrets[%d].id = %s, want %s", i, got[i], want[i])
		}
	}
}

// A new secret must plan an unknown id: planning the state's null at its index
// made Terraform reject the id returned by apply as an inconsistent result.
func TestSecretIDPlan_appendedSecretIsUnknown(t *testing.T) {
	ids := planSecretIDs(t,
		[]secretFixture{{"var", "A", types.Int64Value(10)}},
		[]secretFixture{{"var", "A", types.Int64Null()}, {"env", "B", types.Int64Null()}},
	)
	assertPlannedIDs(t, ids, types.Int64Value(10), types.Int64Unknown())
}

// Inserting before existing secrets must not hand their ids to the new one, or
// apply updates the wrong secret on the server.
func TestSecretIDPlan_insertedSecretKeepsOthersIDs(t *testing.T) {
	ids := planSecretIDs(t,
		[]secretFixture{{"var", "A", types.Int64Value(10)}, {"env", "C", types.Int64Value(30)}},
		[]secretFixture{{"var", "A", types.Int64Null()}, {"var", "B", types.Int64Null()}, {"env", "C", types.Int64Null()}},
	)
	assertPlannedIDs(t, ids, types.Int64Value(10), types.Int64Unknown(), types.Int64Value(30))
}

func TestSecretIDPlan_reorderedSecretsFollowName(t *testing.T) {
	ids := planSecretIDs(t,
		[]secretFixture{{"var", "A", types.Int64Value(10)}, {"var", "B", types.Int64Value(20)}},
		[]secretFixture{{"var", "B", types.Int64Null()}, {"var", "A", types.Int64Null()}},
	)
	assertPlannedIDs(t, ids, types.Int64Value(20), types.Int64Value(10))
}

// The id is matched on name and type together: a var and an env may share a name.
func TestSecretIDPlan_typeIsPartOfTheKey(t *testing.T) {
	ids := planSecretIDs(t,
		[]secretFixture{{"var", "A", types.Int64Value(10)}},
		[]secretFixture{{"env", "A", types.Int64Null()}, {"var", "A", types.Int64Null()}},
	)
	assertPlannedIDs(t, ids, types.Int64Unknown(), types.Int64Value(10))
}

func TestSecretIDPlan_duplicateKeysUseEachIDOnce(t *testing.T) {
	ids := planSecretIDs(t,
		[]secretFixture{{"var", "A", types.Int64Value(10)}, {"var", "A", types.Int64Value(11)}},
		[]secretFixture{{"var", "A", types.Int64Null()}, {"var", "A", types.Int64Null()}, {"var", "A", types.Int64Null()}},
	)
	assertPlannedIDs(t, ids, types.Int64Value(10), types.Int64Value(11), types.Int64Unknown())
}

// A renamed secret has no prior match, so it is created and the old one deleted.
func TestSecretIDPlan_renamedSecretIsUnknown(t *testing.T) {
	ids := planSecretIDs(t,
		[]secretFixture{{"var", "A", types.Int64Value(10)}},
		[]secretFixture{{"var", "A2", types.Int64Null()}},
	)
	assertPlannedIDs(t, ids, types.Int64Unknown())
}

func TestSecretIDPlan_newResourceLeavesIDUnknown(t *testing.T) {
	ctx := context.Background()
	schema := ProjectEnvironmentSchema().GetResource(ctx)
	req := planmodifier.Int64Request{
		Path:  path.Root("secrets").AtListIndex(0).AtName("id"),
		State: tfsdk.State{Schema: schema, Raw: tftypes.NewValue(schema.Type().TerraformType(ctx), nil)}, Plan: tfsdk.Plan{Schema: schema},
		PlanValue: types.Int64Unknown(), ConfigValue: types.Int64Null(),
	}
	resp := &planmodifier.Int64Response{PlanValue: req.PlanValue}
	secretIDFromStateByName{}.PlanModifyInt64(ctx, req, resp)
	if !resp.PlanValue.IsUnknown() || resp.Diagnostics.HasError() {
		t.Fatalf("got %s %v, want unknown", resp.PlanValue, resp.Diagnostics)
	}
}

func secretModel(typ, name string, id types.Int64) ProjectEnvironmentSecretModel {
	return ProjectEnvironmentSecretModel{
		ID: id, Type: types.StringValue(typ), Name: types.StringValue(name),
		Value: types.StringNull(), ValueWo: types.StringNull(), ValueWoVersion: types.Int64Null(),
	}
}

func secretList(t *testing.T, secrets ...ProjectEnvironmentSecretModel) types.List {
	t.Helper()
	ctx := context.Background()
	elemType := ProjectEnvironmentSchema().GetResource(ctx).GetAttributes()["secrets"].GetType().(types.ListType).ElemType
	list, diags := types.ListValueFrom(ctx, elemType, secrets)
	if diags.HasError() {
		t.Fatal(diags)
	}
	return list
}

func secretNames(secrets []ProjectEnvironmentSecretModel) []string {
	names := make([]string, len(secrets))
	for i, s := range secrets {
		names[i] = s.Type.ValueString() + ":" + s.Name.ValueString()
	}
	return names
}

// The API returns secrets sorted by id, so a secret created after others comes
// back last; state must keep the planned order or apply reports an inconsistent result.
func TestOrderSecretsLikePrevious_followsPlannedOrder(t *testing.T) {
	fromAPI := []ProjectEnvironmentSecretModel{
		secretModel("var", "A", types.Int64Value(10)),
		secretModel("env", "C", types.Int64Value(30)),
		secretModel("var", "B", types.Int64Value(40)),
	}
	planned := secretList(t,
		secretModel("var", "A", types.Int64Value(10)),
		secretModel("var", "B", types.Int64Unknown()),
		secretModel("env", "C", types.Int64Value(30)),
	)
	got := secretNames(orderSecretsLikePrevious(context.Background(), fromAPI, planned))
	want := []string{"var:A", "var:B", "env:C"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestOrderSecretsLikePrevious_unmatchedSecretsGoLastByID(t *testing.T) {
	fromAPI := []ProjectEnvironmentSecretModel{
		secretModel("var", "X", types.Int64Value(5)),
		secretModel("var", "A", types.Int64Value(10)),
		secretModel("var", "Y", types.Int64Value(50)),
	}
	previous := secretList(t,
		secretModel("var", "GONE", types.Int64Value(1)),
		secretModel("var", "A", types.Int64Value(10)),
	)
	got := secretNames(orderSecretsLikePrevious(context.Background(), fromAPI, previous))
	want := []string{"var:A", "var:X", "var:Y"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestOrderSecretsLikePrevious_nullPreviousKeepsAPIOrder(t *testing.T) {
	fromAPI := []ProjectEnvironmentSecretModel{
		secretModel("var", "B", types.Int64Value(1)),
		secretModel("var", "A", types.Int64Value(2)),
	}
	got := secretNames(orderSecretsLikePrevious(context.Background(), fromAPI, types.ListNull(secretList(t).ElementType(context.Background()))))
	want := []string{"var:B", "var:A"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
