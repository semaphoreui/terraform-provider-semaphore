package provider

import (
	"fmt"
	"reflect"
	"strconv"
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
	}
	testUITemplateRoundTrip(t, map[string]any{"survey_vars": surveyVars}, `
  survey_vars = [
    { name = "region", title = "Region", default_value = "west" },
    { name = "count", title = "Count", type = "int", required = true, default_value = "3" },
    { name = "TOKEN", title = "Token", type = "secret", target = "env" },
    { name = "notes", title = "Notes", type = "text", description = "Free text" },
  ]
`, "survey_vars", surveyVars)
}

// checkStoredObject checks that the object field of a stored template holds
// every member of want; other members may only hold false, which SemaphoreUI
// treats the same as absent.
func checkStoredObject(f *fakeSemaphore, templateID int64, field string, want map[string]any) resource.TestCheckFunc {
	return func(*terraform.State) error {
		got, ok := dropNulls(f.object(1, "templates", templateID)[field]).(map[string]any)
		if !ok {
			return fmt.Errorf("stored %s is not an object", field)
		}
		for k, v := range got {
			if _, wanted := want[k]; !wanted && v != false {
				return fmt.Errorf("stored %s.%s = %#v, want it unset or false", field, k, v)
			}
		}
		for k, v := range want {
			if !reflect.DeepEqual(got[k], v) {
				return fmt.Errorf("stored %s.%s = %#v, want %#v", field, k, got[k], v)
			}
		}
		return nil
	}
}

// checkStoredObjectOf is checkStoredObject for the template behind a resource.
func checkStoredObjectOf(f *fakeSemaphore, resourceName string, field string, want map[string]any) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("not found: %s", resourceName)
		}
		id, err := strconv.ParseInt(rs.Primary.Attributes["id"], 10, 64)
		if err != nil {
			return err
		}
		return checkStoredObject(f, id, field, want)(s)
	}
}

func TestProjectTemplateResource_ansibleTaskParamsRoundTrip(t *testing.T) {
	taskParams := map[string]any{
		"skip_galaxy_install":  true,
		"allow_override_limit": true,
		"limit":                []any{"web"},
		"tags":                 []any{},
	}
	f := newFakeSemaphore(t)
	seedUITemplate(f, map[string]any{"task_params": taskParams})
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             uiTemplateConfig(f, "ui-template", ""),
				ResourceName:       "semaphoreui_project_template.test",
				ImportState:        true,
				ImportStateId:      "project/1/template/7",
				ImportStatePersist: true,
			},
			{
				Config:   uiTemplateConfig(f, "ui-template", ""),
				PlanOnly: true,
			},
			{
				Config: uiTemplateConfig(f, "renamed", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					checkStoredTemplateField(f, "name", "renamed"),
					checkStoredObject(f, 7, "task_params", taskParams),
				),
			},
		},
	})
}

func TestProjectTemplateResource_taskParamsWrittenFlat(t *testing.T) {
	f := newFakeSemaphore(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: f.providerConfig() + `
resource "semaphoreui_project_template" "ansible" {
  project_id     = 1
  environment_id = 2
  inventory_id   = 3
  repository_id  = 4
  name           = "ansible"
  playbook       = "site.yml"
  task_params = {
    ansible = {
      skip_galaxy_install = true
      allow_override_tags = true
      tags                = ["deploy"]
    }
  }
}

resource "semaphoreui_project_template" "terraform" {
  project_id     = 1
  environment_id = 2
  inventory_id   = 3
  repository_id  = 4
  name           = "terraform"
  app            = "terraform"
  playbook       = "infra"
  task_params = {
    terraform = {
      allow_auto_approve = true
      backend_filename   = "backend.tf"
    }
  }
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					checkStoredObjectOf(f, "semaphoreui_project_template.ansible", "task_params", map[string]any{
						"skip_galaxy_install": true, "allow_override_tags": true, "tags": []any{"deploy"},
					}),
					checkStoredObjectOf(f, "semaphoreui_project_template.terraform", "task_params", map[string]any{
						"allow_auto_approve": true, "backend_filename": "backend.tf",
					}),
					resource.TestCheckResourceAttr("semaphoreui_project_template.ansible", "task_params.ansible.allow_debug", "false"),
					resource.TestCheckNoResourceAttr("semaphoreui_project_template.ansible", "task_params.terraform"),
					resource.TestCheckResourceAttr("semaphoreui_project_template.terraform", "task_params.terraform.auto_approve", "false"),
				),
			},
		},
	})
}

func TestProjectTemplateResource_taskParamsKeptWhenOmittedClearedWhenEmpty(t *testing.T) {
	f := newFakeSemaphore(t)
	seedUITemplate(f, map[string]any{"task_params": map[string]any{"skip_galaxy_install": true}})
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             uiTemplateConfig(f, "ui-template", ""),
				ResourceName:       "semaphoreui_project_template.test",
				ImportState:        true,
				ImportStateId:      "project/1/template/7",
				ImportStatePersist: true,
			},
			{
				Config: uiTemplateConfig(f, "renamed", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					checkStoredObject(f, 7, "task_params", map[string]any{"skip_galaxy_install": true}),
					resource.TestCheckResourceAttr("semaphoreui_project_template.test", "task_params.ansible.skip_galaxy_install", "true"),
				),
			},
			{
				Config: uiTemplateConfig(f, "renamed", "  task_params = {}"),
				Check: resource.ComposeAggregateTestCheckFunc(
					checkStoredTemplateField(f, "task_params", nil),
					resource.TestCheckNoResourceAttr("semaphoreui_project_template.test", "task_params.ansible"),
				),
			},
			{
				Config:   uiTemplateConfig(f, "renamed", "  task_params = {}"),
				PlanOnly: true,
			},
		},
	})
}

func TestProjectTemplateResource_jwtParamsRoundTrip(t *testing.T) {
	jwt := map[string]any{"enabled": true, "audience": []any{"https://vault.example.com"}, "ttl": "15m"}
	testUITemplateRoundTrip(t, map[string]any{"jwt_params": jwt}, `
  jwt_params = {
    enabled  = true
    audience = ["https://vault.example.com"]
    ttl      = "15m"
  }
`, "jwt_params", jwt)
}

// SemaphoreUI returns `{}` for a template whose JWT settings were never set.
func TestProjectTemplateResource_jwtParamsEmpty(t *testing.T) {
	f := newFakeSemaphore(t)
	seedUITemplate(f, map[string]any{"jwt_params": map[string]any{}})
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             uiTemplateConfig(f, "ui-template", ""),
				ResourceName:       "semaphoreui_project_template.test",
				ImportState:        true,
				ImportStateId:      "project/1/template/7",
				ImportStatePersist: true,
			},
			{
				Config:   uiTemplateConfig(f, "ui-template", ""),
				PlanOnly: true,
			},
			{
				Config: uiTemplateConfig(f, "ui-template", "  jwt_params = {}"),
				Check:  resource.TestCheckResourceAttr("semaphoreui_project_template.test", "jwt_params.enabled", "false"),
			},
			{
				Config:   uiTemplateConfig(f, "ui-template", "  jwt_params = {}"),
				PlanOnly: true,
			},
		},
	})
}

func TestProjectTemplateResource_runnerSettingsRoundTrip(t *testing.T) {
	t.Run("runner_tag", func(t *testing.T) {
		testUITemplateRoundTrip(t, map[string]any{"runner_tag": "linux"}, `  runner_tag = "linux"`, "runner_tag", "linux")
	})
	t.Run("executor_image", func(t *testing.T) {
		testUITemplateRoundTrip(t, map[string]any{"executor_image": "alpine:3"}, `  executor_image = "alpine:3"`, "executor_image", "alpine:3")
	})
	t.Run("allow_override_branch_in_task", func(t *testing.T) {
		testUITemplateRoundTrip(t, map[string]any{"allow_override_branch_in_task": true}, `  allow_override_branch_in_task = true`, "allow_override_branch_in_task", true)
	})
}
