package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/7-Victory/terraform-provider-ktcloud/internal/client"
)

var (
	_ datasource.DataSourceWithConfigure = (*gZonesDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*gProductTypesDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*gAccountsDataSource)(nil)
)

// gDataSource 는 G플랫폼 데이터소스들의 공통 설정입니다.
type gDataSource struct {
	client *client.GClient
}

func (d *gDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = gPlatformClient(req.ProviderData, &resp.Diagnostics)
}

func computedString(desc string) schema.StringAttribute {
	return schema.StringAttribute{Computed: true, MarkdownDescription: desc}
}

// containsFold 는 values 중 하나라도 filter 를 포함하는지 봅니다. (대소문자 무시, 빈 filter 는 항상 true)
func containsFold(filter string, values ...string) bool {
	filter = strings.ToLower(filter)
	for _, v := range values {
		if strings.Contains(strings.ToLower(v), filter) {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// data.ktcloud_g_zones
// ---------------------------------------------------------------------------

// NewGZonesDataSource 는 data.ktcloud_g_zones 를 생성합니다.
func NewGZonesDataSource() datasource.DataSource { return &gZonesDataSource{} }

type gZonesDataSource struct{ gDataSource }

type gZoneModel struct {
	ID              types.String `tfsdk:"id"`
	Name            types.String `tfsdk:"name"`
	NetworkType     types.String `tfsdk:"network_type"`
	AllocationState types.String `tfsdk:"allocation_state"`
}

type gZonesModel struct {
	NameContains types.String `tfsdk:"name_contains"`
	Zones        []gZoneModel `tfsdk:"zones"`
}

func (d *gZonesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_g_zones"
}

func (d *gZonesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "(G플랫폼) 사용 가능한 Zone 목록을 조회합니다.",
		Attributes: map[string]schema.Attribute{
			"name_contains": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "이름에 이 문자열이 포함된 Zone 만 반환합니다 (대소문자 무시).",
			},
			"zones": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "조회된 Zone 목록.",
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"id":               computedString("Zone ID. `ktcloud_g_server.zone_id` 에 사용합니다."),
					"name":             computedString("Zone 이름."),
					"network_type":     computedString("네트워크 종류."),
					"allocation_state": computedString("할당 상태."),
				}},
			},
		},
	}
}

func (d *gZonesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m gZonesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	zones, err := d.client.ListZones(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Zone 목록 조회 실패", err.Error())
		return
	}
	m.Zones = []gZoneModel{}
	for _, z := range zones {
		if !containsFold(stringValue(m.NameContains), z.Name) {
			continue
		}
		m.Zones = append(m.Zones, gZoneModel{
			ID:              types.StringValue(z.ID),
			Name:            types.StringValue(z.Name),
			NetworkType:     types.StringValue(z.NetworkType),
			AllocationState: types.StringValue(z.AllocationState),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// ---------------------------------------------------------------------------
// data.ktcloud_g_product_types
// ---------------------------------------------------------------------------

// NewGProductTypesDataSource 는 data.ktcloud_g_product_types 를 생성합니다.
func NewGProductTypesDataSource() datasource.DataSource { return &gProductTypesDataSource{} }

type gProductTypesDataSource struct{ gDataSource }

type gProductTypeModel struct {
	ProductCode         types.String `tfsdk:"product_code"`
	Product             types.String `tfsdk:"product"`
	State               types.String `tfsdk:"state"`
	ServiceOfferingID   types.String `tfsdk:"service_offering_id"`
	ServiceOfferingDesc types.String `tfsdk:"service_offering_desc"`
	TemplateID          types.String `tfsdk:"template_id"`
	TemplateDesc        types.String `tfsdk:"template_desc"`
	DiskOfferingID      types.String `tfsdk:"disk_offering_id"`
	DiskOfferingDesc    types.String `tfsdk:"disk_offering_desc"`
	ZoneID              types.String `tfsdk:"zone_id"`
	ZoneDesc            types.String `tfsdk:"zone_desc"`
}

type gProductTypesModel struct {
	ZoneID               types.String        `tfsdk:"zone_id"`
	ProductCodeContains  types.String        `tfsdk:"product_code_contains"`
	TemplateDescContains types.String        `tfsdk:"template_desc_contains"`
	ProductTypes         []gProductTypeModel `tfsdk:"product_types"`
}

func (d *gProductTypesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_g_product_types"
}

func (d *gProductTypesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "(G플랫폼) VM 상품(CPU/Memory, OS, 디스크 조합) 목록을 조회합니다. " +
			"전체 목록은 1,000건이 넘을 수 있으니 필터를 함께 쓰세요.",
		Attributes: map[string]schema.Attribute{
			"zone_id": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "이 Zone 의 상품만 조회합니다. 생략하면 KOR-Seoul M 의 상품만 나오므로 항상 지정하세요. `ktcloud_g_zones` 로 확인할 수 있습니다.",
			},
			"product_code_contains": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "상품 코드에 이 문자열이 포함된 상품만 반환합니다 (대소문자 무시). 예: `2x4`.",
			},
			"template_desc_contains": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "OS 설명에 이 문자열이 포함된 상품만 반환합니다 (대소문자 무시).",
			},
			"product_types": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "조회된 상품 목록.",
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"product_code":          computedString("상품 코드 (API 의 `productid`)."),
					"product":               computedString("상품 종류."),
					"state":                 computedString("사용 가능 여부 (`available` / `stop`)."),
					"service_offering_id":   computedString("CPU/Memory 사양 ID."),
					"service_offering_desc": computedString("CPU/Memory 설명."),
					"template_id":           computedString("OS 템플릿 ID."),
					"template_desc":         computedString("OS 설명."),
					"disk_offering_id":      computedString("디스크 상품 ID."),
					"disk_offering_desc":    computedString("디스크 설명."),
					"zone_id":               computedString("Zone ID."),
					"zone_desc":             computedString("Zone 설명."),
				}},
			},
		},
	}
}

func (d *gProductTypesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m gProductTypesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	products, err := d.client.ListProductTypes(ctx, stringValue(m.ZoneID))
	if err != nil {
		resp.Diagnostics.AddError("상품 목록 조회 실패", err.Error())
		return
	}
	m.ProductTypes = []gProductTypeModel{}
	for _, p := range products {
		if !containsFold(stringValue(m.ProductCodeContains), p.ProductCode) ||
			!containsFold(stringValue(m.TemplateDescContains), p.TemplateDesc) {
			continue
		}
		m.ProductTypes = append(m.ProductTypes, gProductTypeModel{
			ProductCode:         types.StringValue(p.ProductCode),
			Product:             types.StringValue(p.Product),
			State:               types.StringValue(p.State),
			ServiceOfferingID:   types.StringValue(p.ServiceOfferingID),
			ServiceOfferingDesc: types.StringValue(p.ServiceOfferingDesc),
			TemplateID:          types.StringValue(p.TemplateID),
			TemplateDesc:        types.StringValue(p.TemplateDesc),
			DiskOfferingID:      types.StringValue(p.DiskOfferingID),
			DiskOfferingDesc:    types.StringValue(p.DiskOfferingDesc),
			ZoneID:              types.StringValue(p.ZoneID),
			ZoneDesc:            types.StringValue(p.ZoneDesc),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

// ---------------------------------------------------------------------------
// data.ktcloud_g_accounts
// ---------------------------------------------------------------------------

// NewGAccountsDataSource 는 data.ktcloud_g_accounts 를 생성합니다.
func NewGAccountsDataSource() datasource.DataSource { return &gAccountsDataSource{} }

type gAccountsDataSource struct{ gDataSource }

type gAccountModel struct {
	ID              types.String `tfsdk:"id"`
	Name            types.String `tfsdk:"name"`
	AccountType     types.String `tfsdk:"account_type"`
	DomainID        types.String `tfsdk:"domain_id"`
	Domain          types.String `tfsdk:"domain"`
	State           types.String `tfsdk:"state"`
	VMLimit         types.String `tfsdk:"vm_limit"`
	VMTotal         types.String `tfsdk:"vm_total"`
	VMAvailable     types.String `tfsdk:"vm_available"`
	VolumeLimit     types.String `tfsdk:"volume_limit"`
	VolumeTotal     types.String `tfsdk:"volume_total"`
	VolumeAvailable types.String `tfsdk:"volume_available"`
	IPLimit         types.String `tfsdk:"ip_limit"`
	IPTotal         types.String `tfsdk:"ip_total"`
	IPAvailable     types.String `tfsdk:"ip_available"`
}

type gAccountsModel struct {
	Name     types.String    `tfsdk:"name"`
	Accounts []gAccountModel `tfsdk:"accounts"`
}

func (d *gAccountsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_g_accounts"
}

func (d *gAccountsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "(G플랫폼) 계정 정보와 VM / 볼륨 / 공인 IP 한도를 조회합니다. API 응답의 사용자 API Key 는 state 에 저장하지 않습니다.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "이 이름의 계정만 조회합니다.",
			},
			"accounts": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "조회된 계정 목록.",
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"id":               computedString("계정 ID."),
					"name":             computedString("계정 이름. `ktcloud_g_server.account` 에 사용합니다."),
					"account_type":     computedString("계정 유형 (`0`: 사용자, `1`: 관리자, `2`: 도메인 관리자)."),
					"domain_id":        computedString("Domain ID. `ktcloud_g_server.domain_id` 에 사용합니다."),
					"domain":           computedString("Domain 이름."),
					"state":            computedString("계정 상태."),
					"vm_limit":         computedString("최대 VM 수. 숫자 또는 `Unlimited`."),
					"vm_total":         computedString("현재 VM 수."),
					"vm_available":     computedString("추가로 만들 수 있는 VM 수. 숫자 또는 `Unlimited`."),
					"volume_limit":     computedString("최대 볼륨 수. 숫자 또는 `Unlimited`."),
					"volume_total":     computedString("현재 볼륨 수."),
					"volume_available": computedString("추가로 만들 수 있는 볼륨 수. 숫자 또는 `Unlimited`."),
					"ip_limit":         computedString("최대 공인 IP 수. 숫자 또는 `Unlimited`."),
					"ip_total":         computedString("현재 공인 IP 수."),
					"ip_available":     computedString("추가로 만들 수 있는 공인 IP 수. 숫자 또는 `Unlimited`."),
				}},
			},
		},
	}
}

func (d *gAccountsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m gAccountsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	accounts, err := d.client.ListAccounts(ctx, stringValue(m.Name))
	if err != nil {
		resp.Diagnostics.AddError("계정 조회 실패", err.Error())
		return
	}
	m.Accounts = []gAccountModel{}
	for _, a := range accounts {
		m.Accounts = append(m.Accounts, gAccountModel{
			ID:              types.StringValue(a.ID),
			Name:            types.StringValue(a.Name),
			AccountType:     types.StringValue(string(a.AccountType)),
			DomainID:        types.StringValue(a.DomainID),
			Domain:          types.StringValue(a.Domain),
			State:           types.StringValue(a.State),
			VMLimit:         types.StringValue(string(a.VMLimit)),
			VMTotal:         types.StringValue(string(a.VMTotal)),
			VMAvailable:     types.StringValue(string(a.VMAvailable)),
			VolumeLimit:     types.StringValue(string(a.VolumeLimit)),
			VolumeTotal:     types.StringValue(string(a.VolumeTotal)),
			VolumeAvailable: types.StringValue(string(a.VolumeAvailable)),
			IPLimit:         types.StringValue(string(a.IPLimit)),
			IPTotal:         types.StringValue(string(a.IPTotal)),
			IPAvailable:     types.StringValue(string(a.IPAvailable)),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
