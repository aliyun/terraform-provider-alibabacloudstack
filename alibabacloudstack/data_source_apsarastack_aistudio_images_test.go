package alibabacloudstack

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccAlibabacloudStackAistudioImagesDataSource_basic(t *testing.T) {
	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testacc-aistudio-image-%d", rand)
	resourceId := "data.alibabacloudstack_aistudio_images.default"
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, aistudioImagesBasicdependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t, resourceId)
		},
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "ids.#"),
					resource.TestCheckResourceAttrSet(resourceId, "images.#"),
					resource.TestCheckResourceAttrSet(resourceId, "images.0.image_id"),
					resource.TestCheckResourceAttrSet(resourceId, "images.0.image_name"),
					resource.TestCheckResourceAttrSet(resourceId, "images.0.region_id"),
					resource.TestCheckResourceAttrSet(resourceId, "images.0.aliyun_uid"),
				),
			},
		},
	})
}

func TestAccAlibabacloudStackAistudioImagesDataSource_nameRegex(t *testing.T) {
	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testacc-aistudio-image-%d", rand)
	resourceId := "data.alibabacloudstack_aistudio_images.default"
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, aistudioImagesBasicdependence)

	resource.Test(t, resource.TestCase{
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
					resource.TestCheckResourceAttrSet(resourceId, "images.#"),
				),
			},
		},
	})
}

func aistudioImagesBasicdependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

resource "alibabacloudstack_aistudio_image" "default" {
	image_name    = var.name
	image_version = "v1.0.0"
	image_desc    = "test image for datasource"
	image_namespace = "test-ns"
	image_repo      = "test-repo"
	image_repo_tag  = "latest"
	image_address   = "registry.cn-neimeng-236e-d01.env236.cloud.arm.com/test-ns/test-repo:latest"
	frame_work      = 1
}
`, name)
}
