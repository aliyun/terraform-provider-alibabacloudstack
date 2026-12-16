package alibabacloudstack

import (
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"time"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAlibabacloudStackAistudioImageVersion() *schema.Resource {
	resourceSchema := map[string]*schema.Schema{
		"image_id": {
			Type:     schema.TypeString,
			Required: true,
			ForceNew: true,
		},
		"image_version": {
			Type:     schema.TypeString,
			Required: true,
			ForceNew: true,
		},
		"image_namespace": {
			Type:     schema.TypeString,
			Required: true,
			ForceNew: true,
		},
		"image_repo": {
			Type:     schema.TypeString,
			Required: true,
			ForceNew: true,
		},
		"image_repo_tag": {
			Type:     schema.TypeString,
			Required: true,
			ForceNew: true,
		},
		"image_address": {
			Type:     schema.TypeString,
			Required: true,
			ForceNew: true,
		},
		"image_size": {
			Type:     schema.TypeString,
			Optional: true,
			ForceNew: true,
		},
		"component_list": {
			Type:         schema.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringIsJSON,
		},

		"image_version_id": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"image_status": {
			Type:     schema.TypeString,
			Computed: true,
		},
	}

	versionResource := &schema.Resource{
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Minute),
			Delete: schema.DefaultTimeout(20 * time.Minute),
		},
		Schema: resourceSchema,
	}
	// UpdateCustomImage accepts every field but changes none of them, and it wipes
	// componentList on the way, so this resource exposes no update path at all.
	setResourceFunc(versionResource, resourceAlibabacloudStackAistudioImageVersionCreate,
		resourceAlibabacloudStackAistudioImageVersionRead,
		nil,
		resourceAlibabacloudStackAistudioImageVersionDelete)
	return versionResource
}

func resourceAlibabacloudStackAistudioImageVersionCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	imageId := d.Get("image_id").(string)
	version := d.Get("image_version").(string)

	_, err := aistudioService.DescribeAistudioImageVersion(imageId, version)
	if err == nil {
		return errmsgs.Error("AistudioImageVersion %s already exists for image %s", version, imageId)
	}
	if !errmsgs.NotFoundError(err) {
		return errmsgs.WrapError(err)
	}

	// The collection lookup also yields the attributes CreateCustomImage demands
	// but this resource does not own: imageName is required even when appending
	// through imageId, and frameWork lives on the collection yet is rejected as
	// null on create.
	imageObj, err := aistudioService.DescribeAistudioImage(imageId)
	if err != nil {
		return errmsgs.WrapErrorf(err, "failed to describe image %s", imageId)
	}
	imageName, _ := imageObj["imageName"].(string)
	if imageName == "" {
		return errmsgs.Error("image %s has no imageName", imageId)
	}

	request, err := buildAistudioImageRequest(d, imageId)
	if err != nil {
		return err
	}
	request["imageName"] = imageName
	if v, ok := imageObj["frameWork"]; ok {
		request["frameWork"] = mustToInt(v)
	}

	if _, err := aistudioService.CreateAistudioImage(request); err != nil {
		return errmsgs.WrapError(err)
	}

	log.Printf("[DEBUG] AistudioImageVersion Create waiting for version %s of %s to be visible", version, imageId)

	err = resource.Retry(5*time.Minute, func() *resource.RetryError {
		obj, err := aistudioService.DescribeAistudioImageVersion(imageId, version)
		if err != nil {
			if errmsgs.NotFoundError(err) {
				log.Printf("[DEBUG] AistudioImageVersion version %s not found yet, retrying...", version)
				return resource.RetryableError(fmt.Errorf("waiting for image version to be created"))
			}
			return resource.NonRetryableError(err)
		}
		log.Printf("[DEBUG] AistudioImageVersion version %s found, status=%v", version, obj["imageStatus"])
		return nil
	})
	if err != nil {
		return errmsgs.WrapErrorf(err, errmsgs.IdMsg, fmt.Sprintf("%s:%s", imageId, version))
	}

	d.SetId(fmt.Sprintf("%s:%s", imageId, version))
	return resourceAlibabacloudStackAistudioImageVersionRead(d, meta)
}

func resourceAlibabacloudStackAistudioImageVersionRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	imageId, version, err := parseAistudioImageVersionId(d.Id())
	if err != nil {
		return err
	}

	object, err := aistudioService.DescribeAistudioImageVersion(imageId, version)
	if err != nil {
		if errmsgs.NotFoundError(err) {
			log.Printf("[INFO] AistudioImageVersion %s:%s is not found, removing from state", imageId, version)
			d.SetId("")
			return nil
		}
		return errmsgs.WrapError(err)
	}

	d.Set("image_id", imageId)
	d.Set("image_version", version)

	for _, attr := range []string{"image_namespace", "image_repo",
		"image_repo_tag", "image_address", "image_size"} {
		wire := aistudioImageStringAttrs[attr]
		if v, ok := object[wire]; ok && v != nil {
			d.Set(attr, fmt.Sprint(v))
		}
	}
	if v, ok := object["imageVersionId"].(string); ok && v != "" {
		d.Set("image_version_id", v)
	}
	if v, ok := object["imageStatus"]; ok && v != nil {
		d.Set("image_status", fmt.Sprint(v))
	}
	// The backend reorders componentList, so the values are sorted before being
	// written back. Without this a correctly configured resource would plan a
	// recreation on every run, because component_list is ForceNew.
	if componentList, ok := object["componentList"].([]interface{}); ok {
		components := make([]string, 0, len(componentList))
		for _, c := range componentList {
			if s, ok := c.(string); ok && s != "" {
				components = append(components, s)
			}
		}
		sort.Strings(components)
		if len(components) == 0 {
			d.Set("component_list", "")
		} else {
			jsonBytes, _ := json.Marshal(components)
			d.Set("component_list", string(jsonBytes))
		}
	}

	return nil
}

// resourceAlibabacloudStackAistudioImageVersionDelete removes only this version.
// The collection itself belongs to alicloud_stack_aistudio_image, so it stays
// behind with imageVersionCount reduced by one even when this was the last
// version; Terraform's dependency graph destroys the collection afterwards.
func resourceAlibabacloudStackAistudioImageVersionDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	aistudioService := AistudioService{client}

	imageId, version, err := parseAistudioImageVersionId(d.Id())
	if err != nil {
		return err
	}

	object, err := aistudioService.DescribeAistudioImageVersion(imageId, version)
	if err != nil {
		if errmsgs.NotFoundError(err) {
			return nil
		}
		return errmsgs.WrapError(err)
	}

	versionId, ok := object["imageVersionId"].(string)
	if !ok || versionId == "" {
		return errmsgs.Error("AistudioImageVersion %s:%s missing imageVersionId", imageId, version)
	}

	if err := aistudioService.DeleteAistudioImageVersion(imageId, versionId); err != nil {
		if errmsgs.NotFoundError(err) {
			return nil
		}
		return errmsgs.WrapError(err)
	}

	err = resource.Retry(d.Timeout(schema.TimeoutDelete), func() *resource.RetryError {
		_, err := aistudioService.DescribeAistudioImageVersion(imageId, version)
		if err != nil {
			if errmsgs.NotFoundError(err) {
				return nil
			}
			return resource.NonRetryableError(err)
		}
		return resource.RetryableError(fmt.Errorf("waiting for image version %s to be deleted", version))
	})
	if err != nil {
		return errmsgs.WrapErrorf(err, errmsgs.IdMsg, d.Id())
	}

	return nil
}
