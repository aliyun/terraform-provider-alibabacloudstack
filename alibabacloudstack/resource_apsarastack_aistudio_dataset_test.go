package alibabacloudstack

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccAlibabacloudStackAistudioDataset_basic(t *testing.T) {
	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testacc-aistudio-ds-%d", rand)
	var v map[string]interface{}
	resourceId := "alibabacloudstack_aistudio_dataset.default"
	ra := resourceAttrInit(resourceId, aistudioDatasetBasicMap)
	serviceFunc := func() interface{} {
		return &AistudioService{testAccProvider.Meta().(*connectivity.AlibabacloudStackClient)}
	}
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribeAistudioDataset")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, aistudioDatasetBasicDependence)

	ResourceTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t, resourceId)
		},
		Providers:    testAccProviders,
		CheckDestroy: rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"dataset_name":         name,
					"dataset_description":  "test dataset created by terraform",
					"data_source":          0,
					"data_type":            1,
					"dataset_type":         0,
					"data_path":            "oss://my-bucket/datasets/tf-test/",
					"source_type":          1,
					"version_description":  "initial version",
					"data_process_options": "{}",
					"source_info":          TfRawString(`"{\"fileFormat\":\"jsonl\"}"`),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"dataset_name":         name,
						"dataset_description":  "test dataset created by terraform",
						"data_source":          "0",
						"data_type":            "1",
						"dataset_type":         "0",
						"data_path":            "oss://my-bucket/datasets/tf-test/",
						"source_type":          "1",
						"version_description":  "initial version",
						"data_process_options": "{}",
						"source_info":          "{\"fileFormat\":\"jsonl\"}",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"data_path", "data_type", "dataset_type", "source_type", "is_directory", "data_process_options", "source_info", "version_description", "dataset_version"},
			},
		},
	})
}

func TestAccAlibabacloudStackAistudioDataset_Update(t *testing.T) {
	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testacc-aistudio-ds-%d", rand)
	var v map[string]interface{}
	resourceId := "alibabacloudstack_aistudio_dataset.default"
	ra := resourceAttrInit(resourceId, aistudioDatasetBasicMap)
	serviceFunc := func() interface{} {
		return &AistudioService{testAccProvider.Meta().(*connectivity.AlibabacloudStackClient)}
	}
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribeAistudioDataset")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, aistudioDatasetBasicDependence)

	ResourceTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t, resourceId)
		},
		Providers:    testAccProviders,
		CheckDestroy: rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"dataset_name":        name,
					"dataset_description": "test dataset created by terraform",
					"data_source":         0,
					"data_type":           1,
					"dataset_type":        0,
					"data_path":           "oss://my-bucket/datasets/tf-test/",
					"source_type":         1,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"dataset_name":        name,
						"dataset_description": "test dataset created by terraform",
						"data_source":         "0",
						"data_type":           "1",
						"dataset_type":        "0",
						"data_path":           "oss://my-bucket/datasets/tf-test/",
						"source_type":         "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"dataset_name":        name + "-updated",
					"dataset_description": "updated description",
					"data_source":         0,
					"data_type":           1,
					"dataset_type":        0,
					"data_path":           "oss://my-bucket/datasets/tf-test/",
					"source_type":         1,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"dataset_name":        name + "-updated",
						"dataset_description": "updated description",
						"data_source":         "0",
						"data_type":           "1",
						"dataset_type":        "0",
						"data_path":           "oss://my-bucket/datasets/tf-test/",
						"source_type":         "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"dataset_name":        name + "-updated",
					"dataset_description": "updated description",
					"data_source":         0,
					"data_type":           1,
					"dataset_type":        1,
					"data_path":           "oss://my-bucket/datasets/tf-test/",
					"source_type":         1,
					"dataset_version":     "v1",
					"version_description": "second version description",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"dataset_name":        name + "-updated",
						"dataset_description": "updated description",
						"dataset_type":        "1",
						"dataset_version":     "v1",
						"version_description": "second version description",
					}),
				),
			},
		},
	})
}

var aistudioDatasetBasicMap = map[string]string{
	"dataset_id":         CHECKSET,
	"region_id":          CHECKSET,
	"latest_version":     CHECKSET,
	"version_count":      CHECKSET,
	"dataset_gmt_create": CHECKSET,
	"gmt_modified":       CHECKSET,
	"aliyun_uid":         CHECKSET,
}

func aistudioDatasetBasicDependence(name string) string {
	return ""
}
