package provider

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// These tests run against fakeSemaphore: a template is seeded the way the web
// UI stores it, imported, planned for zero changes, then renamed. The rename
// PUT replaces the whole stored template, so every field the provider does not
// send back is lost and the final check catches it.

func seedUITemplate(f *fakeSemaphore, extra map[string]any) {
	obj := map[string]any{
		"name":            "ui-template",
		"app":             "ansible",
		"type":            "",
		"playbook":        "site.yml",
		"inventory_id":    3,
		"repository_id":   4,
		"environment_id":  0,
		"environment_ids": []any{2},
		"arguments":       "[]",
	}
	for k, v := range extra {
		obj[k] = v
	}
	f.seed(1, "templates", 7, obj)
}

func uiTemplateConfig(f *fakeSemaphore, name string, body string) string {
	return f.providerConfig() + fmt.Sprintf(`
resource "semaphoreui_project_template" "test" {
  project_id     = 1
  environment_id = 2
  inventory_id   = 3
  repository_id  = 4
  name           = %q
  playbook       = "site.yml"
%s
}
`, name, body)
}

// dropNulls removes null object members, which SemaphoreUI stores the same as
// absent ones.
func dropNulls(v any) any {
	switch v := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, e := range v {
			if e != nil {
				out[k] = dropNulls(e)
			}
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = dropNulls(e)
		}
		return out
	}
	return v
}

// checkStoredTemplateField compares one field of the stored template with
// want after a JSON round trip, so numbers compare as float64.
func checkStoredTemplateField(f *fakeSemaphore, field string, want any) resource.TestCheckFunc {
	return func(*terraform.State) error {
		got := dropNulls(f.object(1, "templates", 7)[field])
		if !reflect.DeepEqual(got, want) {
			return fmt.Errorf("stored %s = %#v, want %#v", field, got, want)
		}
		return nil
	}
}

func testUITemplateRoundTrip(t *testing.T, seed map[string]any, body string, field string, want any) {
	f := newFakeSemaphore(t)
	seedUITemplate(f, seed)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             uiTemplateConfig(f, "ui-template", body),
				ResourceName:       "semaphoreui_project_template.test",
				ImportState:        true,
				ImportStateId:      "project/1/template/7",
				ImportStatePersist: true,
			},
			{
				Config:   uiTemplateConfig(f, "ui-template", body),
				PlanOnly: true,
			},
			{
				Config: uiTemplateConfig(f, "renamed", body),
				Check: resource.ComposeAggregateTestCheckFunc(
					checkStoredTemplateField(f, "name", "renamed"),
					checkStoredTemplateField(f, field, want),
				),
			},
		},
	})
}

func TestProjectTemplateResource_surveyVarsRoundTrip(t *testing.T) {
	surveyVars := []any{
		map[string]any{"name": "region", "title": "Region", "default_value": "west"},
		map[string]any{"name": "count", "title": "Count", "type": "int", "required": true, "default_value": "3"},
		map[string]any{"name": "TOKEN", "title": "Token", "type": "secret", "target": "env"},
		map[string]any{"name": "notes", "title": "Notes", "type": "text", "description": "Free text"},
		map[string]any{"name": "env", "title": "Env", "type": "enum", "values": []any{
			map[string]any{"name": "Production", "value": "prod"},
			map[string]any{"name": "Development", "value": "dev"},
		}},
	}
	testUITemplateRoundTrip(t, map[string]any{"survey_vars": surveyVars}, `
  survey_vars = [
    { name = "region", title = "Region", default_value = "west" },
    { name = "count", title = "Count", type = "int", required = true, default_value = "3" },
    { name = "TOKEN", title = "Token", type = "secret", target = "env" },
    { name = "notes", title = "Notes", type = "text", description = "Free text" },
    { name = "env", title = "Env", type = "enum", enum_values = [
      { name = "Production", value = "prod" },
      { name = "Development", value = "dev" },
    ] },
  ]
`, "survey_vars", surveyVars)
}
