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
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, aistudioDatasetsDataSourceBasicDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t, resourceId)
		},
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"dataset_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "ids.#"),
					resource.TestCheckResourceAttrSet(resourceId, "datasets.#"),
					resource.TestCheckResourceAttrSet(resourceId, "datasets.0.dataset_id"),
					resource.TestCheckResourceAttrSet(resourceId, "datasets.0.dataset_name"),
					resource.TestCheckResourceAttrSet(resourceId, "datasets.0.region_id"),
					resource.TestCheckResourceAttrSet(resourceId, "datasets.0.data_source"),
					resource.TestCheckResourceAttrSet(resourceId, "datasets.0.data_type"),
				),
			},
		},
	})
}

func aistudioDatasetsDataSourceBasicDependence(name string) string {
	return fmt.Sprintf(`
resource "alibabacloudstack_aistudio_dataset" "default" {
  dataset_name        = "%s"
  dataset_description = "test dataset for datasource"
  region_id           = "%s"
  data_source         = 0
  data_type           = 1
  dataset_type        = 0
  share_type          = 2
}
`, name, defaultRegionToTest)
}
