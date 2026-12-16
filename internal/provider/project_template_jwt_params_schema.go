package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	schemaD "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	schemaR "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	superschema "github.com/orange-cloudavenue/terraform-plugin-framework-superschema"

	"terraform-provider-semaphoreui/semaphoreui/models"
)

type ProjectTemplateJWTParamsModel struct {
	Enabled  types.Bool   `tfsdk:"enabled"`
	Audience types.List   `tfsdk:"audience"`
	TTL      types.String `tfsdk:"ttl"`
}

var ProjectTemplateJWTParamsType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"enabled":  types.BoolType,
	"audience": types.ListType{ElemType: types.StringType},
	"ttl":      types.StringType,
}}

func ProjectTemplateJWTParamsAttribute() superschema.Attribute {
	return superschema.SingleNestedAttribute{
		Common: &schemaR.SingleNestedAttribute{
			MarkdownDescription: "Settings for the OIDC JSON Web Token SemaphoreUI can issue to this template's tasks.",
		},
		Resource: &schemaR.SingleNestedAttribute{
			Optional: true,
		},
		DataSource: &schemaD.SingleNestedAttribute{
			Computed: true,
		},
		Attributes: map[string]superschema.Attribute{
			"enabled": superschema.BoolAttribute{
				Common: &schemaR.BoolAttribute{
					MarkdownDescription: "Issue a token to each task.",
				},
				Resource: &schemaR.BoolAttribute{
					Optional: true,
					Computed: true,
					Default:  booldefault.StaticBool(false),
				},
				DataSource: &schemaD.BoolAttribute{
					Computed: true,
				},
			},
			"audience": superschema.ListAttribute{
				Common: &schemaR.ListAttribute{
					MarkdownDescription: "Audience (`aud`) values of the token. SemaphoreUI uses its default audience when unset.",
					ElementType:         types.StringType,
				},
				Resource: &schemaR.ListAttribute{
					Optional: true,
					Validators: []validator.List{
						listvalidator.SizeAtLeast(1),
					},
				},
				DataSource: &schemaD.ListAttribute{
					Computed: true,
				},
			},
			"ttl": superschema.StringAttribute{
				Common: &schemaR.StringAttribute{
					MarkdownDescription: "Token lifetime as a Go duration, such as `15m` or `1h`. SemaphoreUI uses its default lifetime when unset.",
				},
				Resource: &schemaR.StringAttribute{
					Optional: true,
					Validators: []validator.String{
						stringvalidator.LengthAtLeast(1),
					},
				},
				DataSource: &schemaD.StringAttribute{
					Computed: true,
				},
			},
		},
	}
}

func convertProjectTemplateJWTParamsToRequest(ctx context.Context, value types.Object) *models.TemplateJWTParams {
	var model ProjectTemplateJWTParamsModel
	if value.IsNull() || value.IsUnknown() || value.As(ctx, &model, basetypes.ObjectAsOptions{}).HasError() {
		return nil
	}
	return &models.TemplateJWTParams{
		Enabled:  model.Enabled.ValueBool(),
		Audience: stringListToSlice(ctx, model.Audience),
		TTL:      model.TTL.ValueString(),
	}
}

func isEmptyJWTParams(p *models.TemplateJWTParams) bool {
	return p == nil || (!p.Enabled && len(p.Audience) == 0 && p.TTL == "")
}

// convertProjectTemplateJWTParamsFromResponse reads empty settings as null,
// since SemaphoreUI returns `{}` for templates that never set them, unless prev
// holds empty settings too.
func convertProjectTemplateJWTParamsFromResponse(ctx context.Context, params *models.TemplateJWTParams, prev types.Object) types.Object {
	if isEmptyJWTParams(params) {
		if !prev.IsNull() && !prev.IsUnknown() && isEmptyJWTParams(convertProjectTemplateJWTParamsToRequest(ctx, prev)) {
			return prev
		}
		return types.ObjectNull(ProjectTemplateJWTParamsType.AttrTypes)
	}
	return types.ObjectValueMust(ProjectTemplateJWTParamsType.AttrTypes, map[string]attr.Value{
		"enabled":  types.BoolValue(params.Enabled),
		"audience": sliceToStringList(ctx, params.Audience),
		"ttl":      stringOrNull(params.TTL),
	})
}
