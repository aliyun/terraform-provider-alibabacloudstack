package alibabacloudstack

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccAlibabacloudStackAistudioImageVersion_basic(t *testing.T) {
	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testacc-aistudio-image-%d", rand)
	var v map[string]interface{}
	resourceId := "alibabacloudstack_aistudio_image_version.default"
	ra := resourceAttrInit(resourceId, aistudioImageVersionBasicMap)
	serviceFunc := func() interface{} {
		return &AistudioService{testAccProvider.Meta().(*connectivity.AlibabacloudStackClient)}
	}
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribeAistudioImageVersionById")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, aistudioImageVersionBasicdependence)

	ResourceTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t, resourceId)
		},
		IDRefreshName: resourceId,
		Providers:     testAccProviders,
		CheckDestroy:  rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":            "${alibabacloudstack_aistudio_image.default.id}",
					"image_version":       "v2.0.0",
					"image_namespace":     "test-ns",
					"image_repo":          "test-repo",
					"image_repo_tag":      "latest",
					"image_address":       "registry.cn-neimeng-236e-d01.env236.cloud.arm.com/test-ns/test-repo:latest",
					"image_size":          "10",
					"component_list":      TfRawString(`jsonencode(["comp-a"])`),
					"gpu_driver":          "CUDA_12.1",
					"gpu_hardware_driver": "gpu2.0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"image_version":       "v2.0.0",
						"image_namespace":     "test-ns",
						"image_repo":          "test-repo",
						"image_repo_tag":      "latest",
						"image_size":          "10",
						"component_list":      `["comp-a"]`,
						"gpu_driver":          "CUDA_12.1",
						"gpu_hardware_driver": "gpu2.0",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"image_id"},
			},
		},
	})
}

// Every attribute but image_version replaces the version; image_version alone is
// renamed in place through targetVersion, which keeps the image_version_id.
func TestAccAlibabacloudStackAistudioImageVersion_update(t *testing.T) {
	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testacc-aistudio-image-%d", rand)
	var v map[string]interface{}
	resourceId := "alibabacloudstack_aistudio_image_version.default"
	ra := resourceAttrInit(resourceId, aistudioImageVersionBasicMap)
	serviceFunc := func() interface{} {
		return &AistudioService{testAccProvider.Meta().(*connectivity.AlibabacloudStackClient)}
	}
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribeAistudioImageVersionById")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, aistudioImageVersionBasicdependence)

	var versionIdBeforeRename string
	recordVersionId := resource.TestCheckFunc(func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("aistudio image version %s missing from state", resourceId)
		}
		versionIdBeforeRename = rs.Primary.Attributes["image_version_id"]
		if versionIdBeforeRename == "" {
			return fmt.Errorf("image_version_id was not populated before the rename")
		}
		return nil
	})
	checkSameVersionId := resource.TestCheckFunc(func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("aistudio image version %s missing from state", resourceId)
		}
		if got := rs.Primary.Attributes["image_version_id"]; got != versionIdBeforeRename {
			return fmt.Errorf("rename recreated the version: %s -> %s", versionIdBeforeRename, got)
		}
		return nil
	})

	ResourceTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t, resourceId)
		},
		IDRefreshName: resourceId,
		Providers:     testAccProviders,
		CheckDestroy:  rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":        "${alibabacloudstack_aistudio_image.default.id}",
					"image_version":   "v2.0.0",
					"image_namespace": "test-ns",
					"image_repo":      "test-repo",
					"image_repo_tag":  "latest",
					"image_address":   "registry.cn-neimeng-236e-d01.env236.cloud.arm.com/test-ns/test-repo:latest",
					"image_size":      "10",
					"component_list":  TfRawString(`jsonencode(["comp-a"])`),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"image_size":     "10",
						"component_list": `["comp-a"]`,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":        "${alibabacloudstack_aistudio_image.default.id}",
					"image_version":   "v3.0.0",
					"image_namespace": "test-ns",
					"image_repo":      "test-repo",
					"image_repo_tag":  "v3",
					"image_address":   "registry.cn-neimeng-236e-d01.env236.cloud.arm.com/test-ns/test-repo:v3",
					"image_size":      "20",
					"component_list":  TfRawString(`jsonencode(["comp-a","comp-b"])`),
					"gpu_driver":      "CUDA_12.1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"image_version":  "v3.0.0",
						"image_repo_tag": "v3",
						"image_size":     "20",
						"component_list": `["comp-a","comp-b"]`,
						"gpu_driver":     "CUDA_12.1",
					}),
					recordVersionId,
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"image_version": "v4.0.0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"image_version":  "v4.0.0",
						"image_repo_tag": "v3",
						"image_size":     "20",
						"component_list": `["comp-a","comp-b"]`,
						"gpu_driver":     "CUDA_12.1",
					}),
					checkSameVersionId,
				),
			},
		},
	})
}

var aistudioImageVersionBasicMap = map[string]string{
	"image_version_id": CHECKSET,
	"image_status":     CHECKSET,
}

func aistudioImageVersionBasicdependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

resource "alibabacloudstack_aistudio_image" "default" {
	image_name = var.name
	image_desc = "base image for version tests"
	frame_work = 1
}
`, name)
}
