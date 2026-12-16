package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// secretIDFromStateByName plans a secret's id from the prior-state secret with
// the same name and type, so ids follow secrets rather than list positions.
type secretIDFromStateByName struct{}

func (m secretIDFromStateByName) Description(_ context.Context) string {
	return "Uses the id of the prior-state secret with the same name and type; unknown for a new secret."
}

func (m secretIDFromStateByName) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m secretIDFromStateByName) PlanModifyInt64(ctx context.Context, req planmodifier.Int64Request, resp *planmodifier.Int64Response) {
	if req.State.Raw.IsNull() || !req.PlanValue.IsUnknown() || req.ConfigValue.IsUnknown() {
		return
	}
	steps := req.Path.ParentPath().Steps()
	if len(steps) == 0 {
		return
	}
	index, ok := steps[len(steps)-1].(path.PathStepElementKeyInt)
	if !ok {
		return
	}

	planned, ok := environmentSecrets(ctx, req.Plan.GetAttribute, resp)
	if !ok || int(index) >= len(planned) {
		return
	}
	prior, ok := environmentSecrets(ctx, req.State.GetAttribute, resp)
	if !ok {
		return
	}

	self := planned[index]
	if self.Name.IsUnknown() || self.Type.IsUnknown() {
		return
	}
	// Secrets sharing a name and type are paired in list order, so each prior id is used once.
	occurrence := 0
	for _, s := range planned[:index] {
		if sameSecretKey(s, self) {
			occurrence++
		}
	}
	for _, s := range prior {
		if !sameSecretKey(s, self) {
			continue
		}
		if occurrence == 0 {
			resp.PlanValue = s.ID
			return
		}
		occurrence--
	}
}

func sameSecretKey(a, b ProjectEnvironmentSecretModel) bool {
	return a.Name.Equal(b.Name) && a.Type.Equal(b.Type)
}

func environmentSecrets(
	ctx context.Context,
	get func(context.Context, path.Path, interface{}) diag.Diagnostics,
	resp *planmodifier.Int64Response,
) ([]ProjectEnvironmentSecretModel, bool) {
	var list types.List
	resp.Diagnostics.Append(get(ctx, path.Root("secrets"), &list)...)
	if resp.Diagnostics.HasError() || list.IsNull() || list.IsUnknown() {
		return nil, false
	}
	var secrets []ProjectEnvironmentSecretModel
	resp.Diagnostics.Append(list.ElementsAs(ctx, &secrets, false)...)
	return secrets, !resp.Diagnostics.HasError()
}
