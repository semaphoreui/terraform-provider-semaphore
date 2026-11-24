package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	schemaD "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	schemaR "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	superschema "github.com/orange-cloudavenue/terraform-plugin-framework-superschema"

	"terraform-provider-semaphoreui/semaphoreui/models"
)

type ProjectTemplateTaskParamsModel struct {
	Ansible   *ProjectTemplateAnsibleParamsModel   `tfsdk:"ansible"`
	Terraform *ProjectTemplateTerraformParamsModel `tfsdk:"terraform"`
}

type ProjectTemplateAnsibleParamsModel struct {
	Limit                          types.List `tfsdk:"limit"`
	Tags                           types.List `tfsdk:"tags"`
	SkipTags                       types.List `tfsdk:"skip_tags"`
	SkipGalaxyInstall              types.Bool `tfsdk:"skip_galaxy_install"`
	AllowDebug                     types.Bool `tfsdk:"allow_debug"`
	AllowOverrideInventory         types.Bool `tfsdk:"allow_override_inventory"`
	AllowOverrideLimit             types.Bool `tfsdk:"allow_override_limit"`
	AllowOverrideTags              types.Bool `tfsdk:"allow_override_tags"`
	AllowOverrideSkipTags          types.Bool `tfsdk:"allow_override_skip_tags"`
	AllowOverrideSkipGalaxyInstall types.Bool `tfsdk:"allow_override_skip_galaxy_install"`
}

type ProjectTemplateTerraformParamsModel struct {
	AutoApprove      types.Bool   `tfsdk:"auto_approve"`
	AllowAutoApprove types.Bool   `tfsdk:"allow_auto_approve"`
	AllowDestroy     types.Bool   `tfsdk:"allow_destroy"`
	OverrideBackend  types.Bool   `tfsdk:"override_backend"`
	BackendFilename  types.String `tfsdk:"backend_filename"`
}

var projectTemplateAnsibleListParams = []string{"limit", "tags", "skip_tags"}

var projectTemplateAnsibleBoolParams = []string{
	"skip_galaxy_install",
	"allow_debug",
	"allow_override_inventory",
	"allow_override_limit",
	"allow_override_tags",
	"allow_override_skip_tags",
	"allow_override_skip_galaxy_install",
}

var projectTemplateTerraformBoolParams = []string{"auto_approve", "allow_auto_approve", "allow_destroy", "override_backend"}

var ProjectTemplateAnsibleParamsType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"limit":                              types.ListType{ElemType: types.StringType},
	"tags":                               types.ListType{ElemType: types.StringType},
	"skip_tags":                          types.ListType{ElemType: types.StringType},
	"skip_galaxy_install":                types.BoolType,
	"allow_debug":                        types.BoolType,
	"allow_override_inventory":           types.BoolType,
	"allow_override_limit":               types.BoolType,
	"allow_override_tags":                types.BoolType,
	"allow_override_skip_tags":           types.BoolType,
	"allow_override_skip_galaxy_install": types.BoolType,
}}

var ProjectTemplateTerraformParamsType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"auto_approve":       types.BoolType,
	"allow_auto_approve": types.BoolType,
	"allow_destroy":      types.BoolType,
	"override_backend":   types.BoolType,
	"backend_filename":   types.StringType,
}}

var ProjectTemplateTaskParamsType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"ansible":   ProjectTemplateAnsibleParamsType,
	"terraform": ProjectTemplateTerraformParamsType,
}}

func templateParamBool(description string) superschema.BoolAttribute {
	return superschema.BoolAttribute{
		Common: &schemaR.BoolAttribute{
			MarkdownDescription: description,
		},
		Resource: &schemaR.BoolAttribute{
			Optional: true,
			Computed: true,
			Default:  booldefault.StaticBool(false),
		},
		DataSource: &schemaD.BoolAttribute{
			Computed: true,
		},
	}
}

func templateParamStringList(description string) superschema.ListAttribute {
	return superschema.ListAttribute{
		Common: &schemaR.ListAttribute{
			MarkdownDescription: description,
			ElementType:         types.StringType,
		},
		Resource: &schemaR.ListAttribute{
			Optional: true,
		},
		DataSource: &schemaD.ListAttribute{
			Computed: true,
		},
	}
}

func ProjectTemplateTaskParamsAttribute() superschema.Attribute {
	return superschema.SingleNestedAttribute{
		Common: &schemaR.SingleNestedAttribute{
			MarkdownDescription: "App-specific template options. Left unset, the options stored in SemaphoreUI are kept; set it to `{}` to clear them.",
		},
		Resource: &schemaR.SingleNestedAttribute{
			Optional: true,
			Computed: true,
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier.UseStateForUnknown(),
			},
		},
		DataSource: &schemaD.SingleNestedAttribute{
			Computed: true,
		},
		Attributes: map[string]superschema.Attribute{
			"ansible": superschema.SingleNestedAttribute{
				Common: &schemaR.SingleNestedAttribute{
					MarkdownDescription: "Options for templates whose `app` is `ansible`.",
				},
				Resource: &schemaR.SingleNestedAttribute{
					Optional: true,
				},
				DataSource: &schemaD.SingleNestedAttribute{
					Computed: true,
				},
				Attributes: map[string]superschema.Attribute{
					"limit":                              templateParamStringList("Hosts to limit the run to (`--limit`)."),
					"tags":                               templateParamStringList("Tags to run (`--tags`)."),
					"skip_tags":                          templateParamStringList("Tags to skip (`--skip-tags`)."),
					"skip_galaxy_install":                templateParamBool("Skip installing Galaxy roles and collections before the run."),
					"allow_debug":                        templateParamBool("Allow enabling debug output when starting a task."),
					"allow_override_inventory":           templateParamBool("Allow choosing another inventory when starting a task."),
					"allow_override_limit":               templateParamBool("Allow overriding `limit` when starting a task."),
					"allow_override_tags":                templateParamBool("Allow overriding `tags` when starting a task."),
					"allow_override_skip_tags":           templateParamBool("Allow overriding `skip_tags` when starting a task."),
					"allow_override_skip_galaxy_install": templateParamBool("Allow overriding `skip_galaxy_install` when starting a task."),
				},
			},
			"terraform": superschema.SingleNestedAttribute{
				Common: &schemaR.SingleNestedAttribute{
					MarkdownDescription: "Options for templates whose `app` is `terraform` or `tofu`.",
				},
				Resource: &schemaR.SingleNestedAttribute{
					Optional: true,
				},
				DataSource: &schemaD.SingleNestedAttribute{
					Computed: true,
				},
				Attributes: map[string]superschema.Attribute{
					"auto_approve":       templateParamBool("Apply without waiting for plan approval."),
					"allow_auto_approve": templateParamBool("Allow enabling auto approve when starting a task."),
					"allow_destroy":      templateParamBool("Allow running destroy tasks."),
					"override_backend":   templateParamBool("Override the backend configuration when SemaphoreUI's internal backend is used."),
					"backend_filename": superschema.StringAttribute{
						Common: &schemaR.StringAttribute{
							MarkdownDescription: "File name of the backend override written when `override_backend` is set.",
						},
						Resource: &schemaR.StringAttribute{
							Optional: true,
						},
						DataSource: &schemaD.StringAttribute{
							Computed: true,
						},
					},
				},
			},
		},
	}
}

// convertProjectTemplateTaskParamsToRequest returns nil when task_params is
// null or unknown, so the template is sent without task_params.
func convertProjectTemplateTaskParamsToRequest(ctx context.Context, value types.Object) models.TemplateTaskParams {
	var model ProjectTemplateTaskParamsModel
	if value.IsNull() || value.IsUnknown() || value.As(ctx, &model, basetypes.ObjectAsOptions{}).HasError() {
		return nil
	}

	params := models.TemplateTaskParams{}
	if a := model.Ansible; a != nil {
		for name, list := range map[string]types.List{"limit": a.Limit, "tags": a.Tags, "skip_tags": a.SkipTags} {
			if !list.IsNull() && !list.IsUnknown() {
				params[name] = stringListToSlice(ctx, list)
			}
		}
		params["skip_galaxy_install"] = a.SkipGalaxyInstall.ValueBool()
		params["allow_debug"] = a.AllowDebug.ValueBool()
		params["allow_override_inventory"] = a.AllowOverrideInventory.ValueBool()
		params["allow_override_limit"] = a.AllowOverrideLimit.ValueBool()
		params["allow_override_tags"] = a.AllowOverrideTags.ValueBool()
		params["allow_override_skip_tags"] = a.AllowOverrideSkipTags.ValueBool()
		params["allow_override_skip_galaxy_install"] = a.AllowOverrideSkipGalaxyInstall.ValueBool()
	}
	if t := model.Terraform; t != nil {
		params["auto_approve"] = t.AutoApprove.ValueBool()
		params["allow_auto_approve"] = t.AllowAutoApprove.ValueBool()
		params["allow_destroy"] = t.AllowDestroy.ValueBool()
		params["override_backend"] = t.OverrideBackend.ValueBool()
		if !t.BackendFilename.IsNull() && !t.BackendFilename.IsUnknown() {
			params["backend_filename"] = t.BackendFilename.ValueString()
		}
	}
	return params
}

// convertProjectTemplateTaskParamsFromResponse returns prev when SemaphoreUI
// holds no options and prev is the empty object `{}`, which reads back that way.
func convertProjectTemplateTaskParamsFromResponse(params models.TemplateTaskParams, prev types.Object) types.Object {
	if len(params) == 0 {
		if !prev.IsNull() && !prev.IsUnknown() && prev.Attributes()["ansible"].IsNull() && prev.Attributes()["terraform"].IsNull() {
			return prev
		}
		return types.ObjectNull(ProjectTemplateTaskParamsType.AttrTypes)
	}

	ansible := types.ObjectNull(ProjectTemplateAnsibleParamsType.AttrTypes)
	if hasAnyKey(params, projectTemplateAnsibleListParams, projectTemplateAnsibleBoolParams) {
		attrs := map[string]attr.Value{}
		for _, name := range projectTemplateAnsibleListParams {
			attrs[name] = templateParamList(params[name])
		}
		for _, name := range projectTemplateAnsibleBoolParams {
			attrs[name] = templateParamBoolValue(params[name])
		}
		ansible = types.ObjectValueMust(ProjectTemplateAnsibleParamsType.AttrTypes, attrs)
	}

	terraform := types.ObjectNull(ProjectTemplateTerraformParamsType.AttrTypes)
	if hasAnyKey(params, projectTemplateTerraformBoolParams, []string{"backend_filename"}) {
		attrs := map[string]attr.Value{"backend_filename": types.StringNull()}
		for _, name := range projectTemplateTerraformBoolParams {
			attrs[name] = templateParamBoolValue(params[name])
		}
		if s, ok := params["backend_filename"].(string); ok && s != "" {
			attrs["backend_filename"] = types.StringValue(s)
		}
		terraform = types.ObjectValueMust(ProjectTemplateTerraformParamsType.AttrTypes, attrs)
	}

	return types.ObjectValueMust(ProjectTemplateTaskParamsType.AttrTypes, map[string]attr.Value{
		"ansible":   ansible,
		"terraform": terraform,
	})
}

func hasAnyKey(params models.TemplateTaskParams, names ...[]string) bool {
	for _, group := range names {
		for _, name := range group {
			if _, ok := params[name]; ok {
				return true
			}
		}
	}
	return false
}

func templateParamBoolValue(v any) types.Bool {
	b, _ := v.(bool)
	return types.BoolValue(b)
}

// templateParamList reads an absent or null list as null and `[]` as an empty
// list, so either form round-trips unchanged.
func templateParamList(v any) types.List {
	items, ok := v.([]any)
	if !ok {
		return types.ListNull(types.StringType)
	}
	values := make([]attr.Value, 0, len(items))
	for _, item := range items {
		values = append(values, types.StringValue(fmt.Sprint(item)))
	}
	return types.ListValueMust(types.StringType, values)
}
