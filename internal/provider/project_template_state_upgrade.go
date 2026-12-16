package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var _ resource.ResourceWithUpgradeState = &projectTemplateResource{}

// projectTemplateSchemaVersion 1: survey_vars[].enum_values became a list of {name, value} objects (it was a map).
const projectTemplateSchemaVersion = 1

func (r *projectTemplateResource) UpgradeState(_ context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0: {StateUpgrader: upgradeProjectTemplateStateV0},
	}
}

func upgradeProjectTemplateStateV0(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
	if req.RawState == nil || req.RawState.JSON == nil {
		resp.Diagnostics.AddError("Unable to Upgrade Resource State", "The version 0 state of semaphoreui_project_template has no JSON.")
		return
	}
	upgraded, err := projectTemplateStateJSONV0ToV1(req.RawState.JSON)
	if err != nil {
		resp.Diagnostics.AddError("Unable to Upgrade Resource State", err.Error())
		return
	}

	s := projectTemplateResourceSchema(ctx)
	// Attributes that are no longer in the schema are skipped.
	raw := tfprotov6.RawState{JSON: upgraded}
	value, err := raw.UnmarshalWithOpts(s.Type().TerraformType(ctx), tfprotov6.UnmarshalOpts{
		ValueFromJSONOpts: tftypes.ValueFromJSONOpts{IgnoreUndefinedAttributes: true},
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to Upgrade Resource State", err.Error())
		return
	}
	resp.State = tfsdk.State{Schema: s, Raw: value}
}

// projectTemplateStateJSONV0ToV1 turns every map-valued survey_vars[].enum_values into a list sorted by name, the
// order version 0 wrote the options in.
func projectTemplateStateJSONV0ToV1(in []byte) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(in))
	dec.UseNumber()
	var state map[string]any
	if err := dec.Decode(&state); err != nil {
		return nil, fmt.Errorf("decoding version 0 state: %w", err)
	}
	surveyVars, _ := state["survey_vars"].([]any)
	for i, sv := range surveyVars {
		svMap, ok := sv.(map[string]any)
		if !ok {
			continue
		}
		enum, ok := svMap["enum_values"].(map[string]any)
		if !ok {
			continue
		}
		names := make([]string, 0, len(enum))
		for name := range enum {
			names = append(names, name)
		}
		sort.Strings(names)
		list := make([]any, 0, len(names))
		for _, name := range names {
			list = append(list, map[string]any{"name": name, "value": enum[name]})
		}
		svMap["enum_values"] = list
		surveyVars[i] = svMap
	}
	return json.Marshal(state)
}
