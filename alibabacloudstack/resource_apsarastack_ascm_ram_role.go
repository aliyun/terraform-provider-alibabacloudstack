package alibabacloudstack

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAlibabacloudStackAscmRamRole() *schema.Resource {
	resource := &schema.Resource{
		Schema: map[string]*schema.Schema{
			"role_name": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringLenBetween(2, 128),
			},
			"assume_role_policy_document": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"organization_visibility": {
				Type:     schema.TypeString,
				Required: true,
				DiffSuppressFunc: func(k, oldValue, newValue string, d *schema.ResourceData) bool {
					oldValue = strings.TrimPrefix(oldValue, "organizationVisibility.")
					newValue = strings.TrimPrefix(newValue, "organizationVisibility.")
					return oldValue == newValue
				},
				DiffSuppressOnRefresh: true,
			},
			"role_id": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"role_range": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"roleRange.orgAndSubOrgs", "roleRange.allOrganizations", "roleRange.userGroup", "roleRange.rawRamRole"}, false),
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
			"privileges": {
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
	setResourceFunc(resource, resourceAlibabacloudStackAscmRamRoleCreate, resourceAlibabacloudStackAscmRamRoleRead, resourceAlibabacloudStackAscmRamRoleUpdate, resourceAlibabacloudStackAscmRamRoleDelete)
	return resource
}

func resourceAlibabacloudStackAscmRamRoleCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	ascmService := AscmService{client}
	name := d.Get("role_name").(string)
	description := d.Get("description").(string)
	rolerange := d.Get("role_range").(string)
	organizationvisibility := d.Get("organization_visibility").(string)
	assumeRolePolicyDocument := d.Get("assume_role_policy_document").(string)

	// D2: rawRamRole requires assume_role_policy_document in valid JSON format.
	// API doc example: {"Version":"1","Statement":[{"Action":"sts:AssumeRole","Effect":"Allow",
	//   "Principal":{"Service":["dms.aliyuncs.com"],"RAM":["acs:ram::xxx:root"]}}]}
	if rolerange == "roleRange.rawRamRole" {
		if assumeRolePolicyDocument == "" {
			return fmt.Errorf("assume_role_policy_document is required when role_range is roleRange.rawRamRole; " +
				"expected format: {\"Version\":\"1\",\"Statement\":[{\"Action\":\"sts:AssumeRole\"," +
				"\"Effect\":\"Allow\",\"Principal\":{\"RAM\":[\"acs:ram::<accountId>:root\"]}}]}")
		}
		var js json.RawMessage
		if err := json.Unmarshal([]byte(assumeRolePolicyDocument), &js); err != nil {
			return fmt.Errorf("assume_role_policy_document must be valid JSON: %v", err)
		}
	}

	_, err := ascmService.DescribeAscmRamRole(name)
	if err == nil {
		return errmsgs.Error("role alreadyExist")
	} else if !errmsgs.NotFoundError(err) {
		return errmsgs.WrapErrorf(err, errmsgs.DefaultErrorMsg, "alibabacloudstack_ascm_ram_role", "DescribeAscmRamRole", errmsgs.AlibabacloudStackSdkGoERROR)
	}

	// API doc: POST /ascm/auth/role/createRole, all params in Body (not QueryParams)
	requestBody := map[string]interface{}{
		"roleName":               name,
		"description":            description,
		"roleRange":              rolerange,
		"organizationVisibility": organizationvisibility,
	}
	if assumeRolePolicyDocument != "" {
		requestBody["assumeRolePolicyDocument"] = assumeRolePolicyDocument
	}
	bresponse, err := client.DoTeaRequest("POST", "ascm", "2019-05-10", "CreateRole", "/ascm/auth/role/createRole", nil, nil, requestBody)
	addDebug("CreateRole", bresponse, requestBody, nil)
	if err != nil {
		return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_ascm_ram_role", "CreateRole", errmsgs.AlibabacloudStackSdkGoERROR)
	}

	// Parse response to get role ID
	if data, ok := bresponse["data"].(map[string]interface{}); ok {
		if id, ok := data["id"].(float64); ok {
			d.SetId(name + COLON_SEPARATED + fmt.Sprint(int(id)))
			return nil
		}
	}
	// Fallback: try JSON unmarshal
	respBytes, _ := json.Marshal(bresponse)
	resp := CreateAscmRolesResponse{}
	if err := json.Unmarshal(respBytes, &resp); err != nil {
		return errmsgs.WrapErrorf(err, "failed to parse CreateRole response")
	}
	d.SetId(name + COLON_SEPARATED + fmt.Sprint(resp.Data.ID))
	return nil
}

func resourceAlibabacloudStackAscmRamRoleRead(d *schema.ResourceData, meta interface{}) error {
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
		return setAscmRamRoleFromGetRole(d, role)
	}

	// Only ascm.auth.EntityNotExist.Role means the role is truly gone.
	if errmsgs.IsExpectedErrors(err, "ascm.auth.EntityNotExist.Role") {
		d.SetId("")
		return nil
	}

	// Fallback: GetRole may not be registered on older environments
	// (v3.16.x / v3.18.0~3.18.3). Use ListRoles to maintain compatibility.
	object, errFallback := ascmService.DescribeAscmRamRole(d.Id())
	if errFallback != nil {
		if errmsgs.NotFoundError(errFallback) {
			d.SetId("")
			return nil
		}
		return errmsgs.WrapError(errFallback)
	}
	return setAscmRamRoleFromListRoles(d, object)
}

func setAscmRamRoleFromGetRole(d *schema.ResourceData, role *AscmRoleDataForGet) error {
	organizationVisibility := role.OrganizationVisibility
	if strings.Contains(organizationVisibility, "organizationVisibility.") {
		organizationVisibility = strings.TrimPrefix(organizationVisibility, "organizationVisibility.")
	}
	d.Set("role_name", role.RoleName)
	d.Set("organization_visibility", organizationVisibility)
	d.Set("role_id", role.Id)
	d.Set("role_range", role.RoleRange)
	d.Set("assume_role_policy_document", role.AssumeRolePolicyDocument)
	d.Set("description", role.Description)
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

	privileges := make([]map[string]interface{}, 0, len(role.Privileges))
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
		privileges = append(privileges, privilegeMap)
	}
	d.Set("privileges", privileges)
	return nil
}

func setAscmRamRoleFromListRoles(d *schema.ResourceData, object *AscmRoleData) error {
	organizationVisibility := object.OrganizationVisibility
	if strings.Contains(organizationVisibility, "organizationVisibility.") {
		organizationVisibility = strings.TrimPrefix(organizationVisibility, "organizationVisibility.")
	}
	d.Set("role_name", object.RoleName)
	d.Set("organization_visibility", organizationVisibility)
	d.Set("role_id", object.ID)
	d.Set("role_range", object.RoleRange)
	if object.AssumeRolePolicyDocument != "" {
		d.Set("assume_role_policy_document", object.AssumeRolePolicyDocument)
	}
	d.Set("description", object.Description)
	d.Set("code", object.Code)
	d.Set("active", object.Active)
	d.Set("default", object.Default)
	d.Set("enable", object.Enable)
	d.Set("owner_organization_id", object.OwnerOrganizationID)
	d.Set("role_type", object.RoleType)
	d.Set("ram_role", object.RAMRole)
	// Fields only available via GetRole remain at zero values.
	d.Set("is_locked", false)
	d.Set("locked", false)
	d.Set("owner_organization_name", "")
	d.Set("ar_id", "")
	d.Set("privileges", make([]map[string]interface{}, 0))
	return nil
}

func resourceAlibabacloudStackAscmRamRoleUpdate(d *schema.ResourceData, meta interface{}) error {
	if d.IsNewResource() {
		return nil
	}

	noUpdateAllowedFields := []string{"organization_visibility", "role_range"}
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
			return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_ascm_ram_role", "UpdateRoleInfo", errmsgs.AlibabacloudStackSdkGoERROR)
		}
		d.SetId(fmt.Sprintf("%s:%d", d.Get("role_name"), d.Get("role_id")))
	}
	return nil
}

func resourceAlibabacloudStackAscmRamRoleDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	ascmService := AscmService{client}
	_, err := ascmService.DescribeAscmRamRole(d.Id())
	if errmsgs.NotFoundError(err) {
		return nil
	}
	did := strings.Split(d.Id(), COLON_SEPARATED)

	if err != nil {
		return errmsgs.WrapErrorf(err, errmsgs.DefaultErrorMsg, d.Id(), "IsRamRoleExist", errmsgs.AlibabacloudStackSdkGoERROR)
	}
	err = resource.Retry(1*time.Minute, func() *resource.RetryError {
		request := client.NewCommonRequest("POST", "ascm", "2019-05-10", "RemoveRole", "/ascm/auth/role/removeRole")
		request.QueryParams["roleName"] = did[0]

		bresponse, err := client.ProcessCommonRequest(request)
		addDebug("RemoveRole", bresponse, request, request.QueryParams)
		if err != nil {
			if bresponse == nil {
				return resource.NonRetryableError(errmsgs.WrapErrorf(err, "Process Common Request Failed"))
			}
			errmsg := errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
			return resource.NonRetryableError(errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_ascm_ram_role", request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg))
		}

		return nil
	})
	if err != nil && !errmsgs.NotFoundError(err) {
		return errmsgs.WrapErrorf(err, errmsgs.DefaultErrorMsg, d.Id(), "RemoveRole", errmsgs.AlibabacloudStackSdkGoERROR)
	}
	return nil
}
