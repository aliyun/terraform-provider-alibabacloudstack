package alibabacloudstack

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAlibabacloudStackLogProject() *schema.Resource {
	resource := &schema.Resource{
		Schema: map[string]*schema.Schema{
			"name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"cluster_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"data_endpoint": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
	setResourceFunc(resource, resourceAlibabacloudStackLogProjectCreate,
		resourceAlibabacloudStackLogProjectRead, resourceAlibabacloudStackLogProjectUpdate, resourceAlibabacloudStackLogProjectDelete)
	return resource
}

func resourceAlibabacloudStackLogProjectCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	logService := LogService{client}
	name := d.Get("name").(string)
	description := d.Get("description").(string)
	var err error

	// Fallback: if cluster_name is not specified, query ListClusters and auto-select if only one exists
	clusterName := ""
	if v, ok := d.GetOk("cluster_name"); ok && v.(string) != "" {
		clusterName = v.(string)
	} else {
		clusters, clusterErr := logService.GetSlsClusters()
		if clusterErr == nil {
			if len(clusters) == 1 {
				clusterName = clusters[0].Name
				log.Printf("[INFO] Auto-selected SLS cluster %s for project %s (only one cluster available)", clusterName, name)
			} else if len(clusters) > 1 {
				var clusterList strings.Builder
				clusterList.WriteString(fmt.Sprintf("multiple SLS clusters found in region %s, please specify cluster_name. Available clusters:\n", client.Config.RegionId))
				for _, c := range clusters {
					clusterList.WriteString(fmt.Sprintf("  - name: %s, zone: %s\n", c.Name, c.Zone))
				}
				return errmsgs.WrapErrorf(fmt.Errorf(clusterList.String()), errmsgs.DefaultErrorMsg, "alibabacloudstack_log_project", "CreateProject", errmsgs.AlibabacloudStackSdkGoERROR)
			}
		} else {
			log.Printf("[WARN] Failed to query SLS clusters for auto-selection: %v", clusterErr)
		}
	}

	// Attempt 1: New API (2020-03-31)
	requestBody := map[string]interface{}{"ProjectName": name, "Description": description}
	if clusterName != "" {
		requestBody["ClusterName"] = clusterName
	}
	requestHeaders := map[string]string{"AccessKeyId": client.AccessKey} // necessary
	_, err = client.DoTeaRequest("POST", "Sls", "2020-03-31", "CreateProject", "/sls/v1/project/createProjectWithCluster", requestHeaders, nil, requestBody)

	// If new API fails, fallback to old API
	if err != nil {
		if errmsgs.IsExpectedErrors(err, "InvalidVersion") {
			// DEPRECATED: This ASAPI fallback path is deprecated and will be removed in version 3.21.0.
			// ASAPI is closed in 3.18+. Please ensure SLS endpoints are configured via ListClusters or explicitly.
			log.Printf("[WARN] Sls 2020-03-31 CreateProject failed: %v, fallback to 2020-03-31 API", err)

			// Attempt 2: Old API (2020-03-31) - will be removed in 3.21.0
			request := client.NewCommonRequest("POST", "Sls", "2020-03-31", "CreateProject", "")
			request.SetDomain(client.Config.Endpoints[connectivity.ASAPICode])
			request.QueryParams["projectName"] = name
			request.QueryParams["Description"] = description
			if clusterName != "" {
				request.QueryParams["ClusterName"] = clusterName
			}

			bresponse, err := client.ProcessCommonRequest(request)
			addDebug(request.GetActionName(), bresponse, request, request.QueryParams)
			if err != nil {
				if bresponse == nil {
					return errmsgs.WrapErrorf(err, "Process Common Request Failed")
				}
				errmsg := errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
				return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, d.Id(), request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
			}
		}
	}

	// Wait for project to be created
	err = resource.Retry(2*time.Minute, func() *resource.RetryError {
		object, err := logService.DescribeLogProject(name)
		if err != nil {
			return resource.NonRetryableError(err)
		}
		if object.ProjectName != "" {
			return nil
		}
		return resource.RetryableError(errmsgs.Error("Failed to describe log project"))
	})
	if err != nil {
		return errmsgs.WrapErrorf(err, errmsgs.DefaultErrorMsg, d.Id(), "CreateProject", errmsgs.AlibabacloudStackSdkGoERROR)
	}
	d.SetId(name)
	return nil
}

func resourceAlibabacloudStackLogProjectRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	logService := LogService{client}
	object, err := logService.DescribeLogProject(d.Id())
	if err != nil {
		if errmsgs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errmsgs.WrapError(err)
	}
	d.Set("name", object.ProjectName)
	d.Set("description", object.Description)
	d.Set("cluster_name", object.ClusterName)
	d.Set("data_endpoint", object.DataEndpoint)

	return nil
}

func resourceAlibabacloudStackLogProjectUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)

	name := d.Id()
	if !d.IsNewResource() && d.HasChange("description") {
		// Attempt 1: New API (2020-03-31)
		requestBody := map[string]interface{}{
			"ProjectName": name,
			"Description": d.Get("description").(string),
		}
		requestHeaders := map[string]string{"AccessKeyId": client.AccessKey}
		_, err := client.DoTeaRequest("PUT", "Sls", "2020-03-31", "UpdateProject", "/sls/v1/project/updateProject", requestHeaders, nil, requestBody)

		// If new API fails, fallback to old API
		if err != nil && errmsgs.IsExpectedErrors(err, "InvalidVersion") {
			// DEPRECATED: This ASAPI fallback path is deprecated and will be removed in version 3.21.0.
			// ASAPI is closed in 3.18+. Please ensure SLS endpoints are configured via ListClusters or explicitly.
			log.Printf("[WARN] Sls 2020-03-31 UpdateProject failed: %v, fallback to 2020-03-31 API", err)

			// Attempt 2: Old API (2020-03-31) - will be removed in 3.21.0
			request := client.NewCommonRequest("PUT", "Sls", "2020-03-31", "UpdateProject", "")
			request.SetDomain(client.Config.Endpoints[connectivity.ASAPICode])
			request.QueryParams["projectName"] = name
			request.QueryParams["description"] = d.Get("description").(string)

			bresponse, err := client.ProcessCommonRequest(request)
			addDebug(request.GetActionName(), bresponse, request, request.QueryParams)
			if err != nil {
				if bresponse == nil {
					return errmsgs.WrapErrorf(err, "Process Common Request Failed")
				}
				errmsg := errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
				return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, d.Id(), request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
			}
		} else if err != nil {
			return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, d.Id(), "UpdateProject", errmsgs.AlibabacloudStackSdkGoERROR, err)
		}
	}

	return nil
}

func resourceAlibabacloudStackLogProjectDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	name := d.Get("name").(string)

	// Attempt 1: New API (2020-03-31)
	requestBody := map[string]interface{}{"ProjectName": name}
	requestHeaders := map[string]string{"AccessKeyId": client.AccessKey}
	_, err := client.DoTeaRequest("DELETE", "Sls", "2020-03-31", "DeleteProject", "/sls/v1/project/deleteProject", requestHeaders, requestBody, nil)

	// If new API fails, fallback to old API
	if err != nil && errmsgs.IsExpectedErrors(err, "InvalidVersion") {
		// DEPRECATED: This ASAPI fallback path is deprecated and will be removed in version 3.21.0.
		// ASAPI is closed in 3.18+. Please ensure SLS endpoints are configured via ListClusters or explicitly.
		log.Printf("[WARN] Sls 2020-03-31 DeleteProject failed: %v, fallback to 2020-03-31 API", err)

		// Attempt 2: Old API (2020-03-31) - will be removed in 3.21.0
		request := client.NewCommonRequest("POST", "Sls", "2020-03-31", "DeleteProject", "")
		request.SetDomain(client.Config.Endpoints[connectivity.ASAPICode])
		request.QueryParams["ProjectName"] = name

		bresponse, err := client.ProcessCommonRequest(request)
		addDebug(request.GetActionName(), bresponse, request, request.QueryParams)
		if err != nil {
			if errmsgs.IsExpectedErrors(err, "ProjectNotExist") {
				return nil
			}
			if bresponse == nil {
				return errmsgs.WrapErrorf(err, "Process Common Request Failed")
			}
			errmsg := errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
			return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, d.Id(), request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
		}
	} else if err != nil {
		if errmsgs.IsExpectedErrors(err, "ProjectNotExist") {
			return nil
		}
		return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, d.Id(), "DeleteProject", errmsgs.AlibabacloudStackSdkGoERROR, err)
	}

	return nil
}
