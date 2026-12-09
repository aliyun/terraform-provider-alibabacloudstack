package alibabacloudstack

import (
	"fmt"
	"testing"
)

func TestAccAlibabacloudStackAistudioOnlineServiceDataSource(t *testing.T) {
	rand := getAccTestRandInt(10000, 99999)
	resourceId := "data.alibabacloudstack_aistudio_online_services.default"

	testAccConfig := dataSourceTestAccConfigFunc(resourceId,
		fmt.Sprintf("tf-testacc-aistudio-os-%d", rand),
		dataSourceAistudioOnlineServiceDependence)

	// Every configuration varies a single filter, and the fake counterpart only
	// appends a suffix to that one value so the empty result stays attributable.
	nameRegexConf := dataSourceTestAccConfig{
		existConfig: testAccConfig(map[string]interface{}{
			"name_regex": "${alibabacloudstack_aistudio_online_service.default.service_name}",
		}),
		fakeConfig: testAccConfig(map[string]interface{}{
			"name_regex": "${alibabacloudstack_aistudio_online_service.default.service_name}-fakeTestAcccc",
		}),
	}

	idsConf := dataSourceTestAccConfig{
		existConfig: testAccConfig(map[string]interface{}{
			"ids": []string{"${alibabacloudstack_aistudio_online_service.default.id}"},
		}),
		fakeConfig: testAccConfig(map[string]interface{}{
			"ids": []string{"${alibabacloudstack_aistudio_online_service.default.id}-fakeTestAcccc"},
		}),
	}

	serviceNameConf := dataSourceTestAccConfig{
		existConfig: testAccConfig(map[string]interface{}{
			"service_name": "${alibabacloudstack_aistudio_online_service.default.service_name}",
		}),
		fakeConfig: testAccConfig(map[string]interface{}{
			"service_name": "${alibabacloudstack_aistudio_online_service.default.service_name}-fakeTestAcccc",
		}),
	}

	// A quota is shared with services this test does not own, so the positive case
	// narrows the result with "ids" while the negative case passes quota_id alone,
	// which is what proves the filter reaches the backend.
	quotaIdConf := dataSourceTestAccConfig{
		existConfig: testAccConfig(map[string]interface{}{
			"quota_id": "${var.quota_id}",
			"ids":      []string{"${alibabacloudstack_aistudio_online_service.default.id}"},
		}),
		fakeConfig: testAccConfig(map[string]interface{}{
			"quota_id": "${var.quota_id}-fakeTestAcccc",
		}),
	}

	allConf := dataSourceTestAccConfig{
		existConfig: testAccConfig(map[string]interface{}{
			"quota_id":   "${var.quota_id}",
			"name_regex": "${alibabacloudstack_aistudio_online_service.default.service_name}",
			"ids":        []string{"${alibabacloudstack_aistudio_online_service.default.id}"},
		}),
		fakeConfig: testAccConfig(map[string]interface{}{
			"quota_id":   "${var.quota_id}-fakeTestAcccc",
			"name_regex": "${alibabacloudstack_aistudio_online_service.default.service_name}-fakeTestAcccc",
			"ids":        []string{"${alibabacloudstack_aistudio_online_service.default.id}-fakeTestAcccc"},
		}),
	}

	var existAistudioOnlineServiceMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":                                 "1",
			"ids.0":                                 CHECKSET,
			"online_services.#":                     "1",
			"online_services.0.id":                  CHECKSET,
			"online_services.0.service_id":          CHECKSET,
			"online_services.0.service_name":        fmt.Sprintf("tf-testacc-aistudio-os-%d", rand),
			"online_services.0.quota_id":            CHECKSET,
			"online_services.0.image_id":            CHECKSET,
			"online_services.0.image_version":       CHECKSET,
			"online_services.0.start_command":       CHECKSET,
			"online_services.0.api_port":            "8000",
			"online_services.0.cpu_count":           "2",
			"online_services.0.mem_count":           "2",
			"online_services.0.instance_count":      "1",
			"online_services.0.replicas_count":      "1",
			"online_services.0.region_id":           CHECKSET,
			"online_services.0.aliyun_uid":          CHECKSET,
			"online_services.0.service_deploy_mode": CHECKSET,
		}
	}

	var fakeAistudioOnlineServiceMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":             "0",
			"online_services.#": "0",
		}
	}

	var aistudioOnlineServiceCheckInfo = dataSourceAttr{
		resourceId:   resourceId,
		existMapFunc: existAistudioOnlineServiceMapFunc,
		fakeMapFunc:  fakeAistudioOnlineServiceMapFunc,
		PreCheck: func() {
			testAccPreCheck(t, resourceId)
			// AI Studio is deployed on selected environments only, and every online
			// service has to bind a quota the provider cannot create.
			testAccPreCheckApiAvailable(t, "GET", aistudioPopcode, aistudioApiVersion,
				"ListOnlineService", "/online-service/list")
			testAccPreCheckWithEnvVariable(t, "ALIBABACLOUDSTACK_AISTUDIO_QUOTA_ID")
		},
	}

	aistudioOnlineServiceCheckInfo.dataSourceTestCheck(t, rand,
		nameRegexConf, idsConf, serviceNameConf, quotaIdConf, allConf)
}

// dataSourceAistudioOnlineServiceDependence reuses the resource test variables
// and adds the online service every datasource query is expected to find.
func dataSourceAistudioOnlineServiceDependence(name string) string {
	return AistudioOnlineServiceDependence(name) + `
resource "alibabacloudstack_aistudio_online_service" "default" {
	service_name   = "${var.service_name}"
	quota_id       = "${var.quota_id}"
	image_id       = "${var.image_id}"
	image_version  = "${var.image_version}"
	start_command  = "${var.start_command}"
	api_port       = "8000"
	cpu_count      = "2"
	mem_count      = "2"
	instance_count = "1"
	replicas_count = "1"
}
`
}
