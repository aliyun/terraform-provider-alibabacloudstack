package alibabacloudstack

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAlibabacloudStackAscmRole() *schema.Resource {
	resource := &schema.Resource{
		Schema: map[string]*schema.Schema{
			"role_name": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringLenBetween(2, 128),
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"organization_visibility": {
				Type:     schema.TypeString,
				Required: true,
			},
			"role_range": {
				Type:     schema.TypeString,
				Required: true,
			},
			"role_id": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"privileges": {
				Type:     schema.TypeSet,
				Required: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
				MinItems: 1,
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
	setResourceFunc(resource, resourceAlibabacloudStackAscmRoleCreate, resourceAlibabacloudStackAscmRoleRead, resourceAlibabacloudStackAscmRoleUpdate, resourceAlibabacloudStackAscmRoleDelete)
	return resource
}

func resourceAlibabacloudStackAscmRoleCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	ascmService := AscmService{client}
	name := d.Get("role_name").(string)
	description := d.Get("description").(string)
	roleRange := d.Get("role_range").(string)
	var privs []string
	if v, ok := d.GetOk("privileges"); ok {
		privs = expandStringList(v.(*schema.Set).List())
	}
	check, err := ascmService.DescribeAscmCustomRole(name)
	if err == nil {
		if len(check.Data) > 0 {
			return errmsgs.Error("role alreadyExist")
		}
	} else if !errmsgs.NotFoundError(err) {
		return errmsgs.WrapErrorf(err, errmsgs.DefaultErrorMsg, "alibabacloudstack_ascm_custom_role", "DescribeAscmCustomRole", errmsgs.AlibabacloudStackSdkGoERROR)
	}
	organizationVisibility := d.Get("organization_visibility").(string)
	if check == nil || len(check.Data) == 0 {
		request := client.NewCommonRequest("POST", "ascm", "2019-05-10", "CreateRole", "/ascm/auth/role/createRole")
		requestBody := map[string]interface{}{
			"roleName":               name,
			"description":            description,
			"roleRange":              roleRange,
			"organizationVisibility": organizationVisibility,
			"privileges":             privs,
		}
		bodyJSON, _ := json.Marshal(requestBody)
		request.Content = bodyJSON
		request.SetContentType("application/json")
		bresponse, err := client.ProcessCommonRequest(request)
		log.Printf("response of raw CreateRole: %s", bresponse.GetHttpContentString())
		if err != nil {
			if bresponse == nil {
				return errmsgs.WrapErrorf(err, "Process Common Request Failed")
			}
			errmsg := errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
			return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_ascm_custom_role", request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
		}
	}
	err = resource.Retry(1*time.Minute, func() *resource.RetryError {
		check, err = ascmService.DescribeAscmCustomRole(name)
		if err != nil {
			return resource.NonRetryableError(err)
		}
		return resource.RetryableError(err)
	})
	d.SetId(name + COLON_SEPARATED + fmt.Sprint(check.Data[0].ID))
	return nil
}

func resourceAlibabacloudStackAscmRoleUpdate(d *schema.ResourceData, meta interface{}) error {
	if d.IsNewResource() {
		return nil
	}

	noUpdateAllowedFields := []string{"organization_visibility", "role_range", "privileges"}
	if err := noUpdatesAllowedCheck(d, noUpdateAllowedFields); err != nil {
		return err
	}

	client := meta.(*connectivity.AlibabacloudStackClient)
	if d.HasChanges("role_name", "description") {
		requestBody := map[string]interface{}{
			"newRoleName":    d.Get("role_name"),
			"roleId":         d.Get("role_id"),
			"newDescription": d.Get("description"),
		}
		if _, err := client.DoTeaRequest("POST", "ascm", "2019-05-10", "UpdateRoleInfo", "/ascm/auth/role/updateRoleInfo", nil, nil, requestBody); err != nil {
			return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_ascm_custom_role", "UpdateRoleInfo", errmsgs.AlibabacloudStackSdkGoERROR)
		}
		d.SetId(fmt.Sprintf("%s:%d", d.Get("role_name"), d.Get("role_id")))
	}
	return nil
}

func resourceAlibabacloudStackAscmRoleRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	ascmService := AscmService{client}
	did := strings.Split(d.Id(), COLON_SEPARATED)

	// Primary: try GetRole for accurate end-state and enriched fields.
	role, err := ascmService.DescribeAscmRamRoleForRoleid(d.Id())
	if err == nil {
		// Rename drift detection.
		if role.RoleName != did[0] {
			d.SetId("")
			return nil
		}
		return setAscmCustomRoleFromGetRole(d, role)
	}

	// Only ascm.auth.EntityNotExist.Role means the role is truly gone.
	if errmsgs.IsExpectedErrors(err, "ascm.auth.EntityNotExist.Role") {
		d.SetId("")
		return nil
	}

	// Fallback: GetRole may not be registered on older environments.
	object, errFallback := ascmService.DescribeAscmCustomRole(d.Id())
	if errFallback != nil {
		if errmsgs.NotFoundError(errFallback) {
			d.SetId("")
			return nil
		}
		return errmsgs.WrapError(errFallback)
	}
	return setAscmCustomRoleFromListRoles(d, object)
}

func setAscmCustomRoleFromGetRole(d *schema.ResourceData, role *AscmRoleDataForGet) error {
	d.Set("role_name", role.RoleName)
	d.Set("organization_visibility", role.OrganizationVisibility)
	d.Set("role_id", role.Id)
	d.Set("description", role.Description)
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

func setAscmCustomRoleFromListRoles(d *schema.ResourceData, object *AscmCustomRole) error {
	if len(object.Data) == 0 {
		d.SetId("")
		return nil
	}
	role := object.Data[0]
	d.Set("role_name", role.RoleName)
	d.Set("organization_visibility", role.OrganizationVisibility)
	d.Set("role_id", role.ID)
	d.Set("description", role.Description)
	d.Set("role_range", role.RoleRange)
	d.Set("code", role.Code)
	d.Set("active", role.Active)
	d.Set("default", role.Default)
	d.Set("enable", role.Enable)
	d.Set("owner_organization_id", role.OwnerOrganizationID)
	d.Set("role_type", role.RoleType)
	d.Set("ram_role", role.RAMRole)
	// Fields only available via GetRole remain at zero values.
	d.Set("is_locked", false)
	d.Set("locked", false)
	d.Set("owner_organization_name", "")
	d.Set("ar_id", "")
	d.Set("privilege_details", make([]map[string]interface{}, 0))
	return nil
}

func resourceAlibabacloudStackAscmRoleDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	ascmService := AscmService{client}
	check, err := ascmService.DescribeAscmCustomRole(d.Id())
	did := strings.Split(d.Id(), COLON_SEPARATED)

	if err != nil {
		return errmsgs.WrapErrorf(err, errmsgs.DefaultErrorMsg, d.Id(), "IsRoleExist", errmsgs.AlibabacloudStackSdkGoERROR)
	}
	addDebug("IsCustomRoleExist", check, nil, map[string]string{"roleName": did[0]})
	err = resource.Retry(1*time.Minute, func() *resource.RetryError {
		request := client.NewCommonRequest("POST", "ascm", "2019-05-10", "RemoveRole", "/ascm/auth/role/removeRole")
		request.QueryParams["roleName"] = did[0]
		bresponse, err := client.ProcessCommonRequest(request)
		if err != nil {
			errmsg := errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
			return resource.RetryableError(errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_ascm_custom_role", "RemoveRole", errmsgs.AlibabacloudStackSdkGoERROR, errmsg))
		}
		_, err = ascmService.DescribeAscmCustomRole(d.Id())

		if err != nil {
			return resource.NonRetryableError(err)
		}
		return nil
	})
	return nil
}
