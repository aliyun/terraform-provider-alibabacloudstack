package alibabacloudstack

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/connectivity"
	"github.com/aliyun/terraform-provider-alibabacloudstack/alibabacloudstack/errmsgs"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAlibabacloudStackEdasK8sApplication() *schema.Resource {
	resource := &schema.Resource{
		Timeouts: &schema.ResourceTimeout{
			Update: schema.DefaultTimeout(20 * time.Minute),
			Create: schema.DefaultTimeout(30 * time.Minute),
			Delete: schema.DefaultTimeout(30 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"application_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"cluster_id": {
				Type:     schema.TypeString,
				ForceNew: true,
				Required: true,
			},
			"replicas": {
				Type:     schema.TypeInt,
				Optional: true,
				Default:  1,
			},
			"image_url": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				//ConflictsWith: []string{"package_url"},
			},
			"package_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"FatJar", "War", "Image"}, false),
				Default:      "Image",
			},
			"application_description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"application_descriotion": {
				Type:       schema.TypeString,
				Optional:   true,
				Deprecated: "Field 'application_descriotion' is deprecated and will be removed in a future release. Please use new field 'application_description' instead.",
			},
			"limit_mem": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"requests_mem": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"command": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"command_args": {
				Type:     schema.TypeList,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Optional: true,
			},
			"internet_slb_id": {
				Optional: true,
				Computed: true,
				Type:     schema.TypeString,
			},
			"internet_external_traffic_policy": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Local", "Cluster"}, false),
				Default:      "Local",
			},
			"internet_scheduler": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"rr", "wrr"}, false),
				Default:      "rr",
			},
			"internet_slb_protocol": {
				Optional:     true,
				Type:         schema.TypeString,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"TCP", "HTTP", "HTTPS"}, false),
				Deprecated:   "Field 'internet_slb_protocol' is deprecated and will be removed in a future release. Please use new field 'internet_service_port_infos' instead.",
			},
			"internet_slb_port": {
				Type:       schema.TypeInt,
				Optional:   true,
				Computed:   true,
				Deprecated: "Field 'internet_slb_port' is deprecated and will be removed in a future release. Please use new field 'internet_service_port_infos' instead.",
			},
			"internet_target_port": {
				Type:       schema.TypeInt,
				Optional:   true,
				Computed:   true,
				Deprecated: "Field 'internet_target_port' is deprecated and will be removed in a future release. Please use new field 'internet_service_port_infos' instead.",
			},
			"internet_service_port_infos": {
				Type:          schema.TypeList,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"internet_slb_protocol", "internet_target_port", "internet_slb_port"},
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"protocol": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringInSlice([]string{"TCP", "HTTP", "HTTPS"}, false),
						},
						"target_port": {
							Type:     schema.TypeInt,
							Required: true,
						},
						"port": {
							Type:     schema.TypeInt,
							Required: true,
						},
					},
				},
			},
			"intranet_slb_id": {
				Optional: true,
				Computed: true,
				Type:     schema.TypeString,
			},
			"intranet_external_traffic_policy": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Local", "Cluster"}, false),
				Default:      "Local",
			},
			"intranet_scheduler": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"rr", "wrr"}, false),
				Default:      "rr",
			},
			"intranet_slb_protocol": {
				Optional:     true,
				Type:         schema.TypeString,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"TCP", "HTTP", "HTTPS"}, false),
				Deprecated:   "Field 'intranet_slb_protocol' is deprecated and will be removed in a future release. Please use new field 'intranet_service_port_infos' instead.",
			},
			"intranet_slb_port": {
				Type:       schema.TypeInt,
				Optional:   true,
				Computed:   true,
				Deprecated: "Field 'intranet_slb_port' is deprecated and will be removed in a future release. Please use new field 'intranet_service_port_infos' instead.",
			},
			"intranet_target_port": {
				Type:       schema.TypeInt,
				Optional:   true,
				Computed:   true,
				Deprecated: "Field 'intranet_target_port' is deprecated and will be removed in a future release. Please use new field 'intranet_service_port_infos' instead.",
			},
			"intranet_service_port_infos": {
				Type:          schema.TypeList,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"intranet_target_port", "intranet_slb_port", "intranet_slb_protocol"},
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"protocol": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringInSlice([]string{"TCP", "HTTP", "HTTPS"}, false),
						},
						"target_port": {
							Type:     schema.TypeInt,
							Required: true,
						},
						"port": {
							Type:     schema.TypeInt,
							Required: true,
						},
					},
				},
			},
			"envs": {
				Type: schema.TypeMap,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				Optional: true,
			},
			"pre_stop": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					e := EdasService{}
					return e.PreStopEqual(old, new)
				},
			},
			"host_aliases": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"ip": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"hostnames": {
							Type:     schema.TypeList,
							MinItems: 1,
							Optional: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
					},
				},
			},
			"post_start": {
				Type:     schema.TypeString,
				Optional: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					e := EdasService{}
					return e.PostStartEqual(old, new)
				},
			},
			"liveness": {
				Type:     schema.TypeString,
				Optional: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					e := EdasService{}
					return e.LivenessEqual(old, new)
				},
			},
			"readiness": {
				Type:     schema.TypeString,
				Optional: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					e := EdasService{}
					return e.ReadinessEqual(old, new)
				},
			},
			"nas_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"mount_descs": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"namespace": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"logical_region_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"package_url": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"package_version": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				//Default:  strconv.FormatInt(time.Now().Unix(), 10),
			},
			"jdk": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"web_container": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"edas_container_version": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"requests_m_cpu": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"limit_m_cpu": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"cr_ee_repo_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"cr_instance_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"update_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"BatchUpdate", "GrayBatchUpdate"}, false),
			},
			"update_batch": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"update_release_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"auto", "manual"}, false),
			},
			"update_batch_wait_time": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"update_gray": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"config_mount_descs": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"type": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringInSlice([]string{"ConfigMap", "Secret"}, false),
						},
						"mount_path": {
							Type:     schema.TypeString,
							Required: true,
						},
					},
				},
			},
			"local_volume": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"type": {
							Type:     schema.TypeString,
							Required: true,
							// ValidateFunc: validation.StringInSlice([]string{"file", "filepath"}, false),
						},
						"node_path": {
							Type:     schema.TypeString,
							Required: true,
						},
						"mount_path": {
							Type:     schema.TypeString,
							Required: true,
						},
					},
				},
			},
			"pvc_mount_descs": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"pvc_name": {
							Type:     schema.TypeString,
							Required: true,
							// ValidateFunc: validation.StringInSlice([]string{"file", "filepath"}, false),
						},
						"mount_paths": {
							Type:     schema.TypeList,
							Required: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"mount_path": {
										Type:     schema.TypeString,
										Required: true,
									},
									"read_only": {
										Type:     schema.TypeBool,
										Optional: true,
										Default:  false,
									},
								},
							},
						},
					},
				},
			},
			"custom_tolerations": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"key": {
							Type:     schema.TypeString,
							Required: true,
						},
						"operator": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringInSlice([]string{"Equal", "Exists"}, false),
						},
						"value": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"effect": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringInSlice([]string{"NoSchedule", "NoExecute", "PreferNoSchedule"}, false),
						},
						"toleration_seconds": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
						},
					},
				},
			},
			"custom_node_affinity_require": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"match_expressions": {
							Type:     schema.TypeList,
							Required: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"key": {
										Type:     schema.TypeString,
										Required: true,
									},
									"operator": {
										Type:         schema.TypeString,
										Required:     true,
										ValidateFunc: validation.StringInSlice([]string{"In", "NotIn", "Exists", "DoesNotExist", "Gt", "Lt"}, false),
									},
									"values": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem:     &schema.Schema{Type: schema.TypeString},
									},
								},
							},
						},
					},
				},
			},
			"custom_node_affinity_preferred": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"weight": {
							Type:         schema.TypeInt,
							Optional:     true,
							Default:      1,
							ValidateFunc: validation.IntBetween(1, 100),
						},
						"match_expressions": {
							Type:     schema.TypeList,
							Required: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"key": {
										Type:     schema.TypeString,
										Required: true,
									},
									"operator": {
										Type:         schema.TypeString,
										Required:     true,
										ValidateFunc: validation.StringInSlice([]string{"In", "NotIn", "Exists", "DoesNotExist", "Gt", "Lt"}, false),
									},
									"values": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem:     &schema.Schema{Type: schema.TypeString},
									},
								},
							},
						},
					},
				},
			},
			"custom_pod_affinity_require": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"k8s_namespace": {
							Type:     schema.TypeList,
							Optional: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"topology_key": {
							Type:     schema.TypeString,
							Required: true,
						},
						"match_expressions": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"key": {
										Type:     schema.TypeString,
										Required: true,
									},
									"operator": {
										Type:         schema.TypeString,
										Required:     true,
										ValidateFunc: validation.StringInSlice([]string{"In", "NotIn", "Exists", "DoesNotExist"}, false),
									},
									"values": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem:     &schema.Schema{Type: schema.TypeString},
									},
								},
							},
						},
					},
				},
			},
			"custom_pod_affinity_preferred": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"weight": {
							Type:         schema.TypeInt,
							Optional:     true,
							Default:      1,
							ValidateFunc: validation.IntBetween(1, 100),
						},
						"k8s_namespace": {
							Type:     schema.TypeList,
							Optional: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"topology_key": {
							Type:     schema.TypeString,
							Required: true,
						},
						"match_expressions": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"key": {
										Type:     schema.TypeString,
										Required: true,
									},
									"operator": {
										Type:         schema.TypeString,
										Required:     true,
										ValidateFunc: validation.StringInSlice([]string{"In", "NotIn", "Exists", "DoesNotExist"}, false),
									},
									"values": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem:     &schema.Schema{Type: schema.TypeString},
									},
								},
							},
						},
					},
				},
			},
			"custom_pod_ant_affinity_require": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"k8s_namespace": {
							Type:     schema.TypeList,
							Optional: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"topology_key": {
							Type:     schema.TypeString,
							Required: true,
						},
						"match_expressions": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"key": {
										Type:     schema.TypeString,
										Required: true,
									},
									"operator": {
										Type:         schema.TypeString,
										Required:     true,
										ValidateFunc: validation.StringInSlice([]string{"In", "NotIn", "Exists", "DoesNotExist"}, false),
									},
									"values": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem:     &schema.Schema{Type: schema.TypeString},
									},
								},
							},
						},
					},
				},
			},
			"custom_pod_ant_affinity_preferred": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"weight": {
							Type:         schema.TypeInt,
							Optional:     true,
							Default:      1,
							ValidateFunc: validation.IntBetween(1, 100),
						},
						"k8s_namespace": {
							Type:     schema.TypeList,
							Optional: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"topology_key": {
							Type:     schema.TypeString,
							Required: true,
						},
						"match_expressions": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"key": {
										Type:     schema.TypeString,
										Required: true,
									},
									"operator": {
										Type:         schema.TypeString,
										Required:     true,
										ValidateFunc: validation.StringInSlice([]string{"In", "NotIn", "Exists", "DoesNotExist"}, false),
									},
									"values": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem:     &schema.Schema{Type: schema.TypeString},
									},
								},
							},
						},
					},
				},
			},
		},
	}
	resource.CustomizeDiff = func(ctx context.Context, d *schema.ResourceDiff, m interface{}) error {
		config := d.GetRawConfig()
		if config.IsNull() || !config.Type().IsObjectType() {
			return nil
		}
		cfgMap := config.AsValueMap()
		if cfgMap == nil {
			return nil
		}

		// isAbsent reports true when the config value is null or an empty collection,
		// meaning the user did not explicitly set it.
		isAbsent := func(v cty.Value) bool {
			if !v.IsKnown() || v.IsNull() {
				return true
			}
			if v.Type().IsCollectionType() && v.LengthInt() == 0 {
				return true
			}
			return false
		}

		// intranet
		if v, ok := cfgMap["intranet_slb_id"]; !ok || isAbsent(v) {
			if d.Get("intranet_slb_id").(string) != "" {
				d.SetNew("intranet_slb_id", "")
			}
		}
		if v, ok := cfgMap["intranet_service_port_infos"]; !ok || isAbsent(v) {
			if len(d.Get("intranet_service_port_infos").([]interface{})) > 0 {
				d.SetNew("intranet_service_port_infos", []interface{}{})
			}
		}

		// internet
		if v, ok := cfgMap["internet_slb_id"]; !ok || isAbsent(v) {
			if d.Get("internet_slb_id").(string) != "" {
				d.SetNew("internet_slb_id", "")
			}
		}
		if v, ok := cfgMap["internet_service_port_infos"]; !ok || isAbsent(v) {
			if len(d.Get("internet_service_port_infos").([]interface{})) > 0 {
				d.SetNew("internet_service_port_infos", []interface{}{})
			}
		}

		return nil
	}

	setResourceFunc(resource, resourceAlibabacloudStackEdasK8sApplicationCreate, resourceAlibabacloudStackEdasK8sApplicationRead, resourceAlibabacloudStackEdasK8sApplicationUpdate, resourceAlibabacloudStackEdasK8sApplicationDelete)
	return resource
}

func resourceAlibabacloudStackEdasK8sApplicationCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	edasService := EdasService{client}
	// request := edas.CreateInsertK8sApplicationRequest()
	request := client.NewCommonRequest("POST", "Edas", "2017-08-01", "InsertK8sApplication", "/pop/v5/k8s/acs/create_k8s_app")
	packageType := d.Get("package_type").(string)

	request.QueryParams["AppName"] = d.Get("application_name").(string)
	request.QueryParams["RegionId"] = client.RegionId
	request.QueryParams["PackageType"] = packageType
	request.QueryParams["ClusterId"] = d.Get("cluster_id").(string)
	if v, ok := d.GetOk("cr_instance_id"); ok && v.(string) != "" {
		request.QueryParams["crInstanceId"] = v.(string)
	}
	if strings.ToLower(packageType) == "image" {
		if v, ok := d.GetOk("image_url"); !ok {
			return errmsgs.WrapError(errmsgs.Error("image_url is needed for creating image k8s application"))
		} else {
			request.QueryParams["ImageUrl"] = v.(string)
		}
	} else {
		if v, ok := d.GetOk("package_url"); !ok {
			return errmsgs.WrapError(errmsgs.Error("package_url is needed for creating fatjar k8s application"))
		} else {
			request.QueryParams["PackageUrl"] = v.(string)
			request.QueryParams["ImageUrl"] = v.(string)
		}
		if v, ok := d.GetOk("package_version"); ok {
			request.QueryParams["PackageVersion"] = v.(string)
		}
		if v, ok := d.GetOk("jdk"); !ok {
			return errmsgs.WrapError(errmsgs.Error("jdk is needed for creating non-image k8s application"))
		} else {
			request.QueryParams["JDK"] = v.(string)
		}
		if strings.ToLower(packageType) == "war" {
			var webContainer string
			var edasContainer string
			if v, ok := d.GetOk("web_container"); ok {
				webContainer = v.(string)
			}
			if v, ok := d.GetOk("edas_container_version"); ok {
				edasContainer = v.(string)
			}
			if len(webContainer) == 0 && len(edasContainer) == 0 {
				return errmsgs.WrapError(errmsgs.Error("web_container or edas_container_version is needed for creating war k8s application"))
			}
			request.QueryParams["WebContainer"] = webContainer
			request.QueryParams["EdasContainerVersion"] = edasContainer
		}
	}

	request.QueryParams["Replicas"] = fmt.Sprintf("%d", d.Get("replicas").(int))

	if v, ok := connectivity.GetResourceDataOk(d, "application_description", "application_descriotion"); ok {
		request.QueryParams["ApplicationDescription"] = v.(string)
	}

	if v, ok := d.GetOk("limit_mem"); ok {
		request.QueryParams["LimitMem"] = fmt.Sprintf("%d", v.(int))
	}

	if v, ok := d.GetOk("requests_mem"); ok {
		request.QueryParams["RequestsMem"] = fmt.Sprintf("%d", v.(int))
	}

	if v, ok := d.GetOk("command"); ok {
		request.QueryParams["Command"] = v.(string)
	}

	if v, ok := d.GetOk("command_args"); ok {
		commands, err := edasService.GetK8sCommandArgs(v.([]interface{}))
		if err != nil {
			return errmsgs.WrapError(err)
		}
		request.QueryParams["CommandArgs"] = commands
	}

	if v, ok := d.GetOk("envs"); ok {
		envs, err := edasService.GetK8sEnvs(v.(map[string]interface{}))
		if err != nil {
			return errmsgs.WrapError(err)
		}
		request.QueryParams["Envs"] = envs
	}

	if v, ok := d.GetOk("pre_stop"); ok {
		request.QueryParams["PreStop"] = v.(string)
	}

	if v, ok := d.GetOk("post_start"); ok {
		request.QueryParams["PostStart"] = v.(string)
	}

	if v, ok := d.GetOk("liveness"); ok {
		request.QueryParams["Liveness"] = v.(string)
	}

	if v, ok := d.GetOk("readiness"); ok {
		request.QueryParams["Readiness"] = v.(string)
	}

	if v, ok := d.GetOk("nas_id"); ok {
		request.QueryParams["NasId"] = v.(string)
	}

	if v, ok := d.GetOk("mount_descs"); ok {
		request.QueryParams["MountDescs"] = v.(string)
	}

	if v, ok := d.GetOk("config_mount_descs"); ok {
		configmaps, err := edasService.GetK8sConfigMaps(v.([]interface{}))
		if err != nil {
			return errmsgs.WrapError(err)
		}
		request.QueryParams["ConfigMountDescs"] = configmaps
	}

	if v, ok := d.GetOk("local_volume"); ok {
		local_volumes, err := edasService.GetK8sLocalVolumes(v.([]interface{}))
		if err != nil {
			return errmsgs.WrapError(err)
		}
		request.QueryParams["LocalVolume"] = local_volumes
	}

	if v, ok := d.GetOk("pvc_mount_descs"); ok {
		pvc_mount_descs, err := edasService.GetK8sPvcMountDescs(v.([]interface{}))
		if err != nil {
			return errmsgs.WrapError(err)
		}
		request.QueryParams["PvcMountDescs"] = pvc_mount_descs
	}

	if v, ok := d.GetOk("namespace"); ok {
		request.QueryParams["Namespace"] = v.(string)
	}

	if v, ok := d.GetOk("logical_region_id"); ok {
		request.QueryParams["LogicalRegionId"] = v.(string)
	}

	if v, ok := d.GetOk("requests_m_cpu"); ok {
		request.QueryParams["RequestsmCpu"] = fmt.Sprintf("%d", v.(int))
	}

	if v, ok := d.GetOk("limit_m_cpu"); ok {
		request.QueryParams["LimitmCpu"] = fmt.Sprintf("%d", v.(int))
	}
	if _, ok := d.GetOk("custom_tolerations"); ok {
		if data, err := buildCustomTolerationsParam(d); err != nil {
			return err
		} else {
			request.QueryParams["CustomTolerations"] = data
		}
	}
	custom_args := BuildCustomArgs(d)
	if len(custom_args) > 0 {
		log.Printf("====================  custom_args  :\n%#v", custom_args)
		data, err := json.Marshal(custom_args)
		if err != nil {
			return fmt.Errorf("custom args data to marshal JSON failed: %w \n%v", err, custom_args)
		}
		request.QueryParams["CustomAffinity"] = string(data)
	}
	// Add bounded retries to InsertK8sApplication calls, retrying only on retryable errors such as ServiceUnavailable / Throttling
	wait := incrementalWait(2*time.Second, 4*time.Second)
	var response map[string]interface{}
	err := resource.Retry(30*time.Second, func() *resource.RetryError {
		bresponse, retryErr := client.ProcessCommonRequest(request)
		addDebug("InsertK8sApplication", bresponse, request, request.QueryParams)
		if retryErr != nil {
			if errmsgs.NeedRetry(retryErr) || errmsgs.IsExpectedErrors(retryErr, errmsgs.ServiceUnavailable, errmsgs.Throttling, errmsgs.ThrottlingUser) {
				wait()
				return resource.RetryableError(retryErr)
			}
			errmsg := ""
			if bresponse != nil {
				errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
			}
			return resource.NonRetryableError(errmsgs.WrapErrorf(retryErr, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_edas_k8s_application", request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg))
		}
		response = make(map[string]interface{})
		retryErr = json.Unmarshal(bresponse.GetHttpContentBytes(), &response)
		if retryErr != nil {
			return resource.NonRetryableError(retryErr)
		}
		if fmt.Sprint(response["Code"]) != "200" {
			return resource.NonRetryableError(errmsgs.WrapError(fmt.Errorf("Create k8s application failed for %v", response["Message"])))
		}
		return nil
	})
	if err != nil {
		return err
	}
	applicationInfo, ok := response["ApplicationInfo"].(map[string]interface{})
	if !ok {
		return errmsgs.WrapError(fmt.Errorf("Create k8s application failed: ApplicationInfo is missing in response"))
	}
	appId, ok := applicationInfo["AppId"].(string)
	if !ok || appId == "" {
		return errmsgs.WrapError(fmt.Errorf("Create k8s application failed: AppId is missing or empty in response"))
	}
	changeOrderId := ""
	if v, ok := applicationInfo["ChangeOrderId"].(string); ok {
		changeOrderId = v
	}
	d.SetId(appId)

	if len(changeOrderId) > 0 {
		stateConf := BuildStateConf([]string{"0", "1"}, []string{"2"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, edasService.EdasChangeOrderStatusRefreshFunc(changeOrderId, []string{"3", "6", "10"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errmsgs.WrapErrorf(err, errmsgs.IdMsg, d.Id())
		}
	}
	return nil
}

func resourceAlibabacloudStackEdasK8sApplicationRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	edasService := EdasService{client}

	response, err := edasService.DescribeEdasK8sApplication(d.Id())
	if err != nil {
		if errmsgs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alibabacloudstack_edas_k8s_application ecsService.DescribeEdasK8sApplication Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errmsgs.WrapError(err)
	}
	if response.Conf.Affinity != "" {
		var affinity EdasK8sAppAffinity
		err := json.Unmarshal([]byte(response.Conf.Affinity), &affinity)
		if err != nil {
			return errmsgs.WrapError(err)
		}
		custom_node_affinity_require, custom_node_affinity_preferred, custom_pod_affinity_require, custom_pod_affinity_preferred, custom_pod_ant_affinity_require, custom_pod_ant_affinity_preferred := ReadAffinityArgs(affinity)
		d.Set("custom_node_affinity_require", custom_node_affinity_require)
		d.Set("custom_node_affinity_preferred", custom_node_affinity_preferred)
		d.Set("custom_pod_affinity_require", custom_pod_affinity_require)
		d.Set("custom_pod_affinity_preferred", custom_pod_affinity_preferred)
		d.Set("custom_pod_ant_affinity_require", custom_pod_ant_affinity_require)
		d.Set("custom_pod_ant_affinity_preferred", custom_pod_ant_affinity_preferred)
	}
	if response.Conf.Tolerations != "" {
		tolerations := make([]interface{}, 0)
		if err := json.Unmarshal([]byte(response.Conf.Tolerations), &tolerations); err != nil {
			return errmsgs.WrapError(err)
		}
		allowedTolerationKeys := map[string]bool{"key": true, "operator": true, "value": true, "effect": true, "toleration_seconds": true}
		for i, data := range tolerations {
			custom_toleration := data.(map[string]interface{})
			if v, ok := custom_toleration["tolerationSeconds"]; ok {
				custom_toleration["toleration_seconds"] = v
			}
			clean := map[string]interface{}{}
			for k, v := range custom_toleration {
				if allowedTolerationKeys[k] {
					clean[k] = v
				}
			}
			tolerations[i] = clean
		}
		d.Set("custom_tolerations", tolerations)
	}
	d.Set("application_name", response.App.ApplicationName)
	d.Set("cluster_id", response.App.ClusterId)
	d.Set("replicas", response.App.Instances)
	packageType := strings.ToLower(response.App.ApplicationType)
	d.Set("package_type", response.App.ApplicationType)

	allDeploy := response.DeployGroups.DeployGroup

	// Image / Docker types: set image_url back; package_url is not maintained
	if packageType == "image" || packageType == "docker" {
		imageUrl := response.ImageInfo.ImageUrl
		if imageUrl == "" && len(allDeploy) > 0 {
			// Handle the case where ImageInfo is empty but PackageUrl stores the image address
			imageUrl = allDeploy[0].PackageUrl
		}
		d.Set("image_url", imageUrl)
	}

	envs := make(map[string]string)
	for _, e := range response.App.EnvList.Env {
		envs[e.Name] = e.Value
	}
	d.Set("envs", envs)
	d.Set("command", response.App.Cmd)
	d.Set("command_args", response.App.CmdArgs.CmdArg)
	d.Set("requests_m_cpu", response.App.RequestCpuM)
	d.Set("limit_m_cpu", response.App.LimitCpuM)
	d.Set("limit_mem", response.App.LimitMem)
	d.Set("requests_mem", response.App.RequestMem)

	for _, v := range allDeploy {
		if len(v.PackageVersion) > 0 {
			d.Set("package_version", v.PackageVersion)

		}

		// Only FatJar / War types maintain package_url
		if packageType != "image" && packageType != "docker" {
			if v.PackageUrl != "" {
				d.Set("package_url", v.PackageUrl)
			} else if v.PackagePublicUrl != "" {
				d.Set("package_url", v.PackagePublicUrl)
			}
		}

		for _, c := range v.Components.ComponentsItem {
			if strings.Contains(c.ComponentKey, "JDK") {
				d.Set("jdk", c.ComponentKey)
			}
		}
	}

	if len(response.App.EdasContainerVersion) > 0 {
		d.Set("edas_container_version", response.App.EdasContainerVersion)
	}
	intranet_slbs := make([]map[string]interface{}, 0)
	internet_slbs := make([]map[string]interface{}, 0)
	intranet_slb_id := ""
	internet_slb_id := ""
	if response.App.SlbInfo != "" {
		var slbinfos []interface{}
		err = json.Unmarshal([]byte(response.App.SlbInfo), &slbinfos)
		if err != nil {
			return errmsgs.WrapError(err)
		}
		for _, slbinfo := range slbinfos {
			slb := slbinfo.(map[string]interface{})
			if slb["addressType"] == "intranet" {
				intranet_slb_id = slb["slbId"].(string)
				if v, ok := slb["externalTrafficPolicy"]; ok && v.(string) != "" {
					d.Set("intranet_external_traffic_policy", v.(string))
				}
				for _, service_port := range slb["portMappings"].([]interface{}) {
					info := service_port.(map[string]interface{})
					port_data := info["servicePort"].(map[string]interface{})
					intranet_slbs = append(intranet_slbs, map[string]interface{}{
						"protocol":    info["loadBalancerProtocol"].(string),
						"port":        int(port_data["port"].(float64)),
						"target_port": int(port_data["targetPort"].(float64)),
					})

				}
			} else if slb["addressType"] == "internet" {
				internet_slb_id = slb["slbId"].(string)
				if v, ok := slb["externalTrafficPolicy"]; ok && v.(string) != "" {
					d.Set("internet_external_traffic_policy", v.(string))
				}
				for _, service_port := range slb["portMappings"].([]interface{}) {
					info := service_port.(map[string]interface{})
					port_data := info["servicePort"].(map[string]interface{})
					internet_slbs = append(internet_slbs, map[string]interface{}{
						"protocol":    info["loadBalancerProtocol"].(string),
						"port":        int(port_data["port"].(float64)),
						"target_port": int(port_data["targetPort"].(float64)),
					})
				}
			}
		}
	}
	d.Set("intranet_slb_id", intranet_slb_id)
	d.Set("intranet_service_port_infos", intranet_slbs)
	if len(intranet_slbs) == 1 {
		d.Set("intranet_slb_protocol", intranet_slbs[0]["protocol"].(string))
		d.Set("intranet_target_port", intranet_slbs[0]["target_port"].(int))
		d.Set("intranet_slb_port", intranet_slbs[0]["port"].(int))
	} else {
		d.Set("intranet_slb_protocol", nil)
		d.Set("intranet_target_port", nil)
		d.Set("intranet_slb_port", nil)
	}
	d.Set("internet_slb_id", internet_slb_id)
	d.Set("internet_service_port_infos", internet_slbs)
	if len(internet_slbs) == 1 {
		d.Set("internet_slb_protocol", internet_slbs[0]["protocol"].(string))
		d.Set("internet_target_port", internet_slbs[0]["target_port"].(int))
		d.Set("internet_slb_port", internet_slbs[0]["port"].(int))
	} else {
		d.Set("internet_slb_protocol", nil)
		d.Set("internet_target_port", nil)
		d.Set("internet_slb_port", nil)
	}
	if len(response.Conf.PreStop) > 0 {
		d.Set("pre_stop", response.Conf.PreStop)
	}
	if len(response.Conf.PostStart) > 0 {
		d.Set("post_start", response.Conf.PostStart)
	}
	if len(response.Conf.Liveness) > 0 {
		d.Set("liveness", response.Conf.Liveness)
	}
	if len(response.Conf.Readiness) > 0 {
		d.Set("readiness", response.Conf.Readiness)
	}
	d.Set("namespace", response.App.K8sNamespace)
	if len(response.Conf.K8sVolumeInfo) > 0 {
		k8sVolumeInfo := make(map[string]interface{})
		err = json.Unmarshal([]byte(response.Conf.K8sVolumeInfo), &k8sVolumeInfo)
		if err != nil {
			return errmsgs.WrapError(err)
		}
		configMountDescs, ok := k8sVolumeInfo["configMountDescs"]
		if ok {
			configmaps := make([]ConfigMaps, 0)
			err = json.Unmarshal([]byte(configMountDescs.(string)), &configmaps)
			if err != nil {
				return errmsgs.WrapError(err)
			}
			config_mount_descs := make([]map[string]interface{}, 0)
			for _, v := range configmaps {
				config_mount_descs = append(config_mount_descs, map[string]interface{}{
					"name":       v.Name,
					"type":       v.Type,
					"mount_path": v.MountPath,
				})
			}
			d.Set("config_mount_descs", config_mount_descs)
		}

		pvcMountDescs, ok := k8sVolumeInfo["pvcMountDescs"]
		if ok {
			pvcmounts := make([]PvcMountDescs, 0)
			err = json.Unmarshal([]byte(pvcMountDescs.(string)), &pvcmounts)
			if err != nil {
				return errmsgs.WrapError(err)
			}
			pvc_mount_descs := make([]map[string]interface{}, 0)
			for _, v := range pvcmounts {
				mountPaths := make([]map[string]interface{}, 0)
				for _, vm := range v.MountPaths {
					mountPaths = append(mountPaths, map[string]interface{}{
						"mount_path": vm.MountPath,
						"read_only":  vm.ReadOnly,
					})
				}
				pvc_mount_descs = append(pvc_mount_descs, map[string]interface{}{
					"pvc_name":    v.PvcName,
					"mount_paths": mountPaths,
				})
			}
			d.Set("pvc_mount_descs", pvc_mount_descs)
		}
	}
	if response.Conf.K8sLocalvolumeInfo != "" {
		K8sLocalvolumeInfo := make(map[string]interface{})
		err = json.Unmarshal([]byte(response.Conf.K8sLocalvolumeInfo), &K8sLocalvolumeInfo)
		if err != nil {
			return errmsgs.WrapError(err)
		}
		localVolumeDOs, ok := K8sLocalvolumeInfo["localVolumeDOs"]
		local_volumes := make([]map[string]string, 0)
		if ok {
			localVolumes := localVolumeDOs.([]interface{})
			for _, lv := range localVolumes {
				v := lv.(map[string]interface{})
				local_volume := map[string]string{
					"mount_path": v["mountPath"].(string),
					"node_path":  v["nodePath"].(string),
				}
				lv_type, ok := v["type"]
				if ok {
					local_volume["type"] = lv_type.(string)

				} else {
					local_volume["type"] = ""
				}
				local_volumes = append(local_volumes, local_volume)
			}
		}
		d.Set("local_volume", local_volumes)
	}
	if response.App.HostAliases != "" {
		host_aliases := make([]map[string]interface{}, 0)
		err = json.Unmarshal([]byte(response.App.HostAliases), &host_aliases)
		if err != nil {
			return errmsgs.WrapError(err)
		}
		d.Set("host_aliases", host_aliases)
	}
	return nil
}

func resourceAlibabacloudStackEdasK8sApplicationUpdate(d *schema.ResourceData, meta interface{}) error {
	if err := noUpdatesAllowedCheck(d, []string{"namespace"}); err != nil {
		return err
	}

	client := meta.(*connectivity.AlibabacloudStackClient)
	edasService := EdasService{client}
	var partialKeys []string

	// Check whether the app has already bound an SLB
	appobj, err := edasService.DescribeEdasK8sApplication(d.Id())
	if err != nil {
		return errmsgs.WrapError(err)
	}
	intranet_slb_unset := true
	internet_slb_unset := true
	intranet_slb_name := ""
	internet_slb_name := ""
	if appobj.App.SlbInfo != "" {
		var slbinfos []interface{}
		err = json.Unmarshal([]byte(appobj.App.SlbInfo), &slbinfos)
		if err != nil {
			return errmsgs.WrapError(err)
		}
		for _, slbinfo := range slbinfos {
			slb := slbinfo.(map[string]interface{})
			if slb["addressType"] == "intranet" {
				intranet_slb_unset = false
				if v, ok := slb["name"]; ok {
					intranet_slb_name = v.(string)
				} else if v, ok := slb["slbName"]; ok {
					intranet_slb_name = v.(string)
				}
			} else if slb["addressType"] == "internet" {
				internet_slb_unset = false
				if v, ok := slb["name"]; ok {
					internet_slb_name = v.(string)
				} else if v, ok := slb["slbName"]; ok {
					internet_slb_name = v.(string)
				}
			}
		}
	}
	d.Partial(true)
	intranetSlbIdInConfig := isConfigAttrSet(d, "intranet_slb_id")
	intranetPortInfosInConfig := isConfigAttrSet(d, "intranet_service_port_infos")
	log.Printf("[DEBUG] intranet slb unset=%v, slbIdInConfig=%v, portInfosInConfig=%v, slbName=%s", intranet_slb_unset, intranetSlbIdInConfig, intranetPortInfosInConfig, intranet_slb_name)
	if intranet_slb_unset {
		bind_slb_err := K8sBindSlb("intranet", intranet_slb_unset, d, meta)
		if bind_slb_err != nil {
			return errmsgs.WrapError(bind_slb_err)
		}
	} else {
		if !intranetSlbIdInConfig && !intranetPortInfosInConfig {
			oldSlbId, _ := d.GetChange("intranet_slb_id")
			err = DeleteK8sSlb("intranet", oldSlbId.(string), intranet_slb_name, d, meta)
			if err != nil {
				return errmsgs.WrapError(err)
			}
		} else if d.HasChange("intranet_service_port_infos") {
			_, newPortInfos := d.GetChange("intranet_service_port_infos")
			if len(newPortInfos.([]interface{})) == 0 {
				oldSlbId, _ := d.GetChange("intranet_slb_id")
				err = DeleteK8sSlb("intranet", oldSlbId.(string), intranet_slb_name, d, meta)
				if err != nil {
					return errmsgs.WrapError(err)
				}
			} else {
				bind_slb_err := K8sBindSlb("intranet", intranet_slb_unset, d, meta)
				if bind_slb_err != nil {
					return errmsgs.WrapError(bind_slb_err)
				}
			}
		} else if d.HasChange("intranet_slb_id") {
			oldSlbId, _ := d.GetChange("intranet_slb_id")
			err = DeleteK8sSlb("intranet", oldSlbId.(string), intranet_slb_name, d, meta)
			if err != nil {
				return errmsgs.WrapError(err)
			}
			_, newSlbId := d.GetChange("intranet_slb_id")
			if newSlbId.(string) != "" {
				bind_slb_err := K8sBindSlb("intranet", true, d, meta)
				if bind_slb_err != nil {
					return errmsgs.WrapError(bind_slb_err)
				}
			}
		}
	}

	internetSlbIdInConfig := isConfigAttrSet(d, "internet_slb_id")
	internetPortInfosInConfig := isConfigAttrSet(d, "internet_service_port_infos")
	log.Printf("[DEBUG] internet slb unset=%v, slbIdInConfig=%v, portInfosInConfig=%v, slbName=%s", internet_slb_unset, internetSlbIdInConfig, internetPortInfosInConfig, internet_slb_name)
	if internet_slb_unset {
		bind_slb_err := K8sBindSlb("internet", internet_slb_unset, d, meta)
		if bind_slb_err != nil {
			return errmsgs.WrapError(bind_slb_err)
		}
	} else {
		if !internetSlbIdInConfig && !internetPortInfosInConfig {
			oldSlbId, _ := d.GetChange("internet_slb_id")
			err = DeleteK8sSlb("internet", oldSlbId.(string), internet_slb_name, d, meta)
			if err != nil {
				return errmsgs.WrapError(err)
			}
		} else if d.HasChange("internet_service_port_infos") {
			_, newPortInfos := d.GetChange("internet_service_port_infos")
			if len(newPortInfos.([]interface{})) == 0 {
				oldSlbId, _ := d.GetChange("internet_slb_id")
				err = DeleteK8sSlb("internet", oldSlbId.(string), internet_slb_name, d, meta)
				if err != nil {
					return errmsgs.WrapError(err)
				}
			} else {
				bind_slb_err := K8sBindSlb("internet", internet_slb_unset, d, meta)
				if bind_slb_err != nil {
					return errmsgs.WrapError(bind_slb_err)
				}
			}
		} else if d.HasChange("internet_slb_id") {
			oldSlbId, _ := d.GetChange("internet_slb_id")
			err = DeleteK8sSlb("internet", oldSlbId.(string), internet_slb_name, d, meta)
			if err != nil {
				return errmsgs.WrapError(err)
			}
			_, newSlbId := d.GetChange("internet_slb_id")
			if newSlbId.(string) != "" {
				bind_slb_err := K8sBindSlb("internet", true, d, meta)
				if bind_slb_err != nil {
					return errmsgs.WrapError(bind_slb_err)
				}
			}
		}
	}

	if !d.IsNewResource() && d.HasChanges("limit_m_cpu", "requests_m_cpu", "limit_mem", "requests_mem") {
		err = K8sAppConfiguration(d, meta)
		if err != nil {
			return errmsgs.WrapError(err)
		}
	}
	request := client.NewCommonRequest("POST", "Edas", "2017-08-01", "DeployK8sApplication", "/pop/v5/k8s/acs/k8s_apps")
	request.QueryParams["RegionId"] = client.RegionId
	request.QueryParams["AppId"] = d.Id()

	packageType := d.Get("package_type").(string)
	if strings.ToLower(packageType) == "image" {
		if d.HasChange("image_url") {
			partialKeys = append(partialKeys, "image_url")
		}
		request.QueryParams["Image"] = d.Get("image_url").(string)
		if len(request.QueryParams["Image"]) == 0 {
			return errmsgs.WrapError(errmsgs.Error("image_url is needed for creating image k8s application"))
		}
	} else {
		if d.HasChange("package_url") {
			partialKeys = append(partialKeys, "package_url")
		}
		request.QueryParams["PackageUrl"] = d.Get("package_url").(string)
		if len(request.QueryParams["PackageUrl"]) == 0 {
			return errmsgs.WrapError(errmsgs.Error("package_url is needed for creating fatjar k8s application"))
		}
		if d.HasChange("package_version") {
			partialKeys = append(partialKeys, "package_version")
		}
		request.QueryParams["PackageVersion"] = d.Get("package_version").(string)

		if d.HasChange("jdk") {
			partialKeys = append(partialKeys, "jdk")
		}
		request.QueryParams["JDK"] = d.Get("jdk").(string)
		if len(request.QueryParams["JDK"]) == 0 {
			return errmsgs.WrapError(errmsgs.Error("jdk is needed for creating non-image k8s application"))
		}
		if strings.ToLower(packageType) == "war" {
			var webContainer string
			var edasContainer string
			if d.HasChange("web_container") {
				partialKeys = append(partialKeys, "web_container")
			}
			webContainer = d.Get("web_container").(string)

			if d.HasChange("edas_container_version") {
				partialKeys = append(partialKeys, "edas_container_version")
			}
			edasContainer = d.Get("edas_container_version").(string)
			if len(webContainer) == 0 && len(edasContainer) == 0 {
				return errmsgs.WrapError(errmsgs.Error("web_container or edas_container_version is needed for updating war k8s application"))
			}
			request.QueryParams["WebContainer"] = webContainer
			request.QueryParams["EdasContainerVersion"] = edasContainer
		}
	}

	if d.HasChange("replicas") {
		partialKeys = append(partialKeys, "replicas")
	}
	replicas := d.Get("replicas").(int)
	request.QueryParams["Replicas"] = fmt.Sprintf("%d", replicas)

	// if d.HasChange("limit_mem") {
	// 	partialKeys = append(partialKeys, "limit_mem")
	// }
	// request.QueryParams["MemoryLimit"] = fmt.Sprintf("%d", d.Get("limit_mem").(int))

	// if d.HasChange("requests_mem") {
	// 	partialKeys = append(partialKeys, "requests_mem")
	// }
	// request.QueryParams["MemoryRequest"] = fmt.Sprintf("%d", d.Get("requests_mem").(int))

	if d.HasChange("command") {
		partialKeys = append(partialKeys, "command")
	}
	request.QueryParams["Command"] = d.Get("command").(string)

	if d.HasChange("command_args") {
		partialKeys = append(partialKeys, "command_args")
	}
	commands, err := edasService.GetK8sCommandArgsForDeploy(d.Get("command_args").([]interface{}))
	if err != nil {
		return errmsgs.WrapError(err)
	}
	request.QueryParams["Args"] = commands

	if d.HasChange("envs") {
		partialKeys = append(partialKeys, "envs")
	}
	envs, err := edasService.GetK8sEnvs(d.Get("envs").(map[string]interface{}))
	if err != nil {
		return errmsgs.WrapError(err)
	}
	request.QueryParams["Envs"] = envs

	if d.HasChange("pre_stop") {
		if !edasService.PreStopEqual(d.GetChange("pre_stop")) {
			partialKeys = append(partialKeys, "pre_stop")
		}
	}
	request.QueryParams["PreStop"] = d.Get("pre_stop").(string)

	if d.HasChange("post_start") {
		if !edasService.PostStartEqual(d.GetChange("post_start")) {
			partialKeys = append(partialKeys, "post_start")
		}
	}
	request.QueryParams["PostStart"] = d.Get("post_start").(string)

	if d.HasChange("liveness") {
		if !edasService.LivenessEqual(d.GetChange("liveness")) {
			partialKeys = append(partialKeys, "liveness")
		}
	}
	request.QueryParams["Liveness"] = d.Get("liveness").(string)

	if d.HasChange("readiness") {
		if !edasService.ReadinessEqual(d.GetChange("readiness")) {
			partialKeys = append(partialKeys, "readiness")
		}
	}
	request.QueryParams["Readiness"] = d.Get("readiness").(string)

	if d.HasChange("nas_id") {
		partialKeys = append(partialKeys, "nas_id")
	}
	request.QueryParams["NasId"] = d.Get("nas_id").(string)

	if d.HasChange("mount_descs") {
		partialKeys = append(partialKeys, "mount_descs")
	}
	request.QueryParams["MountDescs"] = d.Get("mount_descs").(string)

	if d.HasChange("config_mount_descs") {
		partialKeys = append(partialKeys, "config_mount_descs")
	}
	configmaps, err := edasService.GetK8sConfigMaps(d.Get("config_mount_descs").([]interface{}))
	if err != nil {
		return errmsgs.WrapError(err)
	}
	request.QueryParams["ConfigMountDescs"] = configmaps

	if d.HasChange("local_volume") {
		partialKeys = append(partialKeys, "local_volume")
	}
	local_volumes, err := edasService.GetK8sLocalVolumes(d.Get("local_volume").([]interface{}))
	if err != nil {
		return errmsgs.WrapError(err)
	}
	request.QueryParams["LocalVolume"] = local_volumes

	if d.HasChange("pvc_mount_descs") {
		partialKeys = append(partialKeys, "pvc_mount_descs")
	}
	pvc_mount_descs, err := edasService.GetK8sPvcMountDescs(d.Get("pvc_mount_descs").([]interface{}))
	if err != nil {
		return errmsgs.WrapError(err)
	}
	request.QueryParams["PvcMountDescs"] = pvc_mount_descs

	if !d.IsNewResource() && d.HasChanges("custom_node_affinity_require", "custom_node_affinity_preferred", "custom_pod_affinity_require", "custom_pod_affinity_preferred", "custom_pod_ant_affinity_require", "custom_pod_ant_affinity_preferred") {
		custom_args := BuildCustomArgs(d)
		if len(custom_args) > 0 {
			data, err := json.Marshal(custom_args)
			if err != nil {
				return fmt.Errorf("custom args data to marshal JSON failed: %w \n%v", err, custom_args)
			}
			request.QueryParams["CustomAffinity"] = string(data)
		}
		partialKeys = append(partialKeys, "custom_args")
	}
	if !d.IsNewResource() && d.HasChange("custom_tolerations") {
		if data, err := buildCustomTolerationsParam(d); err != nil {
			return err
		} else {
			request.QueryParams["CustomTolerations"] = string(data)
			partialKeys = append(partialKeys, "custom_tolerations")
		}
	}
	// if d.HasChange("requests_m_cpu") {
	// 	partialKeys = append(partialKeys, "requests_m_cpu")
	// }
	// request.QueryParams["McpuRequest"] = fmt.Sprintf("%d", d.Get("requests_m_cpu").(int))

	// if d.HasChange("limit_m_cpu") {
	// 	partialKeys = append(partialKeys, "limit_m_cpu")
	// }
	// request.QueryParams["McpuLimit"] = fmt.Sprintf("%d", d.Get("limit_m_cpu").(int))

	var setHostaliases bool
	if v, ok := d.GetOk("host_aliases"); ok && d.HasChange("host_aliases") {
		partialKeys = append(partialKeys, "host_aliases")
		if d.IsNewResource() && len(v.([]interface{})) > 0 {
			setHostaliases = true
		}
	}

	host_aliases, err := json.Marshal(d.Get("host_aliases").([]interface{}))
	if err != nil {
		return fmt.Errorf("slb host_aliases data to marshal JSON failed: %w", err)
	}
	request.QueryParams["HostAliases"] = string(host_aliases)

	if !d.IsNewResource() && len(partialKeys) > 0 || setHostaliases {
		if v, ok := d.GetOk("update_type"); ok && v.(string) != "" && replicas > 1 {
			partialKeys = append(partialKeys, "update_type")
			update_type := d.Get("update_type").(string)
			update_batch := d.Get("update_batch").(int)
			if update_batch < 2 {
				return errmsgs.WrapError(errmsgs.Error("`update_batch` must be greater than 2"))
			}
			update_release_type := d.Get("update_release_type").(string)
			gray_update_strategy := ""
			if v, ok := d.GetOk("update_gray"); ok {
				update_gray := v.(int)
				gray_update_strategy = fmt.Sprintf(",\"grayUpdate\":{\"gray\":%d}", update_gray)
			}
			if update_release_type == "auto" {
				update_batch_wait_time := d.Get("update_batch_wait_time").(int)
				request.QueryParams["UpdateStrategy"] = fmt.Sprintf("{\"type\":\"%s\",\"batchUpdate\":{\"batch\":%d,\"releaseType\":\"%s\",\"batchWaitTime\":%d}%s}", update_type, update_batch, update_release_type, update_batch_wait_time, gray_update_strategy)
			} else {
				request.QueryParams["UpdateStrategy"] = fmt.Sprintf("{\"type\":\"%s\",\"batchUpdate\":{\"batch\":%d,\"releaseType\":\"%s\"}%s}", update_type, update_batch, update_release_type, gray_update_strategy)
			}
		}
		// Add bounded retries to DeployK8sApplication calls, retrying only on retryable errors such as ServiceUnavailable / Throttling
		deployWait := incrementalWait(2*time.Second, 4*time.Second)
		var changeOrderId string
		err = resource.Retry(30*time.Second, func() *resource.RetryError {
			bresponse, retryErr := client.ProcessCommonRequest(request)
			addDebug(request.GetActionName(), bresponse, request, request.QueryParams)
			if retryErr != nil {
				if errmsgs.NeedRetry(retryErr) || errmsgs.IsExpectedErrors(retryErr, errmsgs.ServiceUnavailable, errmsgs.Throttling, errmsgs.ThrottlingUser) {
					deployWait()
					return resource.RetryableError(retryErr)
				}
				errmsg := ""
				if bresponse != nil {
					errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
				}
				return resource.NonRetryableError(errmsgs.WrapErrorf(retryErr, errmsgs.RequestV1ErrorMsg, d.Id(), request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg))
			}
			response := make(map[string]interface{})
			retryErr = json.Unmarshal(bresponse.GetHttpContentBytes(), &response)
			if retryErr != nil {
				return resource.NonRetryableError(retryErr)
			}
			if fmt.Sprint(response["Code"]) != "200" {
				return resource.NonRetryableError(errmsgs.WrapError(errmsgs.Error("deploy k8s application failed for " + fmt.Sprint(response["Message"]))))
			}
			if v, ok := response["ChangeOrderId"].(string); ok {
				changeOrderId = v
			}
			return nil
		})
		if err != nil {
			return err
		}

		if changeOrderId != "" {
			stateConf := BuildStateConf([]string{"0", "1", "9"}, []string{"2"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, edasService.EdasChangeOrderStatusRefreshFunc(changeOrderId, []string{"3", "6", "10"}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errmsgs.WrapErrorf(err, errmsgs.IdMsg, d.Id())
			}
		}
		//for _, key := range partialKeys {
		//	d.SetPartial(key)
		//}
	}
	d.Partial(false)
	return nil
}

func resourceAlibabacloudStackEdasK8sApplicationDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	edasService := EdasService{client}

	if d.Id() == "" {
		return nil
	}

	// request := edas.CreateDeleteK8sApplicationRequest()
	request := client.NewCommonRequest("DELETE", "Edas", "2017-08-01", "DeleteK8sApplication", "/pop/v5/k8s/acs/k8s_apps")
	request.QueryParams["RegionId"] = client.RegionId
	request.QueryParams["AppId"] = d.Id()
	request.Headers["x-acs-content-type"] = "application/json"
	request.Headers["Content-Type"] = "application/json"
	wait := incrementalWait(1*time.Second, 2*time.Second)
	err := resource.Retry(d.Timeout(schema.TimeoutDelete), func() *resource.RetryError {
		bresponse, err := client.ProcessCommonRequest(request)
		addDebug(request.GetActionName(), bresponse, request, request.QueryParams)
		if err != nil {
			if errmsgs.IsExpectedErrors(err, errmsgs.ThrottlingUser) {
				wait()
				return resource.RetryableError(err)
			}
			errmsg := ""
			if bresponse != nil {
				errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
			}
			err = errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, d.Id(), request.GetActionName(), errmsgs.AlibabacloudStackSdkGoERROR, errmsg)

			return resource.NonRetryableError(err)
		}
		response := make(map[string]interface{})
		_ = json.Unmarshal(bresponse.GetHttpContentBytes(), &response)
		if fmt.Sprint(response["Code"]) != "200" {
			message := ""
			if v, ok := response["Message"].(string); ok {
				message = v
			}
			if strings.Contains(strings.ToLower(message), "appid is invalid") {
				return nil
			}
			return resource.NonRetryableError(errmsgs.Error("Delete k8s application failed for " + message))
		}
		changeOrderId := ""
		if v, ok := response["ChangeOrderId"].(string); ok {
			changeOrderId = v
		}
		if changeOrderId != "" {
			stateConf := BuildStateConf([]string{"0", "1"}, []string{"3"}, d.Timeout(schema.TimeoutDelete), 5*time.Second, edasService.EdasChangeOrderStatusRefreshFunc(changeOrderId, []string{"2", "6", "10"}))
			if _, err := stateConf.WaitForState(); err != nil {
				return nil
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return nil
}

func K8sBindSlb(net_type string, isnew bool, d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	edasService := EdasService{client}
	action := "BindK8sSlb"
	method := "POST"
	if !isnew {
		action = "UpdateK8sSlb"
		method = "PUT"
	}
	request := client.NewCommonRequest(method, "Edas", "2017-08-01", action, "/pop/v5/k8s/acs/k8s_slb_binding")
	request.Headers["x-acs-content-type"] = "application/json"
	request.Headers["Content-Type"] = "application/json"
	request.QueryParams["RegionId"] = client.RegionId
	request.QueryParams["AppId"] = d.Id()
	request.QueryParams["ClusterId"] = d.Get("cluster_id").(string)
	request.QueryParams["Type"] = net_type
	request.QueryParams["SlbId"] = d.Get(fmt.Sprintf("%s_slb_id", net_type)).(string)
	request.QueryParams["Scheduler"] = d.Get(fmt.Sprintf("%s_scheduler", net_type)).(string)
	request.QueryParams["ExternalTrafficPolicy"] = d.Get(fmt.Sprintf("%s_external_traffic_policy", net_type)).(string)
	service_port_infos := make([]map[string]interface{}, 0)
	if v, ok := d.GetOk(fmt.Sprintf("%s_service_port_infos", net_type)); ok && len(v.([]interface{})) > 0 {
		for _, info := range v.([]interface{}) {
			service_port_info := info.(map[string]interface{})
			service_port_infos = append(service_port_infos, map[string]interface{}{
				"protocol":             "TCP",
				"port":                 service_port_info["port"].(int),
				"targetPort":           service_port_info["target_port"].(int),
				"loadBalancerProtocol": service_port_info["protocol"].(string),
			})
		}
	} else {
		v1, ok1 := d.GetOk(fmt.Sprintf("%s_target_port", net_type))
		v2, ok2 := d.GetOk(fmt.Sprintf("%s_slb_port", net_type))
		v3, ok3 := d.GetOk(fmt.Sprintf("%s_slb_protocol", net_type))
		if ok1 && ok2 && ok3 {
			service_port_infos = append(service_port_infos, map[string]interface{}{
				"protocol":             "TCP",
				"port":                 v2.(int),
				"targetPort":           v1.(int),
				"loadBalancerProtocol": v3.(string),
			})
		}
	}
	if len(service_port_infos) > 0 {
		request.QueryParams["SlbProtocol"] = service_port_infos[0]["loadBalancerProtocol"].(string)
		request.QueryParams["TargetPort"] = fmt.Sprintf("%d", service_port_infos[0]["targetPort"].(int))
		request.QueryParams["Port"] = fmt.Sprintf("%d", service_port_infos[0]["port"].(int))
		data, err := json.Marshal(service_port_infos)
		if err != nil {
			return fmt.Errorf("slb service_port_infos data to marshal JSON failed: %w", err)
		}
		request.QueryParams["ServicePortInfos"] = string(data)
		bresponse, err := client.ProcessCommonRequest(request)
		addDebug(fmt.Sprintf("%s: %s", action, net_type), bresponse, request, request.QueryParams)
		if err != nil {
			errmsg := ""
			if bresponse != nil {
				errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
			}
			return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_edas_k8s_application", action, errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
		}
		response := make(map[string]interface{})
		_ = json.Unmarshal(bresponse.GetHttpContentBytes(), &response)
		if fmt.Sprint(response["Code"]) != "200" {
			return errmsgs.WrapError(fmt.Errorf("%s Failed , response: %#v", action, response))
		}
		var ChangeOrderId string
		if v, ok := response["ChangeOrderId"]; ok && v != "" {
			ChangeOrderId = v.(string)
		} else {
			time.Sleep(time.Duration(60) * time.Second)
			return nil
		}
		stateConf := BuildStateConf([]string{"0", "1"}, []string{"2"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, edasService.EdasChangeOrderStatusRefreshFunc(ChangeOrderId, []string{"3", "6", "10"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_edas_k8s_application", action, errmsgs.AlibabacloudStackSdkGoERROR, "")
		}
		time.Sleep(time.Duration(10) * time.Second)
	}
	return nil
}

func DeleteK8sSlb(net_type string, slbId string, slbName string, d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	action := "BindK8sSlb"
	err := resource.Retry(5*time.Minute, func() *resource.RetryError {
		request := client.NewCommonRequest("DELETE", "Edas", "2017-08-01", action, "/pop/v5/k8s/acs/k8s_slb_binding")
		request.QueryParams["RegionId"] = client.RegionId
		request.QueryParams["AppId"] = d.Id()
		request.QueryParams["ClusterId"] = d.Get("cluster_id").(string)
		request.QueryParams["Type"] = net_type
		request.QueryParams["SlbId"] = slbId
		request.QueryParams["SlbName"] = slbName
		request.Headers["x-acs-content-type"] = "application/json"
		request.Headers["Content-Type"] = "application/json"
		bresponse, err := client.ProcessCommonRequest(request)
		addDebug("DeleteK8sSlb", bresponse, request, request.QueryParams)
		if err != nil {
			errmsg := ""
			if bresponse != nil {
				errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
			}
			return resource.NonRetryableError(errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_edas_k8s_application", "DeleteK8sSlb", errmsgs.AlibabacloudStackSdkGoERROR, errmsg))
		}
		response := make(map[string]interface{})
		_ = json.Unmarshal(bresponse.GetHttpContentBytes(), &response)
		if fmt.Sprint(response["Code"]) != "200" {
			msg := fmt.Sprint(response["Message"])
			if strings.Contains(msg, "ongoing application tasks") || strings.Contains(msg, "There are ongoing application tasks") {
				return resource.RetryableError(fmt.Errorf("BindK8sSlb Failed , response: %#v", response))
			}
			return resource.NonRetryableError(fmt.Errorf("BindK8sSlb Failed , response: %#v", response))
		}
		return nil
	})
	if err != nil {
		return err
	}

	// Poll application state until the SLB is actually removed (async operation)
	edasService := EdasService{client}
	return resource.Retry(3*time.Minute, func() *resource.RetryError {
		appobj, err := edasService.DescribeEdasK8sApplication(d.Id())
		if err != nil {
			return resource.NonRetryableError(err)
		}
		if appobj == nil || appobj.App.SlbInfo == "" {
			return nil
		}
		var slbinfos []interface{}
		if jsonErr := json.Unmarshal([]byte(appobj.App.SlbInfo), &slbinfos); jsonErr != nil {
			return resource.NonRetryableError(jsonErr)
		}
		for _, slbinfo := range slbinfos {
			slb := slbinfo.(map[string]interface{})
			if slb["addressType"] == net_type {
				return resource.RetryableError(fmt.Errorf("SLB %s still bound to application", net_type))
			}
		}
		return nil
	})
}

func K8sAppConfiguration(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AlibabacloudStackClient)
	edasService := EdasService{client}
	request := client.NewCommonRequest("PUT", "Edas", "2017-08-01", "K8sAppConfiguration", "/pop/v5/k8s/acs/k8sAppConfiguration")
	request.QueryParams["RegionId"] = client.RegionId
	request.QueryParams["AppId"] = d.Id()
	request.QueryParams["ClusterId"] = d.Get("cluster_id").(string)
	request.QueryParams["Namespace"] = d.Get("namespace").(string)
	request.QueryParams["McpuLimit"] = fmt.Sprintf("%d", d.Get("limit_m_cpu").(int))
	request.QueryParams["McpuRequest"] = fmt.Sprintf("%d", d.Get("requests_m_cpu").(int))
	request.QueryParams["MemoryLimit"] = fmt.Sprintf("%d", d.Get("limit_mem").(int))
	request.QueryParams["MemoryRequest"] = fmt.Sprintf("%d", d.Get("requests_mem").(int))
	request.Headers["x-acs-content-type"] = "application/json"
	request.Headers["Content-Type"] = "application/json"
	bresponse, err := client.ProcessCommonRequest(request)
	addDebug("K8sAppConfiguration", bresponse, request, request.QueryParams)
	if err != nil {
		errmsg := ""
		if bresponse != nil {
			errmsg = errmsgs.GetBaseResponseErrorMessage(bresponse.BaseResponse)
		}
		return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_edas_k8s_application", "K8sAppConfiguration", errmsgs.AlibabacloudStackSdkGoERROR, errmsg)
	}
	response := make(map[string]interface{})
	_ = json.Unmarshal(bresponse.GetHttpContentBytes(), &response)
	if fmt.Sprint(response["Code"]) != "200" {
		return errmsgs.WrapError(fmt.Errorf("K8sAppConfiguration Failed , response: %#v", response))
	}
	var ChangeOrderId string
	coid, ok := response["ChangeOrderId"]
	if !ok {
		coid, _ = response["Data"]
	}
	ChangeOrderId = coid.(string)
	stateConf := BuildStateConf([]string{"0", "1"}, []string{"2"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, edasService.EdasChangeOrderStatusRefreshFunc(ChangeOrderId, []string{"3", "6", "10"}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errmsgs.WrapErrorf(err, errmsgs.RequestV1ErrorMsg, "alibabacloudstack_edas_k8s_application", "K8sAppConfiguration", errmsgs.AlibabacloudStackSdkGoERROR, "")
	}
	return nil
}

func BuildMatchExpression(match_expressions []interface{}) []map[string]interface{} {
	expressions := make([]map[string]interface{}, 0)
	for _, match_expression := range match_expressions {
		match_expression_map := match_expression.(map[string]interface{})
		if match_expression_map["operator"] == "Exists" || match_expression_map["operator"] == "DoesNotExist" {
			expressions = append(expressions, map[string]interface{}{
				"key":      match_expression_map["key"],
				"operator": match_expression_map["operator"],
			})
		} else {
			expressions = append(expressions, map[string]interface{}{
				"key":      match_expression_map["key"],
				"operator": match_expression_map["operator"],
				"values":   match_expression_map["values"],
			})
		}
	}
	return expressions
}

func BuildCustomArgs(d *schema.ResourceData) map[string]interface{} {
	custom_args := make(map[string]interface{})

	// node_affinity
	node_affinity_require := make([]map[string]interface{}, 0)
	custom_node_affinity_requires := d.Get("custom_node_affinity_require").([]interface{})
	if len(custom_node_affinity_requires) > 0 {
		for _, custom_node_affinity_require := range custom_node_affinity_requires {
			custom_node_affinity_require_map := custom_node_affinity_require.(map[string]interface{})
			custom_node_affinity_require_match_expressions := custom_node_affinity_require_map["match_expressions"].([]interface{})
			expressions := BuildMatchExpression(custom_node_affinity_require_match_expressions)
			if len(custom_node_affinity_require_match_expressions) > 0 {
				node_affinity_require = append(node_affinity_require, map[string]interface{}{
					"matchExpressions": expressions,
				})
			}
		}
	}
	node_affinity_preferred := make([]map[string]interface{}, 0)
	custom_node_affinity_preferreds := d.Get("custom_node_affinity_preferred").([]interface{})
	if len(custom_node_affinity_preferreds) > 0 {
		for _, custom_node_affinity_preferred := range custom_node_affinity_preferreds {
			custom_node_affinity_preferred_map := custom_node_affinity_preferred.(map[string]interface{})
			weight := custom_node_affinity_preferred_map["weight"].(int)
			custom_node_affinity_preferred_match_expressions := custom_node_affinity_preferred_map["match_expressions"].([]interface{})
			expressions := BuildMatchExpression(custom_node_affinity_preferred_match_expressions)
			if len(custom_node_affinity_preferred_match_expressions) > 0 {
				node_affinity_preferred = append(node_affinity_preferred, map[string]interface{}{
					"weight": weight,
					"preference": map[string]interface{}{
						"matchExpressions": expressions,
					},
				})
			}
		}
	}
	if len(node_affinity_require) > 0 || len(node_affinity_preferred) > 0 {
		nodeAffinity := make(map[string]interface{})
		if len(node_affinity_require) > 0 {
			nodeAffinity["requiredDuringSchedulingIgnoredDuringExecution"] = map[string]interface{}{
				"nodeSelectorTerms": node_affinity_require,
			}
		}
		if len(node_affinity_preferred) > 0 {
			nodeAffinity["preferredDuringSchedulingIgnoredDuringExecution"] = node_affinity_preferred
		}
		custom_args["nodeAffinity"] = nodeAffinity
	}

	// pod_affinity
	pod_affinity_require := make([]map[string]interface{}, 0)
	custom_pod_affinity_requires := d.Get("custom_pod_affinity_require").([]interface{})
	if len(custom_pod_affinity_requires) > 0 {
		for _, custom_pod_affinity_require := range custom_pod_affinity_requires {
			custom_pod_affinity_require_map := custom_pod_affinity_require.(map[string]interface{})
			custom_pod_affinity_require_match_expressions := custom_pod_affinity_require_map["match_expressions"].([]interface{})
			expressions := BuildMatchExpression(custom_pod_affinity_require_match_expressions)
			k8s_namespace := custom_pod_affinity_require_map["k8s_namespace"].([]interface{})
			topology_key := custom_pod_affinity_require_map["topology_key"].(string)
			if len(custom_pod_affinity_require_match_expressions) > 0 {
				pod_affinity_require = append(pod_affinity_require, map[string]interface{}{
					"namespaces":  k8s_namespace,
					"topologyKey": topology_key,
					"labelSelector": map[string]interface{}{
						"matchExpressions": expressions,
					},
				})
			}
		}
	}
	pod_affinity_preferred := make([]map[string]interface{}, 0)
	custom_pod_affinity_preferreds := d.Get("custom_pod_affinity_preferred").([]interface{})
	if len(custom_pod_affinity_preferreds) > 0 {
		for _, custom_pod_affinity_preferred := range custom_pod_affinity_preferreds {
			custom_pod_affinity_preferred_map := custom_pod_affinity_preferred.(map[string]interface{})
			custom_pod_affinity_preferred_match_expressions := custom_pod_affinity_preferred_map["match_expressions"].([]interface{})
			expressions := BuildMatchExpression(custom_pod_affinity_preferred_match_expressions)
			k8s_namespace := custom_pod_affinity_preferred_map["k8s_namespace"].([]interface{})
			topology_key := custom_pod_affinity_preferred_map["topology_key"].(string)
			weight := custom_pod_affinity_preferred_map["weight"].(int)
			if len(expressions) > 0 {
				pod_affinity_preferred = append(pod_affinity_preferred, map[string]interface{}{
					"podAffinityTerm": map[string]interface{}{
						"namespaces":  k8s_namespace,
						"topologyKey": topology_key,
						"labelSelector": map[string]interface{}{
							"matchExpressions": expressions,
						},
					},
					"weight": weight,
				})
			}
		}
	}
	if len(pod_affinity_require) > 0 || len(pod_affinity_preferred) > 0 {
		podAffinity := make(map[string]interface{})
		if len(pod_affinity_require) > 0 {
			podAffinity["requiredDuringSchedulingIgnoredDuringExecution"] = pod_affinity_require
		}
		if len(pod_affinity_preferred) > 0 {
			podAffinity["preferredDuringSchedulingIgnoredDuringExecution"] = pod_affinity_preferred
		}
		custom_args["podAffinity"] = podAffinity
	}

	// pod_ant_affinity
	pod_ant_affinity_require := make([]map[string]interface{}, 0)
	custom_pod_ant_affinity_requires := d.Get("custom_pod_ant_affinity_require").([]interface{})
	if len(custom_pod_ant_affinity_requires) > 0 {
		for _, custom_pod_ant_affinity_require := range custom_pod_ant_affinity_requires {
			custom_pod_ant_affinity_require_map := custom_pod_ant_affinity_require.(map[string]interface{})
			custom_pod_ant_affinity_require_match_expressions := custom_pod_ant_affinity_require_map["match_expressions"].([]interface{})
			expressions := BuildMatchExpression(custom_pod_ant_affinity_require_match_expressions)
			k8s_namespace := custom_pod_ant_affinity_require_map["k8s_namespace"].([]interface{})
			topology_key := custom_pod_ant_affinity_require_map["topology_key"].(string)
			if len(expressions) > 0 {
				pod_ant_affinity_require = append(pod_ant_affinity_require, map[string]interface{}{
					"namespaces":  k8s_namespace,
					"topologyKey": topology_key,
					"labelSelector": map[string]interface{}{
						"matchExpressions": expressions,
					},
				})
			}
		}
	}
	pod_ant_affinity_preferred := make([]map[string]interface{}, 0)
	custom_pod_ant_affinity_preferreds := d.Get("custom_pod_ant_affinity_preferred").([]interface{})
	if len(custom_pod_ant_affinity_preferreds) > 0 {
		for _, custom_pod_ant_affinity_preferred := range custom_pod_ant_affinity_preferreds {
			custom_pod_ant_affinity_preferred_map := custom_pod_ant_affinity_preferred.(map[string]interface{})
			custom_pod_ant_affinity_preferred_match_expressions := custom_pod_ant_affinity_preferred_map["match_expressions"].([]interface{})
			expressions := BuildMatchExpression(custom_pod_ant_affinity_preferred_match_expressions)
			k8s_namespace := custom_pod_ant_affinity_preferred_map["k8s_namespace"].([]interface{})
			topology_key := custom_pod_ant_affinity_preferred_map["topology_key"].(string)
			weight := custom_pod_ant_affinity_preferred_map["weight"].(int)
			if len(expressions) > 0 {
				pod_ant_affinity_preferred = append(pod_ant_affinity_preferred, map[string]interface{}{
					"podAffinityTerm": map[string]interface{}{
						"namespaces":  k8s_namespace,
						"topologyKey": topology_key,
						"labelSelector": map[string]interface{}{
							"matchExpressions": expressions,
						},
					},
					"weight": weight,
				})
			}
		}
	}
	if len(pod_ant_affinity_require) > 0 || len(pod_ant_affinity_preferred) > 0 {
		podAntiAffinity := make(map[string]interface{})
		if len(pod_ant_affinity_require) > 0 {
			podAntiAffinity["requiredDuringSchedulingIgnoredDuringExecution"] = pod_ant_affinity_require
		}
		if len(pod_ant_affinity_preferred) > 0 {
			podAntiAffinity["preferredDuringSchedulingIgnoredDuringExecution"] = pod_ant_affinity_preferred
		}
		custom_args["podAntiAffinity"] = podAntiAffinity
	}
	return custom_args
}

func ReadAffinityArgs(affinity EdasK8sAppAffinity) ([]map[string]interface{}, []map[string]interface{}, []map[string]interface{}, []map[string]interface{}, []map[string]interface{}, []map[string]interface{}) {
	custom_node_affinity_require := make([]map[string]interface{}, 0)
	custom_node_affinity_preferred := make([]map[string]interface{}, 0)
	custom_pod_affinity_require := make([]map[string]interface{}, 0)
	custom_pod_affinity_preferred := make([]map[string]interface{}, 0)
	custom_pod_ant_affinity_require := make([]map[string]interface{}, 0)
	custom_pod_ant_affinity_preferred := make([]map[string]interface{}, 0)

	// node_affinity_require
	// RequiredDuringSchedulingIgnoredDuringExecution is a *struct pointer, nil check is required to avoid panic on dereference
	if affinity.NodeAffinity != nil && affinity.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution != nil {
		for _, node_affinity_require := range affinity.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution.NodeSelectorTerms {
			match_expressions := make([]map[string]interface{}, 0)
			for _, match_expression := range node_affinity_require.MatchExpressions {
				match_expressions = append(match_expressions, map[string]interface{}{
					"key":      match_expression.Key,
					"operator": match_expression.Operator,
					"values":   match_expression.Values,
				})
			}
			custom_node_affinity_require = append(custom_node_affinity_require, map[string]interface{}{
				"match_expressions": match_expressions,
			})
		}
	}

	// node_affinity_preferred
	// PreferredDuringSchedulingIgnoredDuringExecution is a []struct, ranging over a nil slice is safe
	if affinity.NodeAffinity != nil {
		for _, node_affinity_preferred := range affinity.NodeAffinity.PreferredDuringSchedulingIgnoredDuringExecution {
			match_expressions := make([]map[string]interface{}, 0)
			for _, match_expression := range node_affinity_preferred.Preference.MatchExpressions {
				match_expressions = append(match_expressions, map[string]interface{}{
					"key":      match_expression.Key,
					"operator": match_expression.Operator,
					"values":   match_expression.Values,
				})
			}
			custom_node_affinity_preferred = append(custom_node_affinity_preferred, map[string]interface{}{
				"match_expressions": match_expressions,
				"weight":            node_affinity_preferred.Weight,
			})
		}
	}

	// pod_affinity_require
	if affinity.PodAffinity != nil {
		for _, pod_affinity_require := range affinity.PodAffinity.RequiredDuringSchedulingIgnoredDuringExecution {
			match_expressions := make([]map[string]interface{}, 0)
			for _, match_expression := range pod_affinity_require.LabelSelector.MatchExpressions {
				match_expressions = append(match_expressions, map[string]interface{}{
					"key":      match_expression.Key,
					"operator": match_expression.Operator,
					"values":   match_expression.Values,
				})
			}
			custom_pod_affinity_require = append(custom_pod_affinity_require, map[string]interface{}{
				"match_expressions": match_expressions,
				"k8s_namespace":     pod_affinity_require.Namespaces,
				"topology_key":      pod_affinity_require.TopologyKey,
			})
		}
	}

	// pod_affinity_preferred
	if affinity.PodAffinity != nil {
		for _, pod_affinity_preferred := range affinity.PodAffinity.PreferredDuringSchedulingIgnoredDuringExecution {
			match_expressions := make([]map[string]interface{}, 0)
			for _, match_expression := range pod_affinity_preferred.PodAffinityTerm.LabelSelector.MatchExpressions {
				match_expressions = append(match_expressions, map[string]interface{}{
					"key":      match_expression.Key,
					"operator": match_expression.Operator,
					"values":   match_expression.Values,
				})
			}
			custom_pod_affinity_preferred = append(custom_pod_affinity_preferred, map[string]interface{}{
				"match_expressions": match_expressions,
				"k8s_namespace":     pod_affinity_preferred.PodAffinityTerm.Namespaces,
				"topology_key":      pod_affinity_preferred.PodAffinityTerm.TopologyKey,
				"weight":            pod_affinity_preferred.Weight,
			})
		}
	}

	// pod_ant_affinity_require
	if affinity.PodAntiAffinity != nil {
		for _, pod_ant_affinity_require := range affinity.PodAntiAffinity.RequiredDuringSchedulingIgnoredDuringExecution {
			match_expressions := make([]map[string]interface{}, 0)
			for _, match_expression := range pod_ant_affinity_require.LabelSelector.MatchExpressions {
				match_expressions = append(match_expressions, map[string]interface{}{
					"key":      match_expression.Key,
					"operator": match_expression.Operator,
					"values":   match_expression.Values,
				})
			}
			custom_pod_ant_affinity_require = append(custom_pod_ant_affinity_require, map[string]interface{}{
				"match_expressions": match_expressions,
				"k8s_namespace":     pod_ant_affinity_require.Namespaces,
				"topology_key":      pod_ant_affinity_require.TopologyKey,
			})
		}
	}

	// pod_ant_affinity_preferred
	if affinity.PodAntiAffinity != nil {
		for _, pod_ant_affinity_preferred := range affinity.PodAntiAffinity.PreferredDuringSchedulingIgnoredDuringExecution {
			match_expressions := make([]map[string]interface{}, 0)
			for _, match_expression := range pod_ant_affinity_preferred.PodAffinityTerm.LabelSelector.MatchExpressions {
				match_expressions = append(match_expressions, map[string]interface{}{
					"key":      match_expression.Key,
					"operator": match_expression.Operator,
					"values":   match_expression.Values,
				})
			}
			custom_pod_ant_affinity_preferred = append(custom_pod_ant_affinity_preferred, map[string]interface{}{
				"match_expressions": match_expressions,
				"k8s_namespace":     pod_ant_affinity_preferred.PodAffinityTerm.Namespaces,
				"topology_key":      pod_ant_affinity_preferred.PodAffinityTerm.TopologyKey,
				"weight":            pod_ant_affinity_preferred.Weight,
			})
		}
	}

	return custom_node_affinity_require, custom_node_affinity_preferred, custom_pod_affinity_require, custom_pod_affinity_preferred, custom_pod_ant_affinity_require, custom_pod_ant_affinity_preferred
}

func buildCustomTolerationsParam(d *schema.ResourceData) (string, error) {
	custom_tolerations := []interface{}{}
	count := d.Get("custom_tolerations.#").(int)
	for index := 0; index < count; index++ {
		prexKey := fmt.Sprintf("custom_tolerations.%d.", index)
		custom_toleration := map[string]interface{}{
			"key":      d.Get(prexKey + "key"),
			"operator": d.Get(prexKey + "operator"),
			"effect":   d.Get(prexKey + "effect"),
		}
		if v, ok := d.GetOk(prexKey + "value"); ok && d.Get(prexKey+"operator") != "Exists" {
			custom_toleration["value"] = v
		}
		if v, ok := d.GetOk(prexKey + "toleration_seconds"); ok {
			if custom_toleration["effect"] != "NoExecute" {
				return "", fmt.Errorf("%s.effect: Invalid value: \"%s\": effect must be 'NoExecute' when `toleration_seconds` is set", prexKey, custom_toleration["effect"])
			}
			custom_toleration["tolerationSeconds"] = v
		}
		custom_tolerations = append(custom_tolerations, custom_toleration)
	}

	data, err := json.Marshal(custom_tolerations)
	if err != nil {
		return "", fmt.Errorf("custom tolerations data to marshal JSON failed: %w \n%v", err, custom_tolerations)
	}
	return string(data), nil
}

// isConfigAttrSet checks whether the given key is explicitly set in the Terraform configuration.
// This is necessary for Computed fields where d.Get/d.HasChange cannot distinguish between
// "user removed from config" and "keep the current state value".
func isConfigAttrSet(d *schema.ResourceData, key string) bool {
	config := d.GetRawConfig()
	if config.IsNull() || !config.Type().IsObjectType() {
		return false
	}
	m := config.AsValueMap()
	if m == nil {
		return false
	}
	val, ok := m[key]
	if !ok {
		return false
	}
	if !val.IsKnown() || val.IsNull() {
		return false
	}
	// Treat empty collections as absent (config did not explicitly set them)
	if val.Type().IsCollectionType() && val.LengthInt() == 0 {
		return false
	}
	return true
}
