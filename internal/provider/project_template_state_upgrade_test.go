package provider

import (
	"context"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// State as provider 0.3.10 wrote it: enum_values is a map.
const projectTemplateStateV0 = `{
  "id": 7, "project_id": 1, "name": "deploy-app", "playbook": "site.yml",
  "inventory_id": 3, "repository_id": 4, "environment_id": 2, "arguments": ["-v"],
  "survey_vars": [
    {"name": "upgrade_runtime", "title": "Upgrade the runtime", "type": "enum", "required": true, "description": null,
     "enum_values": {"true": "true", "false": "false", "maybe": "2"}},
    {"name": "note", "title": "Note", "type": "", "required": false, "description": null, "enum_values": null}
  ],
  "task_params": {"ansible": null, "terraform": null, "arguments": null, "environment": null, "git_branch": null, "message": null}
}`

func TestProjectTemplateUpgradeStateV0SortsEnumValues(t *testing.T) {
	ctx := context.Background()
	upgraders := (&projectTemplateResource{}).UpgradeState(ctx)
	if len(upgraders) != projectTemplateSchemaVersion {
		t.Fatalf("got upgraders for %d versions, want one per prior version (%d)", len(upgraders), projectTemplateSchemaVersion)
	}
	req := resource.UpgradeStateRequest{RawState: &tfprotov6.RawState{JSON: []byte(projectTemplateStateV0)}}
	resp := resource.UpgradeStateResponse{}
	upgraders[0].StateUpgrader(ctx, req, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("upgrade failed: %v", resp.Diagnostics)
	}

	var surveyVars []ProjectTemplateSurveyVarModel
	if diags := resp.State.GetAttribute(ctx, path.Root("survey_vars"), &surveyVars); diags.HasError() {
		t.Fatalf("reading survey_vars: %v", diags)
	}
	want := []ProjectTemplateSurveyVarEnumModel{
		{Name: types.StringValue("false"), Value: types.StringValue("false")},
		{Name: types.StringValue("maybe"), Value: types.StringValue("2")},
		{Name: types.StringValue("true"), Value: types.StringValue("true")},
	}
	if len(surveyVars) != 2 || !reflect.DeepEqual(surveyVars[0].EnumValues, want) {
		t.Fatalf("enum_values = %+v, want %+v", surveyVars, want)
	}
	if surveyVars[1].EnumValues != nil {
		t.Errorf("null enum_values became %+v", surveyVars[1].EnumValues)
	}

	var id types.Int64
	resp.State.GetAttribute(ctx, path.Root("id"), &id)
	var args types.List
	resp.State.GetAttribute(ctx, path.Root("arguments"), &args)
	if id.ValueInt64() != 7 || len(args.Elements()) != 1 {
		t.Errorf("id = %v, arguments = %v: other attributes must carry over", id, args)
	}
}
