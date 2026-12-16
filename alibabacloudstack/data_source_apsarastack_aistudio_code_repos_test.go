package alibabacloudstack

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func testAccCheckAistudioCodeReposNoNilAttr(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("datasource not found in state: %s", resourceId)
		}
		for key, value := range rs.Primary.Attributes {
			if value == "<nil>" {
				return fmt.Errorf("%s.%s holds the literal %q instead of an empty value", resourceId, key, "<nil>")
			}
		}
		return nil
	}
}

func TestAccAlibabacloudStackAistudioCodeReposDataSource_basic(t *testing.T) {
	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testacc-aistudio-coderepo-%d", rand)
	resourceId := "data.alibabacloudstack_aistudio_code_repos.default"
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, aistudioCodeReposBasicdependence)

	ResourceTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t, resourceId)
		},
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAistudioCodeReposNoNilAttr(resourceId),
					resource.TestCheckResourceAttrSet(resourceId, "ids.#"),
					resource.TestCheckResourceAttrSet(resourceId, "code_repos.#"),
					resource.TestCheckResourceAttrSet(resourceId, "code_repos.0.code_repo_id"),
					resource.TestCheckResourceAttrSet(resourceId, "code_repos.0.code_repo_name"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"code_repo_id": "${alibabacloudstack_aistudio_code_repo.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "ids.#"),
					resource.TestCheckResourceAttrSet(resourceId, "code_repos.#"),
					resource.TestCheckResourceAttr(resourceId, "code_repos.0.code_repo_name", name),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"code_repo_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "ids.#"),
					resource.TestCheckResourceAttrSet(resourceId, "code_repos.#"),
					resource.TestCheckResourceAttr(resourceId, "code_repos.0.code_repo_name", name),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"code_repo_type": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "ids.#"),
					resource.TestCheckResourceAttrSet(resourceId, "code_repos.#"),
				),
			},
		},
	})
}

func TestAccAlibabacloudStackAistudioCodeReposDataSource_nameRegex(t *testing.T) {
	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testacc-aistudio-coderepo-%d", rand)
	resourceId := "data.alibabacloudstack_aistudio_code_repos.default"
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, aistudioCodeReposBasicdependence)

	ResourceTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t, resourceId)
		},
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name_regex": fmt.Sprintf("^%s", name),
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "ids.#"),
					resource.TestCheckResourceAttrSet(resourceId, "code_repos.#"),
				),
			},
		},
	})
}

func TestAccAlibabacloudStackAistudioCodeReposDataSource_ids(t *testing.T) {
	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testacc-aistudio-coderepo-%d", rand)
	resourceId := "data.alibabacloudstack_aistudio_code_repos.default"
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, aistudioCodeReposBasicdependence)

	ResourceTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t, resourceId)
		},
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"ids": []string{"${alibabacloudstack_aistudio_code_repo.default.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "ids.#"),
					resource.TestCheckResourceAttrSet(resourceId, "code_repos.#"),
					resource.TestCheckResourceAttr(resourceId, "code_repos.0.code_repo_name", name),
				),
			},
		},
	})
}

func aistudioCodeReposBasicdependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

resource "alibabacloudstack_aistudio_code_repo" "default" {
	code_repo_name   = var.name
	code_repo_path   = "https://github.com/example/repo.git"
	code_repo_source = "0"
	description      = "test code repo for datasource"
	data_source      = "0"
}
`, name)
}
