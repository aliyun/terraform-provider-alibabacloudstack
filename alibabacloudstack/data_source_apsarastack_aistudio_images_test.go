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
				Config: testAccConfig(map[string]interface{}{
					"depends_on": TfRawString("[alibabacloudstack_aistudio_image.default]"),
				}),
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

// The regex is interpolated from the created collection rather than hardcoded to
// the shared test prefix, so the step can never be satisfied by another run's
// images, and the reference defers the read until this run's collections exist.
func TestAccAlibabacloudStackAistudioImagesDataSource_nameRegex(t *testing.T) {
	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testacc-aistudio-image-ds-%d", rand)
	resourceId := "data.alibabacloudstack_aistudio_images.default"
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, aistudioImagesBasicdependence)

	nameRegex := "^${alibabacloudstack_aistudio_image.default.image_name}"
	waitForVersion := TfRawString("[alibabacloudstack_aistudio_image_version.default]")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t, resourceId)
		},
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"name_regex": nameRegex,
					"depends_on": waitForVersion,
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "ids.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "images.#", "2"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"name_regex":    nameRegex,
					"depends_on":    waitForVersion,
					"version_state": "with_versions",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "images.0.image_name", name),
					resource.TestCheckResourceAttr(resourceId, "images.0.image_version_count", "1"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"name_regex":    nameRegex,
					"depends_on":    waitForVersion,
					"version_state": "without_versions",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "images.0.image_name", fmt.Sprintf("%s-empty", name)),
					resource.TestCheckResourceAttr(resourceId, "images.0.image_version_count", "0"),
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
	image_name = var.name
	image_desc = "test image for datasource"
	frame_work = 1
}

resource "alibabacloudstack_aistudio_image_version" "default" {
	image_id        = alibabacloudstack_aistudio_image.default.id
	image_version   = "v1.0.0"
	image_namespace = "test-ns"
	image_repo      = "test-repo"
	image_repo_tag  = "latest"
	image_address   = "registry.cn-neimeng-236e-d01.env236.cloud.arm.com/test-ns/test-repo:latest"
}

resource "alibabacloudstack_aistudio_image" "empty" {
	image_name = "${var.name}-empty"
	image_desc = "collection kept versionless on purpose"
	frame_work = 1
}
`, name)
}
