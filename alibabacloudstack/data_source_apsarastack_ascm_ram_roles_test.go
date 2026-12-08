package alibabacloudstack

import (
	"fmt"
	"testing"
)

func TestAccAlibabacloudStackAscmRamRolesDataSource(t *testing.T) {
	rand := getAccTestRandInt(1000000, 9999999)
	resourceId := "data.alibabacloudstack_ascm_roles.default"
	name := fmt.Sprintf("tftestrole%d", rand)

	testAccConfig := dataSourceTestAccConfigFunc(resourceId, name, dataSourceAscmRamRolesConfigDependence)

	nameRegexConf := dataSourceTestAccConfig{
		existConfig: testAccConfig(map[string]interface{}{
			"name_regex": "${alibabacloudstack_ascm_ram_role.default.role_name}",
		}),
		fakeConfig: testAccConfig(map[string]interface{}{
			"name_regex": "${alibabacloudstack_ascm_ram_role.default.role_name}-fake",
		}),
	}

	idConf := dataSourceTestAccConfig{
		existConfig: testAccConfig(map[string]interface{}{
			"id": "${alibabacloudstack_ascm_ram_role.default.role_id}",
		}),
		fakeConfig: testAccConfig(map[string]interface{}{
			"id": "${alibabacloudstack_ascm_ram_role.default.role_id}1",
		}),
	}
	idsConf := dataSourceTestAccConfig{
		existConfig: testAccConfig(map[string]interface{}{
			"ids": []string{"${alibabacloudstack_ascm_ram_role.default.id}"},
		}),
		fakeConfig: testAccConfig(map[string]interface{}{
			"ids": []string{"${alibabacloudstack_ascm_ram_role.default.id}-fake"},
		}),
	}

	allConf := dataSourceTestAccConfig{
		existConfig: testAccConfig(map[string]interface{}{
			"ids":         []string{"${alibabacloudstack_ascm_ram_role.default.id}"},
			"name_regex":  "${alibabacloudstack_ascm_ram_role.default.role_name}",
			"description": "TestingRam",
			"role_type":   "ROLETYPE_RAM",
		}),
		fakeConfig: testAccConfig(map[string]interface{}{
			"ids":        []string{"${alibabacloudstack_ascm_ram_role.default.id}-fake"},
			"name_regex": "${alibabacloudstack_ascm_ram_role.default.role_name}-fake",
		}),
	}

	getRoleAvailable := isGetRoleAvailable(t)
	var existAscmRamRolesMapFunc = func(rand int) map[string]string {
		m := map[string]string{
			"ids.#":                           "1",
			"roles.#":                         "1",
			"roles.0.id":                      CHECKSET,
			"roles.0.name":                    name,
			"roles.0.description":             "TestingRam",
			"roles.0.role_type":               "ROLETYPE_RAM",
			"roles.0.role_range":              "roleRange.userGroup",
			"roles.0.ram_role":                "true",
			"roles.0.enable":                  "true",
			"roles.0.active":                  "true",
			"roles.0.default":                 "false",
			"roles.0.code":                    CHECKSET,
			"roles.0.owner_organization_id":   CHECKSET,
			"roles.0.owner_organization_name": CHECKSET,
			"roles.0.organization_visibility": CHECKSET,
			"roles.0.is_locked":               "false",
			"roles.0.locked":                  "false",
			"roles.0.ar_id":                   CHECKSET,
			"roles.0.privileges.#":            CHECKSET,
		}
		if !getRoleAvailable {
			m["roles.0.owner_organization_name"] = ""
			m["roles.0.ar_id"] = ""
		}
		return m
	}

	var fakeAscmRamRolesMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":   "0",
			"roles.#": "0",
		}
	}

	var ascmRamRolesCheckInfo = dataSourceAttr{
		resourceId:   resourceId,
		existMapFunc: existAscmRamRolesMapFunc,
		fakeMapFunc:  fakeAscmRamRolesMapFunc,
	}
	ascmRamRolesCheckInfo.dataSourceTestCheck(t, rand, nameRegexConf, idConf, idsConf, allConf)
}

func dataSourceAscmRamRolesConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alibabacloudstack_ascm_ram_role" "default" {
  role_name = var.name
  description = "TestingRam"
  organization_visibility = "global"
  role_range = "roleRange.userGroup"
}
`, name)
}
