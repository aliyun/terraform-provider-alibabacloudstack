package alibabacloudstack

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccAlibabacloudStackAistudioImage_basic(t *testing.T) {
	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testacc-aistudio-image-%d", rand)
	var v map[string]interface{}
	resourceId := "alibabacloudstack_aistudio_image.default"
	ra := resourceAttrInit(resourceId, aistudioImageBasicMap)
	serviceFunc := func() interface{} {
		return &AistudioService{testAccProvider.Meta().(*connectivity.AlibabacloudStackClient)}
	}
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribeAistudioImage")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, aistudioImageBasicdependence)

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
					"image_name":        name,
					"image_version":     "v1.0.0",
					"image_desc":        "test image created by terraform",
					"image_namespace":   "test-ns",
					"image_repo":        "test-repo",
					"image_repo_tag":    "latest",
					"image_address":     "registry.cn-neimeng-236e-d01.env236.cloud.arm.com/test-ns/test-repo:latest",
					"frame_work":        1,
					"available_service": 1,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"image_name":        name,
						"image_version":     "v1.0.0",
						"image_desc":        "test image created by terraform",
						"image_namespace":   "test-ns",
						"image_repo":        "test-repo",
						"image_repo_tag":    "latest",
						"frame_work":        "1",
						"available_service": "1",
						"latest_version":    "v1.0.0",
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
					"latest_version",
				},
			},
		},
	})
}

// TestAccAlibabacloudStackAistudioImage_acr validates the ACR image source mode
// (image_namespace + image_repo + image_repo_tag + image_address).
func TestAccAlibabacloudStackAistudioImage_acr(t *testing.T) {
	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testacc-aistudio-image-acr-%d", rand)
	var v map[string]interface{}
	resourceId := "alibabacloudstack_aistudio_image.default"
	ra := resourceAttrInit(resourceId, aistudioImageBasicMap)
	serviceFunc := func() interface{} {
		return &AistudioService{testAccProvider.Meta().(*connectivity.AlibabacloudStackClient)}
	}
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribeAistudioImage")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, aistudioImageBasicdependence)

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
					"image_name":      name,
					"image_version":   "v1.0.0",
					"image_desc":      "test acr image created by terraform",
					"image_namespace": "test-ns",
					"image_repo":      "test-repo",
					"image_repo_tag":  "latest",
					"image_address":   "registry.cn-neimeng-236e-d01.env236.cloud.arm.com/test-ns/test-repo:latest",
					"frame_work":      1,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"image_name":      name,
						"image_version":   "v1.0.0",
						"image_desc":      "test acr image created by terraform",
						"image_namespace": "test-ns",
						"image_repo":      "test-repo",
						"image_repo_tag":  "latest",
						"image_address":   "registry.cn-neimeng-236e-d01.env236.cloud.arm.com/test-ns/test-repo:latest",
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
				},
			},
		},
	})
}

var aistudioImageBasicMap = map[string]string{
	"image_id":     CHECKSET,
	"region_id":    CHECKSET,
	"aliyun_uid":   CHECKSET,
	"gmt_created":  CHECKSET,
	"gmt_modified": CHECKSET,
}

func aistudioImageBasicdependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}
`, name)
}

// NOTE: When the image source is an ACR image (image_namespace + image_repo +
// image_repo_tag), image_namespace must be an existing namespace in ACR or ACR-EE.
// The value "test-ns" used here is assumed to exist in the 236E test environment.
// If testing in a different environment, replace it with a valid CR namespace.
// This constraint does not apply to third-party images via image_address.
