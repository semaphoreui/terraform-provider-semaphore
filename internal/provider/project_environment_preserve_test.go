package provider

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Extra variables created in the web UI can hold any JSON value, while the
// variables attribute only holds strings. These tests check that such
// variables can be imported and survive an update through variables_json.

const nonStringVariables = `{"hosts":["web1","web2"],"port":8080,"tls":{"enabled":true}}`

func environmentConfig(f *fakeSemaphore, name string, body string) string {
	return f.providerConfig() + fmt.Sprintf(`
resource "semaphoreui_project_environment" "test" {
  project_id = 1
  name       = %q
%s
}
`, name, body)
}

const nonStringVariablesConfig = `
  variables_json = jsonencode({
    hosts = ["web1", "web2"]
    port  = 8080
    tls   = { enabled = true }
  })
`

// checkStoredVariables checks that the stored extra variables of the
// environment behind the resource decode to the same JSON as want.
func checkStoredVariables(f *fakeSemaphore, want string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["semaphoreui_project_environment.test"]
		if !ok {
			return fmt.Errorf("environment resource not found")
		}
		id, err := strconv.ParseInt(rs.Primary.Attributes["id"], 10, 64)
		if err != nil {
			return err
		}
		raw, _ := f.object(1, "environment", id)["json"].(string)
		var got, expected any
		if err := json.Unmarshal([]byte(raw), &got); err != nil {
			return fmt.Errorf("stored json %q: %w", raw, err)
		}
		if err := json.Unmarshal([]byte(want), &expected); err != nil {
			return err
		}
		if !reflect.DeepEqual(got, expected) {
			return fmt.Errorf("stored json = %s, want %s", raw, want)
		}
		return nil
	}
}

func TestProjectEnvironmentResource_nonStringVariablesRoundTrip(t *testing.T) {
	f := newFakeSemaphore(t)
	f.seed(1, "environment", 9, map[string]any{
		"name": "ui-environment",
		"json": nonStringVariables,
		"env":  "{}",
	})
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             environmentConfig(f, "ui-environment", nonStringVariablesConfig),
				ResourceName:       "semaphoreui_project_environment.test",
				ImportState:        true,
				ImportStateId:      "project/1/environment/9",
				ImportStatePersist: true,
			},
			{
				Config:   environmentConfig(f, "ui-environment", nonStringVariablesConfig),
				PlanOnly: true,
			},
			{
				Config: environmentConfig(f, "renamed", nonStringVariablesConfig),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("semaphoreui_project_environment.test", "variables.%"),
					checkStoredVariables(f, nonStringVariables),
				),
			},
		},
	})
}

func TestProjectEnvironmentResource_nonStringVariablesCreate(t *testing.T) {
	f := newFakeSemaphore(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: environmentConfig(f, "created", nonStringVariablesConfig),
				Check:  checkStoredVariables(f, nonStringVariables),
			},
			{
				Config:   environmentConfig(f, "created", nonStringVariablesConfig),
				PlanOnly: true,
			},
		},
	})
}

func TestProjectEnvironmentResource_stringVariablesStayInVariables(t *testing.T) {
	f := newFakeSemaphore(t)
	f.seed(1, "environment", 9, map[string]any{
		"name": "ui-environment",
		"json": `{"region":"west"}`,
		"env":  "{}",
	})
	body := `  variables = { region = "west" }`
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             environmentConfig(f, "ui-environment", body),
				ResourceName:       "semaphoreui_project_environment.test",
				ImportState:        true,
				ImportStateId:      "project/1/environment/9",
				ImportStatePersist: true,
			},
			{
				Config:   environmentConfig(f, "ui-environment", body),
				PlanOnly: true,
			},
		},
	})
}
