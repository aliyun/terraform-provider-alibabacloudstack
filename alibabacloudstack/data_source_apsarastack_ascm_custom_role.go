package alibabacloudstack

import (
	"fmt"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceAlibabacloudStackAscmCustomRole() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlibabacloudStackAscmCustomRoleRead,
		Schema: map[string]*schema.Schema{
			"role_id": {
				Type:     schema.TypeInt,
				Required: true,
				ForceNew: true,
			},
			"role_name": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"description": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"organization_visibility": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"role_range": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"privileges": {
				Type:     schema.TypeList,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"code": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"active": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"default": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"enable": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"is_locked": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"locked": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"owner_organization_id": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"owner_organization_name": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"role_type": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"ar_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"ram_role": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"role_level": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"privilege_details": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"code": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"privilege_structures": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"code": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"name": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"privilege_groups": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"code": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"name": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"type": {
													Type:     schema.TypeString,
													Computed: true,
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func dataSourceAlibabacloudStackAscmCustomRoleRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	ascmService := AscmService{client}

	roleId := d.Get("role_id").(int)
	id := fmt.Sprintf(":%d", roleId)

	role, err := ascmService.DescribeAscmRamRoleForRoleid(id)
	if err != nil {
		if errmsgs.NotFoundError(err) {
			return errmsgs.WrapError(err)
		}
		return errmsgs.WrapError(err)
	}

	d.SetId(fmt.Sprintf("%s:%d", role.RoleName, role.Id))
	d.Set("role_id", role.Id)
	d.Set("role_name", role.RoleName)
	d.Set("description", role.Description)
	d.Set("organization_visibility", role.OrganizationVisibility)
	d.Set("role_range", role.RoleRange)
	d.Set("code", role.Code)
	d.Set("active", role.Active)
	d.Set("default", role.Default)
	d.Set("enable", role.Enable)
	d.Set("is_locked", role.IsLocked)
	d.Set("locked", role.Locked)
	d.Set("owner_organization_id", role.OwnerOrganizationId)
	d.Set("owner_organization_name", role.OwnerOrganizationName)
	d.Set("role_type", role.RoleType)
	d.Set("ar_id", role.ArId)
	d.Set("ram_role", role.RAMRole)
	d.Set("role_level", role.RoleLevel)

	privilegeCodes := make([]string, 0, len(role.Privileges))
	for _, p := range role.Privileges {
		privilegeCodes = append(privilegeCodes, p.Code)
	}
	d.Set("privileges", privilegeCodes)

	privilegeDetails := make([]map[string]interface{}, 0, len(role.Privileges))
	for _, p := range role.Privileges {
		privilegeMap := map[string]interface{}{
			"code": p.Code,
			"name": p.Name,
		}
		structures := make([]map[string]interface{}, 0, len(p.PrivilegeStructures))
		for _, s := range p.PrivilegeStructures {
			structureMap := map[string]interface{}{
				"code": s.Code,
				"name": s.Name,
			}
			groups := make([]map[string]interface{}, 0, len(s.PrivilegeGroups))
			for _, g := range s.PrivilegeGroups {
				groups = append(groups, map[string]interface{}{
					"code": g.Code,
					"name": g.Name,
					"type": g.Type,
				})
			}
			structureMap["privilege_groups"] = groups
			structures = append(structures, structureMap)
		}
		privilegeMap["privilege_structures"] = structures
		privilegeDetails = append(privilegeDetails, privilegeMap)
	}
	d.Set("privilege_details", privilegeDetails)
	return nil
}
