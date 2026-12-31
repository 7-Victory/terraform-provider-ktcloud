package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSourceWithConfigure = (*gServersDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*gVolumesDataSource)(nil)
)

func optionalString(desc string) schema.StringAttribute {
	return schema.StringAttribute{Optional: true, MarkdownDescription: desc}
}

func computedInt64(desc string) schema.Int64Attribute {
	return schema.Int64Attribute{Computed: true, MarkdownDescription: desc}
}

// ---------------------------------------------------------------------------
// data.ktcloud_g_servers
// ---------------------------------------------------------------------------

// NewGServersDataSource 는 data.ktcloud_g_servers 를 생성합니다.
func NewGServersDataSource() datasource.DataSource { return &gServersDataSource{} }

type gServersDataSource struct{ gDataSource }

type gServerItemModel struct {
	ID                  types.String `tfsdk:"id"`
	Name                types.String `tfsdk:"name"`
	DisplayName         types.String `tfsdk:"display_name"`
	State               types.String `tfsdk:"state"`
	ZoneID              types.String `tfsdk:"zone_id"`
	ZoneName            types.String `tfsdk:"zone_name"`
	ServiceOfferingID   types.String `tfsdk:"service_offering_id"`
	ServiceOfferingName types.String `tfsdk:"service_offering_name"`
	TemplateID          types.String `tfsdk:"template_id"`
	TemplateName        types.String `tfsdk:"template_name"`
	CPUs                types.Int64  `tfsdk:"cpus"`
	MemoryMB            types.Int64  `tfsdk:"memory_mb"`
	PrivateIP           types.String `tfsdk:"private_ip"`
	CreatedAt           types.String `tfsdk:"created_at"`
}

type gServersModel struct {
	ZoneID       types.String       `tfsdk:"zone_id"`
	State        types.String       `tfsdk:"state"`
	NameContains types.String       `tfsdk:"name_contains"`
	Servers      []gServerItemModel `tfsdk:"servers"`
}

func (d *gServersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_g_servers"
}

func (d *gServersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "(G플랫폼) 기존 VM 목록을 조회합니다. API 응답의 VM 비밀번호는 state 에 저장하지 않습니다.",
		Attributes: map[string]schema.Attribute{
			"zone_id":       optionalString("이 Zone 의 VM 만 조회합니다."),
			"state":         optionalString("이 상태의 VM 만 조회합니다 (`Running`, `Stopped` 등)."),
			"name_contains": optionalString("이름이나 표시 이름에 이 문자열이 포함된 VM 만 반환합니다 (대소문자 무시)."),
			"servers": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "조회된 VM 목록.",
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"id":                    computedString("VM ID."),
					"name":                  computedString("hostname."),
					"display_name":          computedString("표시 이름."),
					"state":                 computedString("VM 상태."),
					"zone_id":               computedString("Zone ID."),
					"zone_name":             computedString("Zone 이름."),
					"service_offering_id":   computedString("CPU/Memory 사양 ID."),
					"service_offering_name": computedString("CPU/Memory 사양 이름."),
					"template_id":           computedString("OS 템플릿 ID."),
					"template_name":         computedString("OS 템플릿 이름."),
					"cpus":                  computedInt64("vCore 수."),
					"memory_mb":             computedInt64("메모리(MB)."),
					"private_ip":            computedString("기본 NIC 의 사설 IP."),
					"created_at":            computedString("생성 시각."),
				}},
			},
		},
	}
}

func (d *gServersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m gServersModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	servers, err := d.client.ListServers(ctx, map[string]string{
		"zoneid": stringValue(m.ZoneID),
		"state":  stringValue(m.State),
	})
	if err != nil {
		resp.Diagnostics.AddError("VM 목록 조회 실패", err.Error())
		return
	}
	m.Servers = []gServerItemModel{}
	for _, s := range servers {
		if !containsFold(stringValue(m.NameContains), s.Name, s.DisplayName) {
			continue
		}
		m.Servers = append(m.Servers, gServerItemModel{
			ID:                  types.StringValue(s.ID),
			Name:                types.StringValue(s.Name),
			DisplayName:         types.StringValue(s.DisplayName),
			State:               types.StringValue(s.State),
			ZoneID:              types.StringValue(s.ZoneID),
			ZoneName:            types.StringValue(s.ZoneName),
			ServiceOfferingID:   types.StringValue(s.ServiceOfferingID),
			ServiceOfferingName: types.StringValue(s.ServiceOffering),
			TemplateID:          types.StringValue(s.TemplateID),
			TemplateName:        types.StringValue(s.Template),
			CPUs:                int64OrNull(s.CPUs),
			MemoryMB:            int64OrNull(s.MemoryMB),
			PrivateIP:           types.StringValue(s.PrivateIP()),
			CreatedAt:           types.StringValue(s.Created),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// ---------------------------------------------------------------------------
// data.ktcloud_g_volumes
// ---------------------------------------------------------------------------

// NewGVolumesDataSource 는 data.ktcloud_g_volumes 를 생성합니다.
func NewGVolumesDataSource() datasource.DataSource { return &gVolumesDataSource{} }

type gVolumesDataSource struct{ gDataSource }

type gVolumeItemModel struct {
	ID               types.String `tfsdk:"id"`
	Name             types.String `tfsdk:"name"`
	Type             types.String `tfsdk:"type"`
	State            types.String `tfsdk:"state"`
	Size             types.Int64  `tfsdk:"size"`
	ZoneID           types.String `tfsdk:"zone_id"`
	ZoneName         types.String `tfsdk:"zone_name"`
	DiskOfferingID   types.String `tfsdk:"disk_offering_id"`
	DiskOfferingName types.String `tfsdk:"disk_offering_name"`
	ServerID         types.String `tfsdk:"server_id"`
	ServerName       types.String `tfsdk:"server_name"`
	DeviceID         types.Int64  `tfsdk:"device_id"`
	UsagePlanType    types.String `tfsdk:"usage_plan_type"`
	CreatedAt        types.String `tfsdk:"created_at"`
}

type gVolumesModel struct {
	ZoneID       types.String       `tfsdk:"zone_id"`
	ServerID     types.String       `tfsdk:"server_id"`
	NameContains types.String       `tfsdk:"name_contains"`
	Volumes      []gVolumeItemModel `tfsdk:"volumes"`
}

func (d *gVolumesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_g_volumes"
}

func (d *gVolumesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "(G플랫폼) 기존 볼륨 목록을 조회합니다. VM 의 루트 볼륨도 포함됩니다.",
		Attributes: map[string]schema.Attribute{
			"zone_id":       optionalString("이 Zone 의 볼륨만 조회합니다."),
			"server_id":     optionalString("이 VM 에 연결된 볼륨만 조회합니다."),
			"name_contains": optionalString("이름에 이 문자열이 포함된 볼륨만 반환합니다 (대소문자 무시)."),
			"volumes": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "조회된 볼륨 목록.",
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"id":                 computedString("볼륨 ID."),
					"name":               computedString("볼륨 이름."),
					"type":               computedString("종류 (`ROOT` / `DATADISK`)."),
					"state":              computedString("볼륨 상태."),
					"size":               computedInt64("크기(GB)."),
					"zone_id":            computedString("Zone ID."),
					"zone_name":          computedString("Zone 이름."),
					"disk_offering_id":   computedString("디스크 상품 ID."),
					"disk_offering_name": computedString("디스크 상품 이름."),
					"server_id":          computedString("연결된 VM ID. 연결되지 않았으면 빈 문자열."),
					"server_name":        computedString("연결된 VM 이름."),
					"device_id":          computedInt64("연결된 장치 번호."),
					"usage_plan_type":    computedString("요금제. API 가 알려주지 않으면 빈 문자열."),
					"created_at":         computedString("생성 시각."),
				}},
			},
		},
	}
}

func (d *gVolumesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m gVolumesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	volumes, err := d.client.ListVolumes(ctx, map[string]string{
		"zoneid":           stringValue(m.ZoneID),
		"virtualmachineid": stringValue(m.ServerID),
	})
	if err != nil {
		resp.Diagnostics.AddError("볼륨 목록 조회 실패", err.Error())
		return
	}
	m.Volumes = []gVolumeItemModel{}
	for i := range volumes {
		v := &volumes[i]
		if !containsFold(stringValue(m.NameContains), v.Name) {
			continue
		}
		m.Volumes = append(m.Volumes, gVolumeItemModel{
			ID:               types.StringValue(v.ID),
			Name:             types.StringValue(v.Name),
			Type:             types.StringValue(v.Type),
			State:            types.StringValue(v.State),
			Size:             types.Int64Value(v.SizeGB()),
			ZoneID:           types.StringValue(v.ZoneID),
			ZoneName:         types.StringValue(v.ZoneName),
			DiskOfferingID:   types.StringValue(v.DiskOfferingID),
			DiskOfferingName: types.StringValue(v.DiskOffering),
			ServerID:         types.StringValue(v.ServerID),
			ServerName:       types.StringValue(v.ServerName),
			DeviceID:         int64OrNull(v.DeviceID),
			UsagePlanType:    types.StringValue(v.UsagePlan),
			CreatedAt:        types.StringValue(v.Created),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
