package alibabacloudstack

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccAlibabacloudStackAistudioOnlineService_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alibabacloudstack_aistudio_online_service.default"
	ra := resourceAttrInit(resourceId, map[string]string{})
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return &AistudioService{testAccProvider.Meta().(*connectivity.AlibabacloudStackClient)}
	}, "DescribeAistudioOnlineService")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()

	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testacc-aistudio-os-%d", rand)
	// The quota and the inference image are provisioned outside Terraform, so the
	// test reads them from the environment and mirrors the same values in checks.
	quotaId := getAccTestOsEnv("ALIBABACLOUDSTACK_AISTUDIO_QUOTA_ID")
	imageId := getAccTestOsEnv("ALIBABACLOUDSTACK_AISTUDIO_IMAGE_ID")
	imageVersion := getAccTestOsEnv("ALIBABACLOUDSTACK_AISTUDIO_IMAGE_VERSION")
	startCommand := getAccTestOsEnv("ALIBABACLOUDSTACK_AISTUDIO_START_COMMAND")
	updatedStartCommand := getAccTestOsEnv("ALIBABACLOUDSTACK_AISTUDIO_START_COMMAND_UPDATED")
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AistudioOnlineServiceDependence)

	ResourceTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t, resourceId)
			// AI Studio is deployed on selected environments only, and every online
			// service has to bind a quota the provider cannot create, so both are
			// handled as prerequisites instead of test failures.
			testAccPreCheckApiAvailable(t, "GET", aistudioPopcode, aistudioApiVersion,
				"ListOnlineService", "/online-service/list")
			testAccPreCheckWithEnvVariable(t, "ALIBABACLOUDSTACK_AISTUDIO_QUOTA_ID")
		},
		IDRefreshName: resourceId,
		Providers:     testAccProviders,
		CheckDestroy:  rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"service_name":   "${var.service_name}",
					"quota_id":       "${var.quota_id}",
					"image_id":       "${var.image_id}",
					"image_version":  "${var.image_version}",
					"start_command":  "${var.start_command}",
					"api_port":       "8000",
					"cpu_count":      "2",
					"mem_count":      "2",
					"instance_count": "1",
					"replicas_count": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"service_name":   name,
						"quota_id":       quotaId,
						"quota_name":     CHECKSET,
						"image_id":       imageId,
						"image_version":  imageVersion,
						"start_command":  startCommand,
						"api_port":       "8000",
						"cpu_count":      "2",
						"mem_count":      "2",
						"instance_count": "1",
						"replicas_count": "1",
						"region_id":      CHECKSET,
						"aliyun_uid":     CHECKSET,
					}),
				),
			},
			{
				// ModifyOnlineService carries the descriptive fields only.
				Config: testAccConfig(map[string]interface{}{
					"service_name": fmt.Sprintf("%s-update", name),
					"service_desc": "created by terraform acceptance test",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"service_name": fmt.Sprintf("%s-update", name),
						"service_desc": "created by terraform acceptance test",
					}),
				),
			},
			{
				// ModifyOnlineServiceConfig carries the runtime command.
				Config: testAccConfig(map[string]interface{}{
					"start_command": "${var.updated_start_command}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"start_command": updatedStartCommand,
					}),
				),
			},
			{
				// ModifyOnlineServicePortSpec carries the exposed port and access type.
				Config: testAccConfig(map[string]interface{}{
					"service_port": "8080",
					"access_type":  "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"service_port": "8080",
						"access_type":  "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"service_desc"},
			},
		},
	})
}

func AistudioOnlineServiceDependence(name string) string {
	return fmt.Sprintf(`
variable "service_name" {
  default = "%s"
}

variable "quota_id" {
  default = "%s"
}

variable "image_id" {
  default = "%s"
}

variable "image_version" {
  default = "%s"
}

variable "start_command" {
  default = "%s"
}

variable "updated_start_command" {
  default = "%s"
}
`, name,
		getAccTestOsEnv("ALIBABACLOUDSTACK_AISTUDIO_QUOTA_ID"),
		getAccTestOsEnv("ALIBABACLOUDSTACK_AISTUDIO_IMAGE_ID"),
		getAccTestOsEnv("ALIBABACLOUDSTACK_AISTUDIO_IMAGE_VERSION"),
		getAccTestOsEnv("ALIBABACLOUDSTACK_AISTUDIO_START_COMMAND"),
		getAccTestOsEnv("ALIBABACLOUDSTACK_AISTUDIO_START_COMMAND_UPDATED"),
	)
}
