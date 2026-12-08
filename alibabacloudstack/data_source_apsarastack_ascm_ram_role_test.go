package alibabacloudstack

import (
	"fmt"
	"testing"
)

func TestAccAlibabacloudStackAscmRamRoleDataSource(t *testing.T) {
	rand := getAccTestRandInt(1000000, 9999999)
	resourceId := "data.alibabacloudstack_ascm_ram_role.default"
	name := fmt.Sprintf("tftestramrole%d", rand)

	testAccConfig := dataSourceTestAccConfigFunc(resourceId, name, dataSourceAscmRamRoleConfigDependence)

	existConf := dataSourceTestAccConfig{
		existConfig: testAccConfig(map[string]interface{}{
			"role_id": "${alibabacloudstack_ascm_ram_role.default.role_id}",
		}),
	}

	var existAscmRamRoleMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"role_name":               name,
			"role_id":                 CHECKSET,
			"role_type":               CHECKSET,
			"role_range":              CHECKSET,
			"code":                    CHECKSET,
			"active":                  CHECKSET,
			"default":                 CHECKSET,
			"enable":                  CHECKSET,
			"ram_role":                CHECKSET,
			"role_level":              CHECKSET,
			"organization_visibility": CHECKSET,
			"privileges.#":            CHECKSET,
		}
	}

	var fakeAscmRamRoleMapFunc = func(rand int) map[string]string {
		return map[string]string{}
	}

	var ascmRamRoleCheckInfo = dataSourceAttr{
		resourceId:   resourceId,
		existMapFunc: existAscmRamRoleMapFunc,
		fakeMapFunc:  fakeAscmRamRoleMapFunc,
	}
	ascmRamRoleCheckInfo.dataSourceTestCheck(t, rand, existConf)
}

func dataSourceAscmRamRoleConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alibabacloudstack_ascm_ram_role" "default" {
  role_name = var.name
  description = "TestingRam"
  organization_visibility = "organizationVisibility.global"
  role_range = "roleRange.userGroup"
}
`, name)
}
