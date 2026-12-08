package alibabacloudstack

import (
	"fmt"
	"log"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/vpc"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAlibabacloudStackSwitch() *schema.Resource {
	resource := &schema.Resource{
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(10 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"availability_zone": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				Deprecated:    "Field 'availability_zone' is deprecated and will be removed in a future release. Please use new field 'zone_id' instead.",
				ConflictsWith: []string{"zone_id"},
			},
			"zone_id": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"availability_zone"},
			},
			"vpc_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"is_cgw": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"cidr_block": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validateSwitchCIDRNetworkAddress,
			},
			"enable_ipv6": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"ipv6_cidr_block": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				Deprecated:    "Field 'name' is deprecated and will be removed in a future release. Please use 'vswitch_name' instead.",
				ConflictsWith: []string{"vswitch_name"},
			},
			"vswitch_name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"name"},
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"tags": tagsSchema(),
		},
	}
	setResourceFunc(resource, resourceAlibabacloudStackSwitchCreate, resourceAlibabacloudStackSwitchRead, resourceAlibabacloudStackSwitchUpdate, resourceAlibabacloudStackSwitchDelete)
	return resource
}

func resourceAlibabacloudStackSwitchCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	vpcService := VpcService{client}

	log.Printf("[DEBUG] alibabacloud_vswitch ipv6CidrBlock: %s", d.Get("ipv6_cidr_block").(string))

	// Build request query parameters
	reqQuery := map[string]interface{}{
		"VpcId":     Trim(d.Get("vpc_id").(string)),
		"CidrBlock": Trim(d.Get("cidr_block").(string)),
	}

	if d.Get("enable_ipv6").(bool) {
		reqQuery["Ipv6CidrBlock"] = 0
	}
	if d.Get("is_cgw").(bool) {
		reqQuery["IsCgw"] = true
	}

	if v, ok := connectivity.GetResourceDataOk(d, "zone_id", "availability_zone"); ok && v.(string) != "" {
		reqQuery["ZoneId"] = v.(string)
	}

	if v, ok := connectivity.GetResourceDataOk(d, "vswitch_name", "name"); ok && v.(string) != "" {
		reqQuery["VSwitchName"] = v.(string)
	}

	if v, ok := d.GetOk("description"); ok && v != "" {
		reqQuery["Description"] = v.(string)
	}

	if err := resource.Retry(1*time.Minute, func() *resource.RetryError {
		response, err := client.DoTeaRequest("POST", "VPC", "2016-04-28", "CreateVSwitch", "", nil, reqQuery, nil)
		if err != nil {
			if errmsgs.IsExpectedErrors(err, "TaskConflict", "UnknownError", "InvalidStatus.RouteEntry", errmsgs.Throttling, "OperationFailed.IdempotentTokenProcessing") {
				time.Sleep(5 * time.Second)
				return resource.RetryableError(err)
			}
			return resource.NonRetryableError(errmsgs.WrapErrorf(err, errmsgs.DefaultErrorMsg, "alibabacloudstack_vswitch", "CreateVSwitch", errmsgs.AlibabacloudStackSdkGoERROR))
		}
		vswitchId, _ := response["VSwitchId"].(string)
		log.Printf("Vswitch response VSwitchId: %s", vswitchId)
		d.SetId(vswitchId)
		return nil
	}); err != nil {
		return err
	}

	stateConf := BuildStateConf([]string{}, []string{"Available"}, d.Timeout(schema.TimeoutCreate), 3*time.Second, vpcService.VSwitchStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errmsgs.WrapErrorf(err, errmsgs.IdMsg, d.Id())
	}
	return nil
}

func resourceAlibabacloudStackSwitchRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	vpcService := VpcService{client}
	vswitch, err := vpcService.DescribeVSwitch(d.Id())
	if err != nil {
		if errmsgs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errmsgs.WrapError(err)
	}

	connectivity.SetResourceData(d, vswitch.ZoneId, "zone_id", "availability_zone")
	d.Set("vpc_id", vswitch.VpcId)
	d.Set("cidr_block", vswitch.CidrBlock)
	d.Set("ipv6_cidr_block", vswitch.Ipv6CidrBlock)
	if vswitch.Ipv6CidrBlock != "" {
		d.Set("enable_ipv6", true)
	} else {
		d.Set("enable_ipv6", false)
	}
	connectivity.SetResourceData(d, vswitch.VSwitchName, "vswitch_name", "name")
	listTagResourcesObject, err := vpcService.ListTagResources(d.Id(), "vswitch")
	if err == nil {
		d.Set("tags", tagsToMap(listTagResourcesObject))
	}
	d.Set("description", vswitch.Description)
	// is_cgw exists only in the raw response (the SDK struct does not model this field), so it is a supplementary read back;
	// if this extra query fails, keep the existing value in state and do not abort the whole Read because of it.
	rawVswitch, err := vpcService.DescribeVSwitchWithTeadsl(d.Id())
	if err == nil {
		d.Set("is_cgw", fmt.Sprint(rawVswitch["IsCgw"]) == "true")
	} else {
		log.Printf("[WARN] DescribeVSwitchWithTeadsl(%s) failed, keeping is_cgw from state: %v", d.Id(), err)
	}
	return nil
}

func resourceAlibabacloudStackSwitchUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	vpcService := VpcService{client}

	if d.HasChange("tags") {
		if err := vpcService.SetResourceTags(d, "vswitch"); err != nil {
			return errmsgs.WrapError(err)
		}
	}

	if d.IsNewResource() {
		return nil
	}

	update := false
	request := vpc.CreateModifyVSwitchAttributeRequest()
	client.InitRpcRequest(*request.RpcRequest)
	request.VSwitchId = d.Id()

	if d.HasChanges("vswitch_name", "name") {
		request.VSwitchName = connectivity.GetResourceData(d, "vswitch_name", "name").(string)
		update = true
	}

	if d.HasChange("description") {
		request.Description = d.Get("description").(string)
		update = true
	}

	if d.HasChange("enable_ipv6") {
		update = true
		if d.Get("enable_ipv6").(bool) {
			request.Ipv6CidrBlock = "0"
		} else {
			request.EnableIPv6 = "false"
		}
	}

	if update {
		raw, err := client.WithVpcClient(func(vpcClient *vpc.Client) (interface{}, error) {
			return vpcClient.ModifyVSwitchAttribute(request)
		})
		if err != nil {
			errmsg := ""
			if bresponse, ok := raw.(*vpc.ModifyVSwitchAttributeResponse); ok {
				errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
			}
			return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, d.Id(), request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
		}
		addDebug(request.GetActionName(), raw, request.RpcRequest, request)
	}
	return nil
}

func resourceAlibabacloudStackSwitchDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	vpcService := VpcService{client}

	request := vpc.CreateDeleteVSwitchRequest()
	client.InitRpcRequest(*request.RpcRequest)
	request.VSwitchId = d.Id()

	err := resource.Retry(d.Timeout(schema.TimeoutDelete), func() *resource.RetryError {
		raw, err := client.WithVpcClient(func(vpcClient *vpc.Client) (interface{}, error) {
			return vpcClient.DeleteVSwitch(request)
		})
		if err != nil {
			if errmsgs.IsExpectedErrors(err, "InvalidRegionId.NotFound") {
				return resource.NonRetryableError(err)
			}
			if errmsgs.IsExpectedErrors(err, "InvalidVswitchID.NotFound") {
				return nil
			}
			errmsg := ""
			if bresponse, ok := raw.(*vpc.DeleteVSwitchResponse); ok {
				errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
			}
			// Retry only on downstream dependencies (e.g. ENIs of a just-released instance not yet detached),
			// throttling from too-frequent operations (TaskConflict), or transient server-side errors (5xx/Throttling);
			// fail immediately on other errors to avoid indiscriminate retries slowing down destruction and masking the real error.
			if errmsgs.IsExpectedErrors(err, "DependencyViolation", "TaskConflict", "InternalError") || errmsgs.NeedRetry(err) {
				return resource.RetryableError(errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, d.Id(), request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg))
			}
			return resource.NonRetryableError(errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, d.Id(), request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg))
		}
		addDebug(request.GetActionName(), raw, request.RpcRequest, request)
		return nil
	})
	if err != nil {
		return err
	}

	stateConf := BuildStateConf([]string{}, []string{}, d.Timeout(schema.TimeoutDelete), 3*time.Second, vpcService.VSwitchStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errmsgs.WrapErrorf(err, errmsgs.IdMsg, d.Id())
	}

	return nil
}
