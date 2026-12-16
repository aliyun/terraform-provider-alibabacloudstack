package alibabacloudstack

import (
	"fmt"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func init() {
	resource.AddTestSweepers("alibabacloudstack_aistudio_image", &resource.Sweeper{
		Name: "alibabacloudstack_aistudio_image",
		F: func(region string) error {
			return SweeperFunc(
				sweeperEntry{fn: testSweepAistudioImage, precise: []string{"tf-testacc-aistudio-image"}, broad: broadPrefixes, fatal: true},
			)
		},
	})
}

func testSweepAistudioImage(prefixes []string) error {
	rawClient, err := sharedClientForRegion("")
	if err != nil {
		return errmsgs.WrapErrorf(err, "error getting alibabacloudstack client.")
	}
	aistudioService := AistudioService{rawClient.(*connectivity.AlibabacloudStackClient)}

	type shell struct{ id, name string }
	var shells []shell

	for page := 1; ; page++ {
		resp, err := aistudioService.ListAistudioImages(map[string]interface{}{
			"pageIndex": page,
			"pageSize":  100,
		})
		if err != nil {
			log.Printf("[ERROR] Failed to retrieve aistudio images on page %d: %s", page, err)
			break
		}
		items, _ := resp["data"].([]interface{})
		if len(items) == 0 {
			break
		}
		for _, item := range items {
			object, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			imageId, _ := object["imageId"].(string)
			name := fmt.Sprint(object["imageName"])
			if imageId == "" || mustToInt(object["imageVersionCount"]) != 0 {
				continue
			}
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
					shells = append(shells, shell{id: imageId, name: name})
					break
				}
			}
		}
		if page*100 >= mustToInt(resp["totalCount"]) {
			break
		}
	}

	log.Printf("[INFO] Found %d empty aistudio image collections to sweep", len(shells))
	for _, s := range shells {
		time.Sleep(time.Duration(400) * time.Millisecond)
		log.Printf("[INFO] delete empty aistudio image collection: %s (%s)", s.name, s.id)
		if err := aistudioService.DeleteAistudioImageCollection(s.id); err != nil {
			log.Printf("[ERROR] Failed to delete aistudio image (%s): %s", s.name, err)
		}
	}
	return nil
}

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
					"image_name": name,
					"image_desc": "test image created by terraform",
					"frame_work": 1,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"image_name":          name,
						"image_desc":          "test image created by terraform",
						"frame_work":          "1",
						"image_version_count": "0",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAlibabacloudStackAistudioImage_acr covers the collection-scoped tag
// attributes. The image registry location (namespace/repo/tag/address) is no
// longer part of this resource: it belongs to a single version and is configured
// on alibabacloudstack_aistudio_image_version instead.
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
					"image_name":            name,
					"image_desc":            "test image with collection tags",
					"frame_work":            1,
					"use_case_list":         TfRawString(`jsonencode(["inference","training"])`),
					"gpu_manufacturer_list": TfRawString(`jsonencode(["NVIDIA"])`),
					"archs":                 TfRawString(`jsonencode(["AMD64"])`),
					"image_usage":           TfRawString(`jsonencode(["training"])`),
					"image_usage_label":     TfRawString(`jsonencode(["label-x"])`),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"image_name":            name,
						"image_desc":            "test image with collection tags",
						"frame_work":            "1",
						"use_case_list":         `["inference","training"]`,
						"gpu_manufacturer_list": `["NVIDIA"]`,
						"archs":                 `["AMD64"]`,
						"image_usage":           `["training"]`,
						"image_usage_label":     `["label-x"]`,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// Asserting the new values alone cannot detect a regression back to ForceNew:
// a recreated collection settles the same values too, hence checkSameId below.
func TestAccAlibabacloudStackAistudioImage_update(t *testing.T) {
	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testacc-aistudio-image-up-%d", rand)
	renamed := fmt.Sprintf("tf-testacc-aistudio-image-upd-%d", rand)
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

	var createdId string
	recordId := resource.TestCheckFunc(func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("aistudio image %s missing from state", resourceId)
		}
		createdId = rs.Primary.ID
		return nil
	})
	checkSameId := resource.TestCheckFunc(func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("aistudio image %s missing from state", resourceId)
		}
		if createdId == "" {
			return fmt.Errorf("collection id was never recorded in the first step")
		}
		if rs.Primary.ID != createdId {
			return fmt.Errorf("aistudio image got recreated on update: %s -> %s", createdId, rs.Primary.ID)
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
					"image_name":    name,
					"image_desc":    "before update",
					"frame_work":    1,
					"use_case_list": TfRawString(`jsonencode(["inference"])`),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"image_name":          name,
						"image_desc":          "before update",
						"frame_work":          "1",
						"use_case_list":       `["inference"]`,
						"image_version_count": "0",
					}),
					recordId,
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"image_name":    renamed,
					"image_desc":    "after update",
					"frame_work":    1,
					"use_case_list": TfRawString(`jsonencode(["inference","training"])`),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"image_name":          renamed,
						"image_desc":          "after update",
						"frame_work":          "1",
						"use_case_list":       `["inference","training"]`,
						"image_version_count": "0",
					}),
					checkSameId,
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"use_case_list": REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"image_name":          renamed,
						"image_desc":          "after update",
						"frame_work":          "1",
						"use_case_list":       "",
						"image_version_count": "0",
					}),
					checkSameId,
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

var aistudioImageBasicMap = map[string]string{
	"image_id":   CHECKSET,
	"region_id":  CHECKSET,
	"aliyun_uid": CHECKSET,
}

func aistudioImageBasicdependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}
`, name)
}
