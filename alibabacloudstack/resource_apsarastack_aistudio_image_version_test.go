package alibabacloudstack

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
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
					"image_id":        "${alibabacloudstack_aistudio_image.default.id}",
					"image_version":   "v2.0.0",
					"image_desc":      "version 2.0.0 created by terraform",
					"image_namespace": "test-ns",
					"image_repo":      "test-repo",
					"image_repo_tag":  "latest",
					"image_address":   "registry.cn-neimeng-236e-d01.env236.cloud.arm.com/test-ns/test-repo:latest",
					"frame_work":      1,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"image_version":   "v2.0.0",
						"image_desc":      "version 2.0.0 created by terraform",
						"image_namespace": "test-ns",
						"image_repo":      "test-repo",
						"image_repo_tag":  "latest",
						"frame_work":      "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"gpu_driver",
					"image_size",
					"cluster_type",
					"gpu_manufacturer_list",
					"use_case_list",
					"component_list",
					"available_service",
					"image_desc",
					"frame_work",
				},
			},
		},
	})
}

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
					"image_desc":      "version 2.0.0 created by terraform",
					"image_namespace": "test-ns",
					"image_repo":      "test-repo",
					"image_repo_tag":  "latest",
					"image_address":   "registry.cn-neimeng-236e-d01.env236.cloud.arm.com/test-ns/test-repo:latest",
					"frame_work":      1,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"image_version":   "v2.0.0",
						"image_desc":      "version 2.0.0 created by terraform",
						"image_namespace": "test-ns",
						"frame_work":      "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"image_id":        "${alibabacloudstack_aistudio_image.default.id}",
					"image_version":   "v2.0.0",
					"image_desc":      "version 2.0.0 updated by terraform",
					"image_namespace": "test-ns",
					"image_repo":      "test-repo",
					"image_repo_tag":  "latest",
					"image_address":   "registry.cn-neimeng-236e-d01.env236.cloud.arm.com/test-ns/test-repo:latest",
					"frame_work":      1,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"image_version":  "v2.0.0",
						"image_desc":     "version 2.0.0 updated by terraform",
						"frame_work":     "1",
					}),
				),
			},
		},
	})
}

var aistudioImageVersionBasicMap = map[string]string{
	"image_version_id": CHECKSET,
	"image_status":     CHECKSET,
	"gmt_created":      CHECKSET,
	"gmt_modified":     CHECKSET,
}

func aistudioImageVersionBasicdependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

resource "alibabacloudstack_aistudio_image" "default" {
	image_name      = var.name
	image_version   = "v1.0.0"
	image_desc      = "base image for version tests"
	image_namespace = "test-ns"
	image_repo      = "test-repo"
	image_repo_tag  = "latest"
	image_address   = "registry.cn-neimeng-236e-d01.env236.cloud.arm.com/test-ns/test-repo:latest"
	frame_work      = 1
}
`, name)
}
