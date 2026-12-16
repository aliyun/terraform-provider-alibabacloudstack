package alibabacloudstack

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccAlibabacloudStackAistudioCodeRepo_basic(t *testing.T) {
	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testacc-aistudio-coderepo-%d", rand)
	var v map[string]interface{}
	resourceId := "alibabacloudstack_aistudio_code_repo.default"
	ra := resourceAttrInit(resourceId, aistudioCodeRepoBasicMap)
	serviceFunc := func() interface{} {
		return &AistudioService{testAccProvider.Meta().(*connectivity.AlibabacloudStackClient)}
	}
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribeAistudioCodeRepo")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, aistudioCodeRepoBasicdependence)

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
					"code_repo_name":   name,
					"code_repo_path":   "https://github.com/example/repo.git",
					"code_repo_source": "0",
					"description":      "test code repo created by terraform",
					"data_source":      "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"code_repo_name":   name,
						"code_repo_path":   "https://github.com/example/repo.git",
						"code_repo_source": "0",
						"description":      "test code repo created by terraform",
						"data_source":      "0",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"use_case_list",
					"storage_path",
					"code_repo_source",
					"code_repo_type",
				},
			},
		},
	})
}

// TestAccAlibabacloudStackAistudioCodeRepo_storagePath validates the
// storage_path field which is Optional and ForceNew.
func TestAccAlibabacloudStackAistudioCodeRepo_storagePath(t *testing.T) {
	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testacc-aistudio-coderepo-storage-%d", rand)
	var v map[string]interface{}
	resourceId := "alibabacloudstack_aistudio_code_repo.default"
	ra := resourceAttrInit(resourceId, aistudioCodeRepoBasicMap)
	serviceFunc := func() interface{} {
		return &AistudioService{testAccProvider.Meta().(*connectivity.AlibabacloudStackClient)}
	}
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribeAistudioCodeRepo")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, aistudioCodeRepoBasicdependence)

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
					"code_repo_name":   name,
					"code_repo_path":   "https://github.com/example/repo.git",
					"code_repo_source": "0",
					"description":      "test storage_path field",
					"data_source":      "0",
					"storage_path":     "/mnt/storage/code-repo",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"code_repo_name":   name,
						"code_repo_path":   "https://github.com/example/repo.git",
						"code_repo_source": "0",
						"description":      "test storage_path field",
						"data_source":      "0",
						"storage_path":     "/mnt/storage/code-repo",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"use_case_list",
					"storage_path",
					"code_repo_source",
					"code_repo_type",
				},
			},
		},
	})
}

// TestAccAlibabacloudStackAistudioCodeRepo_update validates the update
// behaviour of all mutable fields (description and use_case_list).
func TestAccAlibabacloudStackAistudioCodeRepo_update(t *testing.T) {
	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testacc-aistudio-coderepo-update-%d", rand)
	var v map[string]interface{}
	resourceId := "alibabacloudstack_aistudio_code_repo.default"
	ra := resourceAttrInit(resourceId, aistudioCodeRepoBasicMap)
	serviceFunc := func() interface{} {
		return &AistudioService{testAccProvider.Meta().(*connectivity.AlibabacloudStackClient)}
	}
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribeAistudioCodeRepo")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, aistudioCodeRepoBasicdependence)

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
					"code_repo_name":   name,
					"code_repo_path":   "https://github.com/example/repo.git",
					"code_repo_source": "0",
					"description":      "initial description",
					"data_source":      "0",
					"use_case_list":    TfRawString(`jsonencode(["training"])`),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"code_repo_name":   name,
						"code_repo_path":   "https://github.com/example/repo.git",
						"code_repo_source": "0",
						"description":      "initial description",
						"data_source":      "0",
						"use_case_list":    `["training"]`,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"code_repo_name":   name,
					"code_repo_path":   "https://github.com/example/repo.git",
					"code_repo_source": "0",
					"description":      "updated description",
					"data_source":      "0",
					"use_case_list":    TfRawString(`jsonencode(["training"])`),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"code_repo_name":   name,
						"code_repo_path":   "https://github.com/example/repo.git",
						"code_repo_source": "0",
						"description":      "updated description",
						"use_case_list":    `["training"]`,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"code_repo_name":   name,
					"code_repo_path":   "https://github.com/example/repo.git",
					"code_repo_source": "0",
					"description":      "updated description",
					"data_source":      "0",
					"use_case_list":    TfRawString(`jsonencode(["training","inference"])`),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"code_repo_name":   name,
						"code_repo_path":   "https://github.com/example/repo.git",
						"code_repo_source": "0",
						"description":      "updated description",
						"use_case_list":    `["training","inference"]`,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"code_repo_name":   name,
					"code_repo_path":   "https://github.com/example/repo.git",
					"code_repo_source": "0",
					"description":      "final description",
					"data_source":      "0",
					"use_case_list":    TfRawString(`jsonencode(["inference"])`),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"code_repo_name":   name,
						"code_repo_path":   "https://github.com/example/repo.git",
						"code_repo_source": "0",
						"description":      "final description",
						"use_case_list":    `["inference"]`,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"use_case_list",
					"storage_path",
					"code_repo_source",
					"code_repo_type",
				},
			},
		},
	})
}

// TestAccAlibabacloudStackAistudioCodeRepo_updateUseCaseListEmpty validates
// use_case_list transitions between empty and non-empty values.
func TestAccAlibabacloudStackAistudioCodeRepo_updateUseCaseListEmpty(t *testing.T) {
	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testacc-aistudio-coderepo-uc-empty-%d", rand)
	var v map[string]interface{}
	resourceId := "alibabacloudstack_aistudio_code_repo.default"
	ra := resourceAttrInit(resourceId, aistudioCodeRepoBasicMap)
	serviceFunc := func() interface{} {
		return &AistudioService{testAccProvider.Meta().(*connectivity.AlibabacloudStackClient)}
	}
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribeAistudioCodeRepo")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, aistudioCodeRepoBasicdependence)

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
					"code_repo_name":   name,
					"code_repo_path":   "https://github.com/example/repo.git",
					"code_repo_source": "0",
					"description":      "test use_case_list empty transition",
					"data_source":      "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"code_repo_name":   name,
						"code_repo_path":   "https://github.com/example/repo.git",
						"code_repo_source": "0",
						"description":      "test use_case_list empty transition",
						"data_source":      "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"code_repo_name":   name,
					"code_repo_path":   "https://github.com/example/repo.git",
					"code_repo_source": "0",
					"description":      "test use_case_list empty transition",
					"data_source":      "0",
					"use_case_list":    TfRawString(`jsonencode(["training"])`),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"code_repo_name":   name,
						"code_repo_path":   "https://github.com/example/repo.git",
						"code_repo_source": "0",
						"use_case_list":    `["training"]`,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"code_repo_name":   name,
					"code_repo_path":   "https://github.com/example/repo.git",
					"code_repo_source": "0",
					"description":      "test use_case_list empty transition",
					"data_source":      "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"code_repo_name":   name,
						"code_repo_path":   "https://github.com/example/repo.git",
						"code_repo_source": "0",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"use_case_list",
					"storage_path",
					"code_repo_source",
					"code_repo_type",
				},
			},
		},
	})
}

// TestAccAlibabacloudStackAistudioCodeRepo_updateDescription validates
// description transitions including empty values.
func TestAccAlibabacloudStackAistudioCodeRepo_updateDescription(t *testing.T) {
	rand := getAccTestRandInt(10000, 99999)
	name := fmt.Sprintf("tf-testacc-aistudio-coderepo-desc-%d", rand)
	var v map[string]interface{}
	resourceId := "alibabacloudstack_aistudio_code_repo.default"
	ra := resourceAttrInit(resourceId, aistudioCodeRepoBasicMap)
	serviceFunc := func() interface{} {
		return &AistudioService{testAccProvider.Meta().(*connectivity.AlibabacloudStackClient)}
	}
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribeAistudioCodeRepo")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, aistudioCodeRepoBasicdependence)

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
					"code_repo_name":   name,
					"code_repo_path":   "https://github.com/example/repo.git",
					"code_repo_source": "0",
					"description":      "before update",
					"data_source":      "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"code_repo_name":   name,
						"code_repo_path":   "https://github.com/example/repo.git",
						"code_repo_source": "0",
						"description":      "before update",
						"data_source":      "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"code_repo_name":   name,
					"code_repo_path":   "https://github.com/example/repo.git",
					"code_repo_source": "0",
					"description":      "after update",
					"data_source":      "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"code_repo_name":   name,
						"code_repo_path":   "https://github.com/example/repo.git",
						"code_repo_source": "0",
						"description":      "after update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"code_repo_name":   name,
					"code_repo_path":   "https://github.com/example/repo.git",
					"code_repo_source": "0",
					"description":      "",
					"data_source":      "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"code_repo_name":   name,
						"code_repo_path":   "https://github.com/example/repo.git",
						"code_repo_source": "0",
						"description":      "",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"use_case_list",
					"storage_path",
					"code_repo_source",
					"code_repo_type",
				},
			},
		},
	})
}

var aistudioCodeRepoBasicMap = map[string]string{
	"code_repo_id": CHECKSET,
}

func aistudioCodeRepoBasicdependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}
`, name)
}
