package alibabacloudstack

import (
	"fmt"
	"testing"

	r_kvstore "github.com/aliyun/alibaba-cloud-sdk-go/services/r-kvstore"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccAlibabacloudStackKVStoreInstance_basic(t *testing.T) {
	var instance *r_kvstore.DBInstanceAttribute
	resourceId := "alibabacloudstack_kvstore_instance.default"
	ra := resourceAttrInit(resourceId, KVStoreInstanceCheckMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return &KvstoreService{testAccProvider.Meta().(*connectivity.AlibabacloudStackClient)}
	}, "DescribeKVstoreInstance")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()

	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testAccKVStore%d", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, testAccKVStoreInstanceTdeclassicDependence)
	ResourceTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t, resourceId)
		},
		IDRefreshName:     resourceId,
		Providers:         testAccProviders,
		ExternalProviders: testAccExternalProviders,
		CheckDestroy:      rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name":  "${var.name}",
					"vswitch_id":     "${alibabacloudstack_vpc_vswitch.default.id}",
					"instance_type":  "Redis",
					"cpu_type":       "intel",
					"instance_class": "${data.alibabacloudstack_kvstore_instance_classes.default.instance_classes.0.id}",
					"engine_version": string(KVStore5Dot0),
					"tde_status":     "true",
					"enable_ssl":     "true",
					"node_type":      "double",
					"security_ips":   []string{"10.168.1.11", "10.168.1.12"},
					"password":       "${random_password.password.0.result}",
					"encryption_key": "${alibabacloudstack_kms_key.key.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":  name,
						"tde_status":     "true",
						"enable_ssl":     "true",
						"node_type":      "double",
						"security_ips.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password": "${random_password.password.1.result}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "${var.name}_updated",
					"vpc_auth_mode": "Close",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": name + "_updated",
						"vpc_auth_mode": "Close",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class": "${data.alibabacloudstack_kvstore_instance_classes.update.instance_classes.0.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"maintain_start_time": "02:00Z",
					"maintain_end_time":   "03:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"maintain_start_time": "02:00Z",
						"maintain_end_time":   "03:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"parameters": []map[string]interface{}{
						{
							"name":  "maxmemory-policy",
							"value": "volatile-ttl",
						},
						{
							"name":  "slowlog-max-len",
							"value": "1111",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"parameters.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// password sensitive field does not echo after setting
				ImportStateVerifyIgnore: []string{"password", "cpu_type", "encryption_key", "parameters"},
			},
		},
	})
}

func TestAccAlibabacloudStackKVStoreInstance_multiZone(t *testing.T) {
	var instance *r_kvstore.DBInstanceAttribute
	resourceId := "alibabacloudstack_kvstore_instance.default"
	ra := resourceAttrInit(resourceId, KVStoreInstanceCheckMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return &KvstoreService{testAccProvider.Meta().(*connectivity.AlibabacloudStackClient)}
	}, "DescribeKVstoreInstance")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()

	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testAccKVStoreMultiZone%d", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, testAccKVStoreInstanceMultiZoneDependence)
	ResourceTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t, resourceId)
		},
		IDRefreshName:     resourceId,
		Providers:         testAccProviders,
		ExternalProviders: testAccExternalProviders,
		CheckDestroy:      rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name":     "${var.name}",
					"vswitch_id":        "${alibabacloudstack_vpc_vswitch.default.id}",
					"instance_type":     "Redis",
					"cpu_type":          "intel",
					"instance_class":    "${data.alibabacloudstack_kvstore_instance_classes.default.instance_classes.0.id}",
					"engine_version":    string(KVStore5Dot0),
					"zone_id":           "${data.alibabacloudstack_kvstore_zones.default.zones.0.multi_zone_ids[0]}",
					"secondary_zone_id": "${data.alibabacloudstack_kvstore_zones.default.zones.0.multi_zone_ids[1]}",
					"node_type":         "double",
					"security_ips":      []string{"10.168.1.11", "10.168.1.12"},
					"password":          "${random_password.password.0.result}",
					"tde_status":        "true",
					"enable_ssl":        "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":     name,
						"node_type":         "double",
						"security_ips.#":    "2",
						"secondary_zone_id": CHECKSET,
						"tde_status":        "true",
						"enable_ssl":        "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password": "${random_password.password.1.result}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "${var.name}_updated",
					"vpc_auth_mode": "Close",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": name + "_updated",
						"vpc_auth_mode": "Close",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_class": "${data.alibabacloudstack_kvstore_instance_classes.update.instance_classes.0.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_class": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"maintain_start_time": "02:00Z",
					"maintain_end_time":   "03:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"maintain_start_time": "02:00Z",
						"maintain_end_time":   "03:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"parameters": []map[string]interface{}{
						{
							"name":  "maxmemory-policy",
							"value": "volatile-ttl",
						},
						{
							"name":  "slowlog-max-len",
							"value": "1111",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"parameters.#": "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password", "cpu_type", "encryption_key", "parameters"},
			},
		},
	})
}

var KVStoreInstanceCheckMap = map[string]string{
	"instance_name":  CHECKSET,
	"instance_class": CHECKSET,
}

func testAccKVStoreInstanceTdeclassicDependence(name string) string {
	return fmt.Sprintf(`
	
variable "name" {
    default = "%s"
}

resource "alibabacloudstack_kms_key" "key" {
  description             = "Hello KMS"
  pending_window_in_days  = "7"
  key_state               = "Enabled"
}

%s

%s

data "alibabacloudstack_kvstore_instance_classes" "default" {
  edition_type   = "enterprise"
  engine_version = "5.0"
  engine 		 = "Redis"
  sorted_by      = "Memory"
  architecture   = "cluster"
  memory         = 2
}

data "alibabacloudstack_kvstore_instance_classes" "update" {
  edition_type   = "enterprise"
  engine_version = "5.0"
  engine 		 = "Redis"
  sorted_by      = "Memory"
  architecture   = "cluster"
  memory         = 4
}
`, name, VSwitchCommonTestCase, RandomPasswordTestCase(12, 2))
}

func TestAccAlibabacloudStackKVStoreInstance_cloudNative(t *testing.T) {
	var instance *r_kvstore.DBInstanceAttribute
	resourceId := "alibabacloudstack_kvstore_instance.default"
	ra := resourceAttrInit(resourceId, KVStoreInstanceCheckMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return &KvstoreService{testAccProvider.Meta().(*connectivity.AlibabacloudStackClient)}
	}, "DescribeKVstoreInstance")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()

	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testAccKVStoreCloudNative%d", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, testAccKVStoreInstanceCloudNativeDependence)
	ResourceTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t, resourceId)
		},
		IDRefreshName:     resourceId,
		Providers:         testAccProviders,
		ExternalProviders: testAccExternalProviders,
		CheckDestroy:      rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name":  "${var.name}",
					"instance_type":  "Redis",
					"engine_version": string(KVStore7Dot0),
					"deploy_mode":    "CloudNative",
					"instance_class": "${data.alibabacloudstack_kvstore_instance_classes.default.instance_classes.0.id}",
					"shard_count":    2,
					"replica_count":  1,
					"link_mode":      "proxy",
					"rw_split":       "close",
					"node_type":      "double",
					"password":       "${random_password.password.0.result}",
					"security_ips":   []string{"10.168.1.11", "10.168.1.12"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":  name,
						"engine_version": string(KVStore7Dot0),
						"deploy_mode":    "CloudNative",
						"shard_count":    "2",
						"replica_count":  "1",
						"link_mode":      "proxy",
						"rw_split":       "close",
						"node_type":      "double",
						"security_ips.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password": "${random_password.password.1.result}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "${var.name}_updated",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": name + "_updated",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"maintain_start_time": "02:00Z",
					"maintain_end_time":   "03:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"maintain_start_time": "02:00Z",
						"maintain_end_time":   "03:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.168.1.21", "10.168.1.22", "10.168.1.23"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips.#": "3",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password", "cpu_type", "deploy_mode", "link_mode", "rw_split", "replica_count", "instance_class"},
			},
		},
	})
}

// _cloudNative creates a classic-network instance, _cloudNativeVpc a VPC one and
// _cloudNativeMultiZone a multi-AZ one; together they cover every branch of the
// replica_count -> ReplicaCount/SlaveReplicaCount mapping in CreateInstance.
func TestAccAlibabacloudStackKVStoreInstance_cloudNativeVpc(t *testing.T) {
	var instance *r_kvstore.DBInstanceAttribute
	resourceId := "alibabacloudstack_kvstore_instance.default"
	ra := resourceAttrInit(resourceId, KVStoreInstanceCheckMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return &KvstoreService{testAccProvider.Meta().(*connectivity.AlibabacloudStackClient)}
	}, "DescribeKVstoreInstance")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()

	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testAccKVStoreCloudNativeVpc%d", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, testAccKVStoreInstanceCloudNativeVpcDependence)
	ResourceTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t, resourceId)
		},
		IDRefreshName:     resourceId,
		Providers:         testAccProviders,
		ExternalProviders: testAccExternalProviders,
		CheckDestroy:      rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name":  "${var.name}",
					"vswitch_id":     "${alibabacloudstack_vpc_vswitch.default.id}",
					"instance_type":  "Redis",
					"engine_version": string(KVStore7Dot0),
					"deploy_mode":    "CloudNative",
					"instance_class": "${data.alibabacloudstack_kvstore_instance_classes.default.instance_classes.0.id}",
					"shard_count":    2,
					"replica_count":  1,
					"link_mode":      "proxy",
					"rw_split":       "close",
					"node_type":      "double",
					"password":       "${random_password.password.0.result}",
					"security_ips":   []string{"10.168.1.11", "10.168.1.12"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":  name,
						"vswitch_id":     CHECKSET,
						"engine_version": string(KVStore7Dot0),
						"deploy_mode":    "CloudNative",
						"shard_count":    "2",
						"replica_count":  "1",
						"link_mode":      "proxy",
						"rw_split":       "close",
						"node_type":      "double",
						"security_ips.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password": "${random_password.password.1.result}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "${var.name}_updated",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": name + "_updated",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"maintain_start_time": "02:00Z",
					"maintain_end_time":   "03:00Z",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"maintain_start_time": "02:00Z",
						"maintain_end_time":   "03:00Z",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": []string{"10.168.1.21", "10.168.1.22", "10.168.1.23"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips.#": "3",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password", "cpu_type", "deploy_mode", "link_mode", "rw_split", "replica_count", "instance_class"},
			},
		},
	})
}

func TestAccAlibabacloudStackKVStoreInstance_cloudNativeMultiZone(t *testing.T) {
	var instance *r_kvstore.DBInstanceAttribute
	resourceId := "alibabacloudstack_kvstore_instance.default"
	ra := resourceAttrInit(resourceId, KVStoreInstanceCheckMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &instance, func() interface{} {
		return &KvstoreService{testAccProvider.Meta().(*connectivity.AlibabacloudStackClient)}
	}, "DescribeKVstoreInstance")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()

	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testAccKVStoreCloudNativeMultiZone%d", rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, testAccKVStoreInstanceCloudNativeMultiZoneDependence)
	ResourceTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t, resourceId)
		},
		IDRefreshName:     resourceId,
		Providers:         testAccProviders,
		ExternalProviders: testAccExternalProviders,
		CheckDestroy:      rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name":     "${var.name}",
					"vswitch_id":        "${alibabacloudstack_vpc_vswitch.default.id}",
					"instance_type":     "Redis",
					"engine_version":    string(KVStore7Dot0),
					"deploy_mode":       "CloudNative",
					"instance_class":    "${data.alibabacloudstack_kvstore_instance_classes.default.instance_classes.0.id}",
					"shard_count":       2,
					"replica_count":     1,
					"link_mode":         "proxy",
					"rw_split":          "close",
					"node_type":         "double",
					"zone_id":           "${data.alibabacloudstack_kvstore_zones.default.zones.0.multi_zone_ids[0]}",
					"secondary_zone_id": "${data.alibabacloudstack_kvstore_zones.default.zones.0.multi_zone_ids[1]}",
					"password":          "${random_password.password.0.result}",
					"security_ips":      []string{"10.168.1.11", "10.168.1.12"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":     name,
						"vswitch_id":        CHECKSET,
						"engine_version":    string(KVStore7Dot0),
						"deploy_mode":       "CloudNative",
						"shard_count":       "2",
						"replica_count":     "1",
						"link_mode":         "proxy",
						"rw_split":          "close",
						"node_type":         "double",
						"secondary_zone_id": CHECKSET,
						"security_ips.#":    "2",
					}),
				),
			},
		},
	})
}

func testAccKVStoreInstanceMultiZoneDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alibabacloudstack_kvstore_zones" "default" {
  multi = true
}

%s

resource "alibabacloudstack_vpc_vswitch" "default" {
  vswitch_name = "${var.name}_vsw"
  vpc_id = "${alibabacloudstack_vpc_vpc.default.id}"
  cidr_block = "172.16.1.0/24"
  zone_id = "${data.alibabacloudstack_kvstore_zones.default.zones.0.multi_zone_ids[0]}"
  lifecycle {
      ignore_changes = [
        tags
      ]
  }
}

%s

data "alibabacloudstack_kvstore_instance_classes" "default" {
  edition_type   = "enterprise"
  engine_version = "5.0"
  engine 		 = "Redis"
  sorted_by      = "Memory"
  architecture   = "cluster"
  memory         = 2
}

data "alibabacloudstack_kvstore_instance_classes" "update" {
  edition_type   = "enterprise"
  engine_version = "5.0"
  engine 		 = "Redis"
  sorted_by      = "Memory"
  architecture   = "cluster"
  memory         = 4
}
`, name, VpcCommonTestCase, RandomPasswordTestCase(12, 2))
}

func testAccKVStoreInstanceCloudNativeDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

%s

%s

data "alibabacloudstack_kvstore_instance_classes" "default" {
  engine         = "Redis"
  engine_version = "7.0"
  architecture   = "cluster"
  edition_type   = "enterprise"
  node_type      = "double"
  sorted_by      = "Memory"
}
`, name, DataZoneCommonTestCase, RandomPasswordTestCase(12, 2))
}

func testAccKVStoreInstanceCloudNativeVpcDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

%s

%s

data "alibabacloudstack_kvstore_instance_classes" "default" {
  engine         = "Redis"
  engine_version = "7.0"
  architecture   = "cluster"
  edition_type   = "enterprise"
  node_type      = "double"
  sorted_by      = "Memory"
}
`, name, VSwitchCommonTestCase, RandomPasswordTestCase(12, 2))
}

func testAccKVStoreInstanceCloudNativeMultiZoneDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alibabacloudstack_kvstore_zones" "default" {
  multi = true
}

%s

resource "alibabacloudstack_vpc_vswitch" "default" {
  vswitch_name = "${var.name}_vsw"
  vpc_id = "${alibabacloudstack_vpc_vpc.default.id}"
  cidr_block = "172.16.1.0/24"
  zone_id = "${data.alibabacloudstack_kvstore_zones.default.zones.0.multi_zone_ids[0]}"
  lifecycle {
      ignore_changes = [
        tags
      ]
  }
}

%s

data "alibabacloudstack_kvstore_instance_classes" "default" {
  engine         = "Redis"
  engine_version = "7.0"
  architecture   = "cluster"
  edition_type   = "enterprise"
  node_type      = "double"
  sorted_by      = "Memory"
}
`, name, VpcCommonTestCase, RandomPasswordTestCase(12, 2))
}
