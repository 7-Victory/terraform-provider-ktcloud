package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/7-Victory/terraform-provider-ktcloud/internal/client"
)

const gVolumeJobTimeout = 20 * time.Minute

var (
	_ resource.ResourceWithConfigure      = (*gVolumeResource)(nil)
	_ resource.ResourceWithImportState    = (*gVolumeResource)(nil)
	_ resource.ResourceWithValidateConfig = (*gVolumeResource)(nil)

	_ resource.ResourceWithConfigure      = (*gVolumeAttachmentResource)(nil)
	_ resource.ResourceWithImportState    = (*gVolumeAttachmentResource)(nil)
	_ resource.ResourceWithValidateConfig = (*gVolumeAttachmentResource)(nil)
)

// int64OrNull 은 숫자 문자열을 변환합니다. 값이 없거나 숫자가 아니면 null 입니다.
func int64OrNull(v client.FlexString) types.Int64 {
	n, err := strconv.ParseInt(string(v), 10, 64)
	if err != nil {
		return types.Int64Null()
	}
	return types.Int64Value(n)
}

// ---------------------------------------------------------------------------
// ktcloud_g_volume
// ---------------------------------------------------------------------------

// NewGVolumeResource 는 ktcloud_g_volume 리소스를 생성합니다.
func NewGVolumeResource() resource.Resource { return &gVolumeResource{} }

type gVolumeResource struct {
	client *client.GClient
}

type gVolumeModel struct {
	ID             types.String `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	ZoneID         types.String `tfsdk:"zone_id"`
	Size           types.Int64  `tfsdk:"size"`
	DiskOfferingID types.String `tfsdk:"disk_offering_id"`
	UsagePlanType  types.String `tfsdk:"usage_plan_type"`
	State          types.String `tfsdk:"state"`
	ServerID       types.String `tfsdk:"server_id"`
	CreatedAt      types.String `tfsdk:"created_at"`
}

func (r *gVolumeResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_g_volume"
}

func (r *gVolumeResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = gPlatformClient(req.ProviderData, &resp.Diagnostics)
}

func (r *gVolumeResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	keep := []planmodifier.String{stringplanmodifier.UseStateForUnknown()}

	resp.Schema = schema.Schema{
		MarkdownDescription: "(G플랫폼) 추가 볼륨을 관리합니다. API 에 볼륨 수정 기능이 없어 " +
			"**모든 변경은 기존 볼륨을 삭제하고 새로 만듭니다. 데이터가 사라지니 주의하세요.**",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, MarkdownDescription: "볼륨 ID.", PlanModifiers: keep},
			"name": schema.StringAttribute{
				Required: true, MarkdownDescription: "볼륨 이름. 변경 시 재생성.", PlanModifiers: replace,
			},
			"zone_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "볼륨을 만들 Zone ID. 연결할 VM 과 같은 Zone 이어야 합니다. 변경 시 재생성.",
				PlanModifiers:       replace,
			},
			"size": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				MarkdownDescription: "볼륨 크기(GB). 10~300, 10 단위. **G-G1 전용**이며 `disk_offering_id` 와 함께 쓸 수 없습니다. " +
					"변경 시 재생성.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(), int64planmodifier.RequiresReplace(),
				},
			},
			"disk_offering_id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "디스크 상품 ID. `size` 대신 직접 지정할 때 사용합니다. 변경 시 재생성.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(), stringplanmodifier.RequiresReplace(),
				},
			},
			"usage_plan_type": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "요금제: `hourly`(생략 시 API 기본값) 또는 `monthly`. 변경 시 재생성.",
				PlanModifiers: []planmodifier.String{
					// API 로 조회할 수 없는 값이라 import 직후에는 비어 있습니다. 그때 값을 적었다고
					// 볼륨을 재생성하면 데이터가 사라지므로, 이미 알던 값이 바뀔 때만 재생성합니다.
					stringplanmodifier.RequiresReplaceIf(
						func(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
							resp.RequiresReplace = !req.StateValue.IsNull() && !req.PlanValue.IsNull()
						},
						"기존 요금제를 알고 있을 때만 재생성합니다.", "기존 요금제를 알고 있을 때만 재생성합니다."),
				},
			},
			"state": schema.StringAttribute{Computed: true, MarkdownDescription: "볼륨 상태 (`Allocated`, `Ready` 등)."},
			"server_id": schema.StringAttribute{
				Computed: true, MarkdownDescription: "연결된 VM ID. 연결되지 않았으면 비어 있습니다.",
			},
			"created_at": schema.StringAttribute{Computed: true, MarkdownDescription: "생성 시각.", PlanModifiers: keep},
		},
	}
}

func (r *gVolumeResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var m gVolumeModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if m.Size.IsNull() == m.DiskOfferingID.IsNull() && !m.Size.IsUnknown() && !m.DiskOfferingID.IsUnknown() {
		resp.Diagnostics.AddError("볼륨 크기 지정 오류", "size 와 disk_offering_id 중 하나만 지정하세요.")
	}
	if !m.Size.IsNull() && !m.Size.IsUnknown() {
		if _, ok := client.GCloudDiskOfferingID(m.Size.ValueInt64()); !ok {
			resp.Diagnostics.AddAttributeError(path.Root("size"), "잘못된 size 값",
				fmt.Sprintf("10 부터 300 까지 10 단위로만 지정할 수 있습니다. 입력값: %d", m.Size.ValueInt64()))
		}
	}
	if plan := stringValue(m.UsagePlanType); plan != "" && plan != "hourly" && plan != "monthly" {
		resp.Diagnostics.AddAttributeError(path.Root("usage_plan_type"), "잘못된 usage_plan_type 값",
			"hourly 또는 monthly 여야 합니다.")
	}
}

func (r *gVolumeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan gVolumeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	offeringID := stringValue(plan.DiskOfferingID)
	if offeringID == "" {
		if !r.client.IsGCloud() {
			resp.Diagnostics.AddAttributeError(path.Root("size"), "size 를 쓸 수 없는 zone",
				"size 는 G-G1 에서만 쓸 수 있습니다. 이 zone 에서는 disk_offering_id 를 지정하세요.")
			return
		}
		var ok bool
		if offeringID, ok = client.GCloudDiskOfferingID(plan.Size.ValueInt64()); !ok {
			resp.Diagnostics.AddAttributeError(path.Root("size"), "잘못된 size 값",
				"10 부터 300 까지 10 단위로만 지정할 수 있습니다.")
			return
		}
	}

	id, jobID, err := r.client.CreateVolume(ctx, map[string]string{
		"name":           plan.Name.ValueString(),
		"zoneid":         plan.ZoneID.ValueString(),
		"diskofferingid": offeringID,
		"usageplantype":  stringValue(plan.UsagePlanType),
	})
	if err != nil {
		resp.Diagnostics.AddError("볼륨 생성 요청 실패",
			err.Error()+"\n\n응답을 받지 못한 경우라면 볼륨이 실제로는 생성됐을 수 있으니, 다시 apply 하기 전에 콘솔을 확인하세요.")
		return
	}

	// 대기 중 실패해도 destroy 로 정리할 수 있도록 ID 를 먼저 저장합니다.
	if id != "" {
		partial := plan
		applyGVolume(&partial, &client.GVolume{ID: id, DiskOfferingID: offeringID})
		resp.Diagnostics.Append(resp.State.Set(ctx, &partial)...)
	}

	vol, err := r.client.WaitForVolumeJob(ctx, jobID, gVolumeJobTimeout)
	if err != nil {
		resp.Diagnostics.AddError("볼륨 생성 실패", err.Error())
		return
	}
	if vol.ID == "" {
		vol.ID = id
	}
	if vol.ID == "" {
		resp.Diagnostics.AddError("볼륨 ID 확인 실패",
			fmt.Sprintf("볼륨 생성 작업(jobid=%s)은 성공했지만 응답에 ID 가 없습니다. 콘솔에서 확인하고 import 하세요.", jobID))
		return
	}

	applyGVolume(&plan, vol)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if got := vol.SizeGB(); got != 0 && plan.Size.ValueInt64() != got {
		resp.Diagnostics.AddError("볼륨 크기 불일치",
			fmt.Sprintf("%dGB 를 요청했지만 %dGB 볼륨이 생성됐습니다. 매뉴얼의 디스크 상품 ID 가 바뀌었을 수 있으니 "+
				"disk_offering_id 를 직접 지정하세요.", plan.Size.ValueInt64(), got))
	}
}

func (r *gVolumeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state gVolumeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	vol, err := r.client.GetVolume(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("볼륨 조회 실패", err.Error())
		return
	}
	if vol == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	applyGVolume(&state, vol)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update 는 API 호출 없이 state 만 갱신합니다. 실제 변경은 모두 재생성이고, 여기로 오는 것은
// import 후 usage_plan_type 을 적었거나 지운 경우뿐입니다.
func (r *gVolumeResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state gVolumeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	state.UsagePlanType = plan.UsagePlanType
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *gVolumeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state gVolumeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteVolume(ctx, state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("볼륨 삭제 실패", err.Error())
	}
}

func (r *gVolumeResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// applyGVolume 은 API 응답을 모델에 반영합니다. 바뀌면 재생성되는 값은 아직 정해지지 않은
// 경우에만 채워, API 표기 차이로 볼륨이 삭제되는 일이 없게 합니다.
func applyGVolume(m *gVolumeModel, v *client.GVolume) {
	fill := func(dst *types.String, val string) {
		if dst.IsNull() || dst.IsUnknown() {
			*dst = knownOrNull(val)
		}
	}
	fill(&m.ID, v.ID)
	fill(&m.Name, v.Name)
	fill(&m.ZoneID, v.ZoneID)
	fill(&m.DiskOfferingID, v.DiskOfferingID)
	fill(&m.CreatedAt, v.Created)
	if m.Size.IsNull() || m.Size.IsUnknown() {
		m.Size = types.Int64Null()
		if gb := v.SizeGB(); gb != 0 {
			m.Size = types.Int64Value(gb)
		}
	}
	m.State = knownOrNull(v.State)
	m.ServerID = knownOrNull(v.ServerID)
}

// ---------------------------------------------------------------------------
// ktcloud_g_volume_attachment
// ---------------------------------------------------------------------------

// NewGVolumeAttachmentResource 는 ktcloud_g_volume_attachment 리소스를 생성합니다.
func NewGVolumeAttachmentResource() resource.Resource { return &gVolumeAttachmentResource{} }

type gVolumeAttachmentResource struct {
	client *client.GClient
}

type gVolumeAttachmentModel struct {
	ID       types.String `tfsdk:"id"`
	ServerID types.String `tfsdk:"server_id"`
	VolumeID types.String `tfsdk:"volume_id"`
	DeviceID types.Int64  `tfsdk:"device_id"`
}

func (r *gVolumeAttachmentResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_g_volume_attachment"
}

func (r *gVolumeAttachmentResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = gPlatformClient(req.ProviderData, &resp.Diagnostics)
}

func (r *gVolumeAttachmentResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{
		MarkdownDescription: "(G플랫폼) 볼륨을 VM 에 연결합니다. 삭제하면 연결만 해제되고 볼륨은 남습니다.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "`<server_id>/<volume_id>` 형식의 복합 ID.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"server_id": schema.StringAttribute{
				Required: true, MarkdownDescription: "VM ID. 변경 시 분리 후 다시 연결합니다.", PlanModifiers: replace,
			},
			"volume_id": schema.StringAttribute{
				Required: true, MarkdownDescription: "볼륨 ID. 변경 시 분리 후 다시 연결합니다.", PlanModifiers: replace,
			},
			"device_id": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				MarkdownDescription: "장치 번호. Linux 기준 1=`/dev/xvdb`, 2=`/dev/xvdc`, 4=`/dev/xvde` … 9=`/dev/xvdj` (3 은 사용 불가). " +
					"생략하면 자동 할당됩니다. 변경 시 분리 후 다시 연결합니다.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(), int64planmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *gVolumeAttachmentResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var m gVolumeAttachmentModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() || m.DeviceID.IsNull() || m.DeviceID.IsUnknown() {
		return
	}
	if d := m.DeviceID.ValueInt64(); d < 1 || d > 9 || d == 3 {
		resp.Diagnostics.AddAttributeError(path.Root("device_id"), "잘못된 device_id 값",
			fmt.Sprintf("1, 2, 4~9 중 하나여야 합니다. 입력값: %d", d))
	}
}

func (r *gVolumeAttachmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan gVolumeAttachmentModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	serverID, volumeID := plan.ServerID.ValueString(), plan.VolumeID.ValueString()

	deviceID := ""
	if !plan.DeviceID.IsNull() && !plan.DeviceID.IsUnknown() {
		deviceID = strconv.FormatInt(plan.DeviceID.ValueInt64(), 10)
	}

	jobID, err := r.client.AttachVolume(ctx, volumeID, serverID, deviceID)
	if err != nil {
		resp.Diagnostics.AddError("볼륨 연결 요청 실패", err.Error())
		return
	}

	// 대기 중 실패해도 실제로 연결됐다면 destroy 로 분리할 수 있도록 먼저 저장합니다.
	plan.ID = types.StringValue(serverID + "/" + volumeID)
	partial := plan
	if partial.DeviceID.IsUnknown() {
		partial.DeviceID = types.Int64Null()
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &partial)...)

	vol, err := r.client.WaitForVolumeJob(ctx, jobID, gVolumeJobTimeout)
	if err != nil {
		resp.Diagnostics.AddError("볼륨 연결 실패", err.Error())
		return
	}
	if plan.DeviceID.IsUnknown() {
		plan.DeviceID = int64OrNull(vol.DeviceID)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *gVolumeAttachmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state gVolumeAttachmentModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	vol, err := r.client.GetVolume(ctx, state.VolumeID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("볼륨 연결 조회 실패", err.Error())
		return
	}
	if vol == nil || vol.ServerID != state.ServerID.ValueString() {
		resp.State.RemoveResource(ctx)
		return
	}
	if d := int64OrNull(vol.DeviceID); !d.IsNull() {
		state.DeviceID = d
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// 모든 필드가 재생성 대상이라 실제로 호출되지 않습니다.
func (r *gVolumeAttachmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.State.Raw = req.Plan.Raw
}

func (r *gVolumeAttachmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state gVolumeAttachmentModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DetachVolume(ctx, state.VolumeID.ValueString(), state.ServerID.ValueString(), gVolumeJobTimeout); err != nil {
		resp.Diagnostics.AddError("볼륨 연결 해제 실패", err.Error())
	}
}

func (r *gVolumeAttachmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("import ID 형식 오류",
			fmt.Sprintf("`<server_id>/<volume_id>` 형식이어야 합니다. 입력값: %q", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("server_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("volume_id"), parts[1])...)
}
