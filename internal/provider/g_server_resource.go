package provider

import (
	"context"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/7-Victory/terraform-provider-ktcloud/internal/client"
)

const (
	gServerCreateTimeout = 30 * time.Minute
	gServerActionTimeout = 20 * time.Minute // 정지/시작/삭제 작업 하나당
)

var (
	_ resource.ResourceWithConfigure      = (*gServerResource)(nil)
	_ resource.ResourceWithImportState    = (*gServerResource)(nil)
	_ resource.ResourceWithValidateConfig = (*gServerResource)(nil)
	_ resource.ResourceWithModifyPlan     = (*gServerResource)(nil)
)

// NewGServerResource 는 ktcloud_g_server 리소스를 생성합니다.
func NewGServerResource() resource.Resource { return &gServerResource{} }

type gServerResource struct {
	client *client.GClient
}

type gServerModel struct {
	ID                types.String `tfsdk:"id"`
	ZoneID            types.String `tfsdk:"zone_id"`
	ProductCode       types.String `tfsdk:"product_code"`
	ServiceOfferingID types.String `tfsdk:"service_offering_id"`
	TemplateID        types.String `tfsdk:"template_id"`
	DiskOfferingID    types.String `tfsdk:"disk_offering_id"`
	Name              types.String `tfsdk:"name"`
	DisplayName       types.String `tfsdk:"display_name"`
	UsagePlanType     types.String `tfsdk:"usage_plan_type"`
	KeypairName       types.String `tfsdk:"keypair_name"`
	NetworkIDs        types.List   `tfsdk:"network_ids"`
	UserData          types.String `tfsdk:"user_data"`
	Account           types.String `tfsdk:"account"`
	DomainID          types.String `tfsdk:"domain_id"`
	Group             types.String `tfsdk:"group"`
	Hypervisor        types.String `tfsdk:"hypervisor"`
	Keyboard          types.String `tfsdk:"keyboard"`
	RunSysprep        types.Bool   `tfsdk:"run_sysprep"`
	RootVolumeSize    types.Int64  `tfsdk:"root_volume_size"`
	OSType            types.String `tfsdk:"os_type"`
	HAEnabled         types.Bool   `tfsdk:"ha_enabled"`
	PowerState        types.String `tfsdk:"power_state"`
	ExpungeOnDestroy  types.Bool   `tfsdk:"expunge_on_destroy"`
	Tags              types.Map    `tfsdk:"tags"`
	State             types.String `tfsdk:"state"`
	PrivateIP         types.String `tfsdk:"private_ip"`
	ZoneName          types.String `tfsdk:"zone_name"`
	Password          types.String `tfsdk:"password"`
	CreatedAt         types.String `tfsdk:"created_at"`
}

func (r *gServerResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_g_server"
}

func (r *gServerResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = gPlatformClient(req.ProviderData, &resp.Diagnostics)
}

func (r *gServerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	keep := []planmodifier.String{stringplanmodifier.UseStateForUnknown()}
	// 값을 생략하면 API 가 정해주는 항목: 생략 상태로 두면 기존 값을 유지하고, 직접 바꾸면 재생성
	// (IfConfigured 가 아니면, API 가 값을 주지 않아 state 가 비어 있을 때 다른 항목만 바꿔도 VM 이 재생성됩니다)
	keepOrReplace := []planmodifier.String{stringplanmodifier.UseStateForUnknown(), stringplanmodifier.RequiresReplaceIfConfigured()}

	resp.Schema = schema.Schema{
		MarkdownDescription: "(G플랫폼) 가상 서버(VM) 를 관리합니다. 사양은 `product_code` 하나로 지정하거나, " +
			"`service_offering_id` + `template_id`(+ `disk_offering_id`) 로 지정합니다.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, MarkdownDescription: "VM ID.", PlanModifiers: keep},
			"zone_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "VM 을 만들 Zone ID. `data.ktcloud_g_zones` 로 조회합니다. 변경 시 재생성.",
				PlanModifiers:       replace,
			},
			"product_code": schema.StringAttribute{
				Optional: true,
				MarkdownDescription: "상품 코드 (`상품종류_OS약어_사양`). **KOR-Seoul M2 는 조회한 상품 코드 뒤에 `_rootonly` 를 직접 붙여야 합니다.** " +
					"아래 세 ID 와 함께 쓸 수 없습니다. 변경 시 재생성.",
				PlanModifiers: replace,
			},
			"service_offering_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
				MarkdownDescription: "CPU/Memory 사양 ID. 변경 시 재생성하지 않고 사양만 바꾸지만, " +
					"**VM 이 정지됐다가 다시 시작됩니다.**",
				PlanModifiers: keep,
			},
			"template_id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "OS 템플릿 ID. 변경 시 재생성.",
				PlanModifiers:       keepOrReplace,
			},
			"disk_offering_id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "디스크 상품 ID. 생략하면 기본 20GB. 변경 시 재생성.",
				PlanModifiers:       keepOrReplace,
			},
			"name": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "VM hostname. 생략하면 임의로 생성됩니다. 변경 시 재생성.",
				PlanModifiers:       keepOrReplace,
			},
			"display_name": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "VM 표시 이름. 재생성 없이 변경됩니다.",
				PlanModifiers:       keep,
			},
			"usage_plan_type": schema.StringAttribute{
				Optional: true,
				Computed: true,
				MarkdownDescription: "요금제: `hourly`(생략 시 기본값), `monthly`, `1year`, `2year`, `3year`. " +
					"G-G1 은 `hourly`, `monthly`, `1year` 만 됩니다. 생성 후에는 `hourly` 와 `monthly` 로만 변경할 수 있습니다.",
				PlanModifiers: keep,
			},
			"keypair_name": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "SSH 키페어 이름. 변경 시 재생성.",
				PlanModifiers:       replace,
			},
			"network_ids": schema.ListAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "연결할 네트워크 ID 목록. Enterprise Security 에서는 필수입니다. 변경 시 재생성.",
				PlanModifiers:       []planmodifier.List{listplanmodifier.RequiresReplace()},
			},
			"user_data": schema.StringAttribute{
				Optional: true,
				MarkdownDescription: "생성 직후 실행할 스크립트. **평문으로 입력**하면 Provider 가 base64 로 인코딩합니다. " +
					"최대 2KB. 변경 시 재생성.",
				PlanModifiers: replace,
			},
			"account": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "VM 을 만들 계정 이름. `domain_id` 와 함께 지정해야 합니다. 변경 시 재생성.",
				PlanModifiers:       replace,
			},
			"domain_id": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "VM 을 만들 Domain ID. `account` 와 함께 지정해야 합니다. 변경 시 재생성.",
				PlanModifiers:       replace,
			},
			"group": schema.StringAttribute{
				Optional: true, MarkdownDescription: "VM 옵션 그룹. 변경 시 재생성.", PlanModifiers: replace,
			},
			"hypervisor": schema.StringAttribute{
				Optional: true, MarkdownDescription: "VM 을 배포할 하이퍼바이저. 변경 시 재생성.", PlanModifiers: replace,
			},
			"keyboard": schema.StringAttribute{
				Optional: true, MarkdownDescription: "키보드 유형 (`us`, `jp` 등). 변경 시 재생성.", PlanModifiers: replace,
			},
			"run_sysprep": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "사용자 Custom Windows 이미지 사용 시 Sysprep 수행 여부. 변경 시 재생성.",
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
			"root_volume_size": schema.Int64Attribute{
				Optional: true,
				MarkdownDescription: "루트 볼륨 크기(GB): `50`(Linux 만), `80`, `100`. `os_type` 과 함께 지정해야 합니다. " +
					"줄일 수 없고, **변경할 때 VM 이 정지됐다가 다시 시작됩니다.** 생성할 때 지정해도 마찬가지입니다. G-G1 에서는 쓸 수 없습니다.",
			},
			"os_type": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "OS 계열: `linux` 또는 `windows`. `root_volume_size` 를 변경할 때 API 에 전달합니다.",
			},
			"ha_enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "HA(고가용성) 기능 사용 여부. 재생성 없이 변경됩니다. G-G1 에서는 쓸 수 없습니다.",
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"power_state": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "유지할 전원 상태: `running` 또는 `stopped`. 생략하면 전원 상태를 관리하지 않습니다.",
			},
			"expunge_on_destroy": schema.BoolAttribute{
				Optional: true,
				MarkdownDescription: "`true` 면 VM 을 삭제할 때(재생성 포함) **완전삭제**합니다. **완전삭제한 VM 은 복구할 수 없습니다.** " +
					"생략하거나 `false` 면 일반 삭제이며, 24시간 동안 같은 `name` 으로 VM 을 만들 수 없습니다. " +
					"삭제하기 전에 먼저 apply 되어 있어야 적용됩니다. G-G1 에서는 쓸 수 없습니다.",
			},
			"tags":       gTagsAttribute(),
			"state":      schema.StringAttribute{Computed: true, MarkdownDescription: "VM 상태 (`Running`, `Stopped` 등)."},
			"private_ip": schema.StringAttribute{Computed: true, MarkdownDescription: "기본 NIC 의 사설 IP."},
			"zone_name":  schema.StringAttribute{Computed: true, MarkdownDescription: "Zone 이름.", PlanModifiers: keep},
			"password": schema.StringAttribute{
				Computed:            true,
				Sensitive:           true,
				MarkdownDescription: "VM 최초 비밀번호. **tfstate 에 평문으로 저장됩니다.**",
				PlanModifiers:       keep,
			},
			"created_at": schema.StringAttribute{Computed: true, MarkdownDescription: "생성 시각.", PlanModifiers: keep},
		},
	}
}

func (r *gServerResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var m gServerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	isSet := func(v types.String) bool { return !v.IsNull() && !v.IsUnknown() }

	if isSet(m.ProductCode) {
		ignored := map[string]types.String{
			"service_offering_id": m.ServiceOfferingID,
			"disk_offering_id":    m.DiskOfferingID,
		}
		// 사용자 이미지(std_usertemplate_1x1 등)는 template_id 를 함께 지정해야 합니다.
		if !strings.Contains(m.ProductCode.ValueString(), "usertemplate") {
			ignored["template_id"] = m.TemplateID
		} else if m.TemplateID.IsNull() {
			resp.Diagnostics.AddAttributeError(path.Root("template_id"), "template_id 누락",
				"product_code 에 usertemplate 을 쓰면 사용할 이미지의 template_id 가 필요합니다.")
		}
		for name, v := range ignored {
			if isSet(v) {
				resp.Diagnostics.AddAttributeError(path.Root(name), "product_code 와 함께 쓸 수 없는 값",
					"product_code 를 지정하면 API 가 "+name+" 를 무시합니다. 둘 중 하나만 지정하세요.")
			}
		}
	} else if m.ProductCode.IsNull() && (m.ServiceOfferingID.IsNull() || m.TemplateID.IsNull()) {
		resp.Diagnostics.AddError("VM 사양 누락",
			"product_code 를 지정하거나, service_offering_id 와 template_id 를 모두 지정하세요.")
	}

	if (isSet(m.Account) && m.DomainID.IsNull()) || (isSet(m.DomainID) && m.Account.IsNull()) {
		resp.Diagnostics.AddError("account / domain_id 누락", "account 와 domain_id 는 함께 지정해야 합니다.")
	}

	if !m.RootVolumeSize.IsNull() && !m.RootVolumeSize.IsUnknown() {
		switch size := m.RootVolumeSize.ValueInt64(); {
		case size != 50 && size != 80 && size != 100:
			resp.Diagnostics.AddAttributeError(path.Root("root_volume_size"), "잘못된 root_volume_size 값",
				fmt.Sprintf("50(Linux 만), 80, 100 중 하나여야 합니다. 입력값: %d", size))
		case size == 50 && m.OSType.ValueString() == "windows":
			resp.Diagnostics.AddAttributeError(path.Root("root_volume_size"), "잘못된 root_volume_size 값",
				"50GB 는 Linux 에서만 쓸 수 있습니다. Windows 는 80 또는 100 을 지정하세요.")
		}
		if m.OSType.IsNull() {
			resp.Diagnostics.AddAttributeError(path.Root("os_type"), "os_type 누락",
				"root_volume_size 를 지정하려면 os_type 이 필요합니다.")
		}
	}
	if isSet(m.OSType) && m.OSType.ValueString() != "linux" && m.OSType.ValueString() != "windows" {
		resp.Diagnostics.AddAttributeError(path.Root("os_type"), "잘못된 os_type 값", "linux 또는 windows 여야 합니다.")
	}
	if isSet(m.PowerState) && m.PowerState.ValueString() != "running" && m.PowerState.ValueString() != "stopped" {
		resp.Diagnostics.AddAttributeError(path.Root("power_state"), "잘못된 power_state 값", "running 또는 stopped 여야 합니다.")
	}
	validateTags(m.Tags, &resp.Diagnostics)

	if isSet(m.UsagePlanType) {
		switch m.UsagePlanType.ValueString() {
		case "hourly", "monthly", "1year", "2year", "3year":
		default:
			resp.Diagnostics.AddAttributeError(path.Root("usage_plan_type"), "잘못된 usage_plan_type 값",
				"hourly, monthly, 1year, 2year, 3year 중 하나여야 합니다.")
		}
	}
}

// ModifyPlan 은 zone 에 따라 달라지는 제약과 되돌릴 수 없는 변경을 apply 전에 확인합니다.
func (r *gServerResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if r.client == nil || req.Plan.Raw.IsNull() {
		return
	}
	var config gServerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client.IsGCloud() {
		if !config.RootVolumeSize.IsNull() {
			resp.Diagnostics.AddAttributeError(path.Root("root_volume_size"), "G-G1 에서 쓸 수 없는 값",
				"G-Cloud API 매뉴얼에 루트 볼륨 크기 변경 기능이 없습니다.")
		}
		if !config.HAEnabled.IsNull() {
			resp.Diagnostics.AddAttributeError(path.Root("ha_enabled"), "G-G1 에서 쓸 수 없는 값",
				"G-Cloud API 매뉴얼에 HA 설정 기능이 없습니다.")
		}
		if config.ExpungeOnDestroy.ValueBool() {
			resp.Diagnostics.AddAttributeError(path.Root("expunge_on_destroy"), "G-G1 에서 쓸 수 없는 값",
				"G-Cloud API 매뉴얼에 완전삭제 기능이 없습니다.")
		}
	}

	if req.State.Raw.IsNull() {
		code := stringValue(config.ProductCode)
		if r.client.Zone() == "kor-seoul-m2" && code != "" && !strings.HasSuffix(code, "_rootonly") {
			resp.Diagnostics.AddAttributeError(path.Root("product_code"), "_rootonly 누락",
				"KOR-Seoul M2 의 상품 코드는 `_rootonly` 로 끝나야 합니다. 예: "+code+"_rootonly")
		}
		return
	}
	var current types.Int64
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("root_volume_size"), &current)...)
	if !config.RootVolumeSize.IsNull() && !config.RootVolumeSize.IsUnknown() &&
		config.RootVolumeSize.ValueInt64() < current.ValueInt64() {
		resp.Diagnostics.AddAttributeError(path.Root("root_volume_size"), "루트 볼륨은 줄일 수 없음",
			fmt.Sprintf("현재 %dGB 를 %dGB 로 줄일 수 없습니다.", current.ValueInt64(), config.RootVolumeSize.ValueInt64()))
	}
}

func (r *gServerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan gServerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	usagePlan := stringValue(plan.UsagePlanType)
	if usagePlan == "" {
		usagePlan = "hourly"
	}
	plan.UsagePlanType = types.StringValue(usagePlan)
	if r.client.IsGCloud() {
		switch usagePlan {
		case "1year":
			usagePlan = "oneyear" // G-Cloud 매뉴얼의 표기
		case "2year", "3year":
			resp.Diagnostics.AddAttributeError(path.Root("usage_plan_type"), "지원하지 않는 요금제",
				"G-G1 은 hourly, monthly, 1year 만 지원합니다.")
			return
		}
	}

	params := map[string]string{
		"zoneid":            stringValue(plan.ZoneID),
		"productcode":       stringValue(plan.ProductCode),
		"serviceofferingid": stringValue(plan.ServiceOfferingID),
		"templateid":        stringValue(plan.TemplateID),
		"diskofferingid":    stringValue(plan.DiskOfferingID),
		"name":              stringValue(plan.Name),
		"displayname":       stringValue(plan.DisplayName),
		"usageplantype":     usagePlan,
		"keypair":           stringValue(plan.KeypairName),
		"account":           stringValue(plan.Account),
		"domainid":          stringValue(plan.DomainID),
		"group":             stringValue(plan.Group),
		"hypervisor":        stringValue(plan.Hypervisor),
		"keyboard":          stringValue(plan.Keyboard),
	}
	if !plan.RunSysprep.IsNull() {
		params["runsysprep"] = strconv.FormatBool(plan.RunSysprep.ValueBool())
	}
	if ud := stringValue(plan.UserData); ud != "" {
		params["userdata"] = base64.StdEncoding.EncodeToString([]byte(ud))
	}
	if !plan.NetworkIDs.IsNull() {
		var ids []string
		resp.Diagnostics.Append(plan.NetworkIDs.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		params["networkids"] = strings.Join(ids, ",")
	}

	id, jobID, err := r.client.DeployServer(ctx, params)
	if err != nil {
		resp.Diagnostics.AddError("VM 생성 요청 실패",
			err.Error()+"\n\n응답을 받지 못한 경우라면 VM 이 실제로는 생성됐을 수 있으니, 다시 apply 하기 전에 콘솔을 확인하세요.")
		return
	}

	// 대기 중 실패해도 destroy 로 정리할 수 있도록 ID 를 먼저 저장합니다.
	if id != "" {
		partial := withoutPostCreate(plan)
		applyGServer(&partial, &client.GServer{ID: id})
		resp.Diagnostics.Append(resp.State.Set(ctx, &partial)...)
	}

	vm, err := r.client.WaitForDeploy(ctx, jobID, gServerCreateTimeout)
	if err != nil {
		resp.Diagnostics.AddError("VM 생성 실패", err.Error())
		return
	}
	if vm.ID == "" {
		vm.ID = id
	}
	if vm.ID == "" {
		resp.Diagnostics.AddError("VM ID 확인 실패",
			fmt.Sprintf("VM 생성 작업(jobid=%s)은 성공했지만 응답에 VM ID 가 없습니다. 콘솔에서 VM 을 확인하고 import 하세요.", jobID))
		return
	}

	// 아래 설정은 생성 API 로 지정할 수 없어 VM 을 만든 뒤 적용합니다.
	state := withoutPostCreate(plan)
	applyGServer(&state, vm)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	// 최초 비밀번호는 이 응답에만 있으므로, 다시 조회하기 전에 plan 에도 채워 둡니다.
	applyGServer(&plan, vm)
	r.applySettings(ctx, &plan, &state, vm, &resp.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		resp.Diagnostics.AddWarning("VM 은 생성됨",
			"VM 은 만들어졌지만 추가 설정에 실패했습니다. 이대로 다시 apply 하면 VM 을 삭제하고 새로 만듭니다. "+
				"기존 VM 을 유지하려면 먼저 `terraform untaint <리소스 주소>` 를 실행하세요.")
	}
}

// withoutPostCreate 는 생성 후에 따로 적용하는 설정을 비운 모델을 반환합니다. 도중에 실패해도
// 적용되지 않은 값이 state 에 남지 않게 합니다.
func withoutPostCreate(m gServerModel) gServerModel {
	m.RootVolumeSize = types.Int64Null()
	m.HAEnabled = types.BoolUnknown()
	m.PowerState = types.StringNull()
	m.Tags = types.MapNull(types.StringType)
	return m
}

// applySettings 는 태그, HA, 사양, 루트 볼륨, 전원 상태를 plan 에 맞추고 최종 state 를 저장합니다.
// 단계마다 state 를 저장해, 중간에 실패해도 이미 적용된 변경이 state 에 남게 합니다.
func (r *gServerResource) applySettings(ctx context.Context, plan, state *gServerModel, vm *client.GServer, out *tfsdk.State, diags *diag.Diagnostics) {
	id := vm.ID
	changed := false
	save := func() {
		changed = true
		diags.Append(out.Set(ctx, state)...)
	}

	if want := tagMap(ctx, plan.Tags, diags); !plan.Tags.IsNull() && !plan.Tags.Equal(state.Tags) {
		if err := r.client.SetTags(ctx, client.GTagServer, id, vm.Tags, want, gServerActionTimeout); err != nil {
			diags.AddError("VM 태그 변경 실패", err.Error())
			return
		}
		state.Tags = plan.Tags
		save()
	}
	if !plan.HAEnabled.IsUnknown() && !plan.HAEnabled.IsNull() && !plan.HAEnabled.Equal(state.HAEnabled) {
		if err := r.client.UpdateServerHA(ctx, id, plan.HAEnabled.ValueBool()); err != nil {
			diags.AddError("VM HA 설정 변경 실패", err.Error())
			return
		}
		state.HAEnabled = plan.HAEnabled
		save()
	}

	power := stringValue(plan.PowerState)
	change := client.GServerChange{Windows: plan.OSType.ValueString() == "windows", KeepStopped: power == "stopped"}
	if !plan.ServiceOfferingID.Equal(state.ServiceOfferingID) {
		change.ServiceOfferingID = plan.ServiceOfferingID.ValueString()
	}
	if !plan.RootVolumeSize.Equal(state.RootVolumeSize) {
		change.RootVolumeSizeGB = plan.RootVolumeSize.ValueInt64()
	}
	if change.ServiceOfferingID != "" || change.RootVolumeSizeGB != 0 {
		if err := r.client.ChangeServer(ctx, id, change, gServerActionTimeout); err != nil {
			diags.AddError("VM 사양 변경 실패", err.Error())
			return
		}
		state.ServiceOfferingID, state.RootVolumeSize = plan.ServiceOfferingID, plan.RootVolumeSize
		save()
	}

	refresh := func() bool {
		latest, err := r.client.GetServer(ctx, id)
		if err != nil {
			diags.AddError("VM 조회 실패", err.Error())
			return false
		}
		if latest == nil {
			diags.AddError("VM 조회 실패", "변경 후 VM "+id+" 을(를) 찾을 수 없습니다.")
			return false
		}
		vm = latest
		return true
	}
	if changed && !refresh() {
		return
	}
	var err error
	switch {
	case power == "running" && vm.State != "Running":
		err = r.client.StartServer(ctx, id, gServerActionTimeout)
	case power == "stopped" && vm.State != "Stopped":
		err = r.client.StopServer(ctx, id, gServerActionTimeout)
	default:
		power = ""
	}
	if err != nil {
		diags.AddError("VM 전원 상태 변경 실패", err.Error())
		return
	}
	if power != "" && !refresh() {
		return
	}

	applyGServer(plan, vm)
	diags.Append(out.Set(ctx, plan)...)
}

func (r *gServerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state gServerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	vm, err := r.client.GetServer(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("VM 조회 실패", err.Error())
		return
	}
	if vm == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	// 콘솔에서 바꿀 수 있는 값은 실제 값으로 갱신해 drift 를 감지합니다.
	if vm.ServiceOfferingID != "" {
		state.ServiceOfferingID = types.StringValue(vm.ServiceOfferingID)
	}
	if vm.DisplayName != "" {
		state.DisplayName = types.StringValue(vm.DisplayName)
	}
	// 요금제는 별도 API 라 import 직후에만 조회합니다. 알 수 없으면 비워 두며,
	// 이 경우 사용자가 usage_plan_type 을 직접 적기 전에는 요금제를 변경하지 않습니다.
	if state.UsagePlanType.IsNull() {
		usagePlan, err := r.client.GetServerUsagePlan(ctx, vm.ID)
		if err != nil {
			resp.Diagnostics.AddError("VM 요금제 조회 실패", err.Error())
			return
		}
		state.UsagePlanType = knownOrNull(usagePlan)
	}

	if vm.HAEnabled != "" {
		state.HAEnabled = types.BoolValue(vm.HAEnabled == "true")
	}
	if !state.Tags.IsNull() {
		state.Tags = tagValue(vm.Tags)
	}
	// 시작 중/정지 중 같은 중간 상태는 무시합니다.
	if !state.PowerState.IsNull() && (vm.State == "Running" || vm.State == "Stopped") {
		state.PowerState = types.StringValue(strings.ToLower(vm.State))
	}
	if !state.RootVolumeSize.IsNull() {
		root, err := r.client.GetRootVolume(ctx, vm.ID)
		if err != nil {
			resp.Diagnostics.AddError("루트 볼륨 조회 실패", err.Error())
			return
		}
		if size := root.SizeGB(); size != 0 {
			state.RootVolumeSize = types.Int64Value(size)
		}
	}

	applyGServer(&state, vm)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *gServerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state gServerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.ID.ValueString()

	// API 가 값을 주지 않아 state 가 비어 있던 항목은 plan 에서 unknown 으로 옵니다. 변경이 아닙니다.
	for _, v := range []struct{ plan, state *types.String }{
		{&plan.UsagePlanType, &state.UsagePlanType},
		{&plan.DisplayName, &state.DisplayName},
		{&plan.ServiceOfferingID, &state.ServiceOfferingID},
	} {
		if v.plan.IsUnknown() {
			*v.plan = *v.state
		}
	}
	usagePlan := plan.UsagePlanType.ValueString()
	usagePlanChanged := !plan.UsagePlanType.Equal(state.UsagePlanType)
	if usagePlanChanged && usagePlan != "hourly" && usagePlan != "monthly" {
		resp.Diagnostics.AddAttributeError(path.Root("usage_plan_type"), "변경할 수 없는 요금제",
			"생성된 VM 의 요금제는 hourly 또는 monthly 로만 변경할 수 있습니다.")
		return
	}

	// 단계마다 state 를 저장해, 중간에 실패해도 이미 적용된 변경이 state 에 남게 합니다.
	if !plan.DisplayName.Equal(state.DisplayName) {
		if err := r.client.UpdateServerDisplayName(ctx, id, plan.DisplayName.ValueString()); err != nil {
			resp.Diagnostics.AddError("VM 표시 이름 변경 실패", err.Error())
			return
		}
		state.DisplayName = plan.DisplayName
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	}
	if usagePlanChanged {
		if err := r.client.UpdateServerUsagePlan(ctx, id, usagePlan); err != nil {
			resp.Diagnostics.AddError("VM 요금제 변경 실패", err.Error())
			return
		}
		state.UsagePlanType = plan.UsagePlanType
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	}
	vm, err := r.client.GetServer(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError("VM 조회 실패", err.Error())
		return
	}
	if vm == nil {
		resp.Diagnostics.AddError("VM 조회 실패", "VM "+id+" 을(를) 찾을 수 없습니다.")
		return
	}
	r.applySettings(ctx, &plan, &state, vm, &resp.State, &resp.Diagnostics)
}

func (r *gServerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state gServerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DestroyServer(ctx, state.ID.ValueString(), state.ExpungeOnDestroy.ValueBool(), gServerActionTimeout); err != nil {
		resp.Diagnostics.AddError("VM 삭제 실패", err.Error())
	}
}

func (r *gServerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func knownOrNull(v string) types.String {
	if v == "" {
		return types.StringNull()
	}
	return types.StringValue(v)
}

// applyGServer 는 API 응답을 모델에 반영합니다. 사용자가 지정할 수 있는 값은 아직 정해지지
// 않은 경우에만 채웁니다. 특히 template_id 등은 API 표기가 달라졌다는 이유로 VM 이
// 재생성되면 안 되므로 기존 값을 덮어쓰지 않습니다.
func applyGServer(m *gServerModel, vm *client.GServer) {
	fill := func(dst *types.String, v string) {
		if dst.IsNull() || dst.IsUnknown() {
			*dst = knownOrNull(v)
		}
	}
	fill(&m.ID, vm.ID)
	fill(&m.ZoneID, vm.ZoneID)
	fill(&m.ServiceOfferingID, vm.ServiceOfferingID)
	fill(&m.TemplateID, vm.TemplateID)
	fill(&m.DiskOfferingID, vm.DiskOfferingID)
	fill(&m.Name, vm.Name)
	fill(&m.DisplayName, vm.DisplayName)
	fill(&m.ZoneName, vm.ZoneName)
	fill(&m.Password, vm.Password)
	fill(&m.CreatedAt, vm.Created)

	if m.HAEnabled.IsNull() || m.HAEnabled.IsUnknown() {
		m.HAEnabled = types.BoolNull()
		if vm.HAEnabled != "" {
			m.HAEnabled = types.BoolValue(vm.HAEnabled == "true")
		}
	}

	m.State = knownOrNull(vm.State)
	m.PrivateIP = knownOrNull(vm.PrivateIP())
}
