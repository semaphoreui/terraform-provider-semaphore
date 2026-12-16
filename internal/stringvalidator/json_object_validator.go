package stringvalidator

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ validator.String = JSONObjectValidator{}

type JSONObjectValidator struct{}

func (v JSONObjectValidator) Description(ctx context.Context) string {
	return v.MarkdownDescription(ctx)
}

func (v JSONObjectValidator) MarkdownDescription(_ context.Context) string {
	return "Must be a JSON object."
}

func (v JSONObjectValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsUnknown() || req.ConfigValue.IsNull() {
		return
	}

	var object map[string]any
	if err := json.Unmarshal([]byte(req.ConfigValue.ValueString()), &object); err != nil || object == nil {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid JSON object",
			"The value must be a JSON object, such as the result of jsonencode on an object.",
		)
	}
}

func JSONObject() JSONObjectValidator {
	return JSONObjectValidator{}
}
