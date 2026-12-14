package alibabacloudstack

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccAlibabacloudStackAistudioDatasets_DataSource(t *testing.T) {
	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testacc-aistudio-ds-ds-%d", rand)
	resourceId := "data.alibabacloudstack_aistudio_datasets.default"

	ResourceTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t, resourceId)
		},
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			// Step 1: create the dataset resource
			{
				Config: fmt.Sprintf(`
resource "alibabacloudstack_aistudio_dataset" "default" {
  dataset_name        = "%s"
  dataset_description = "test dataset for datasource"
  data_source         = 0
  data_type           = 1
  dataset_type        = 0
  data_path           = "oss://my-bucket/datasets/tf-test/"
  source_type         = 1
}
`, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alibabacloudstack_aistudio_dataset.default", "id"),
				),
			},
			// Step 2: query the data source after the resource exists
			{
				Config: fmt.Sprintf(`
resource "alibabacloudstack_aistudio_dataset" "default" {
  dataset_name        = "%s"
  dataset_description = "test dataset for datasource"
  data_source         = 0
  data_type           = 1
  dataset_type        = 0
  data_path           = "oss://my-bucket/datasets/tf-test/"
  source_type         = 1
}

data "alibabacloudstack_aistudio_datasets" "default" {
  dataset_name = "%s"
}
`, name, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "ids.#"),
					resource.TestCheckResourceAttrSet(resourceId, "datasets.#"),
					resource.TestCheckResourceAttrSet(resourceId, "datasets.0.dataset_id"),
					resource.TestCheckResourceAttrSet(resourceId, "datasets.0.dataset_name"),
					resource.TestCheckResourceAttrSet(resourceId, "datasets.0.region_id"),
					resource.TestCheckResourceAttrSet(resourceId, "datasets.0.data_source"),
				),
			},
			{
				Config: fmt.Sprintf(`
resource "alibabacloudstack_aistudio_dataset" "default" {
  dataset_name        = "%s"
  dataset_description = "test dataset for datasource"
  data_source         = 0
  data_type           = 1
  dataset_type        = 0
  data_path           = "oss://my-bucket/datasets/tf-test/"
  source_type         = 1
}

data "alibabacloudstack_aistudio_datasets" "default" {
  dataset_name = "%s"
  data_source  = 0
  data_type    = 1
  dataset_type = 0
  name_regex   = "^%s$"
  output_file  = "aistudio_datasets_out.json"
}
`, name, name, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "datasets.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "datasets.0.dataset_name", name),
				),
			},
			{
				Config: fmt.Sprintf(`
resource "alibabacloudstack_aistudio_dataset" "default" {
  dataset_name        = "%s"
  dataset_description = "test dataset for datasource"
  data_source         = 0
  data_type           = 1
  dataset_type        = 0
  data_path           = "oss://my-bucket/datasets/tf-test/"
  source_type         = 1
}

data "alibabacloudstack_aistudio_datasets" "default" {
  ids = [alibabacloudstack_aistudio_dataset.default.dataset_id, "ds-does-not-exist-0000"]
}
`, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "datasets.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "1"),
				),
			},
			{
				Config: `
data "alibabacloudstack_aistudio_datasets" "default" {
  name_regex = "^no-such-dataset-prefix-"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "datasets.#", "0"),
				),
			},
		},
	})
}
