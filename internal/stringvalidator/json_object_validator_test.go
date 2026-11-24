package stringvalidator

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestJSONObjectValidator(t *testing.T) {
	cases := map[string]struct {
		value   types.String
		wantErr bool
	}{
		"object":  {value: types.StringValue(`{"a":[1,2],"b":{"c":true}}`)},
		"empty":   {value: types.StringValue(`{}`)},
		"null":    {value: types.StringNull()},
		"unknown": {value: types.StringUnknown()},
		"array":   {value: types.StringValue(`[1]`), wantErr: true},
		"jsonnul": {value: types.StringValue(`null`), wantErr: true},
		"invalid": {value: types.StringValue(`{a}`), wantErr: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			resp := &validator.StringResponse{}
			JSONObject().ValidateString(context.Background(), validator.StringRequest{Path: path.Root("x"), ConfigValue: tc.value}, resp)
			if resp.Diagnostics.HasError() != tc.wantErr {
				t.Fatalf("HasError() = %v, want %v", resp.Diagnostics.HasError(), tc.wantErr)
			}
		})
	}
}
