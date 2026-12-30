package provider

import (
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/provider"

	"github.com/7-Victory/terraform-provider-ktcloud/internal/client"
)

// configureGPlatform 은 G플랫폼 zone 이 선택됐을 때의 provider 설정입니다.
func configureGPlatform(cfg client.GConfig, resp *provider.ConfigureResponse) {
	if cfg.APIKey == "" {
		resp.Diagnostics.AddError("api_key 설정 누락",
			"G플랫폼 zone 은 provider 블록의 `api_key` 또는 환경변수 `KTCLOUD_API_KEY` 가 필요합니다.")
	}
	if cfg.SecretKey == "" {
		resp.Diagnostics.AddError("secret_key 설정 누락",
			"G플랫폼 zone 은 provider 블록의 `secret_key` 또는 환경변수 `KTCLOUD_SECRET_KEY` 가 필요합니다.")
	}
	if resp.Diagnostics.HasError() {
		return
	}

	c, err := client.NewG(cfg)
	if err != nil {
		resp.Diagnostics.AddError("kt cloud G플랫폼 클라이언트 생성 실패", err.Error())
		return
	}

	// 여기서 미리 API 를 호출해 확인하지 않습니다. Terraform 은 plan/apply 단계마다 provider 를
	// 새로 띄우므로 그때마다 호출 제한(초당 1건)을 소모하게 됩니다.
	resp.ResourceData = c
	resp.DataSourceData = c
}

// dPlatformClient 는 D플랫폼 리소스용 클라이언트를 꺼냅니다. provider 설정 전이면 nil 입니다.
func dPlatformClient(data any, diags *diag.Diagnostics) *client.Client {
	switch c := data.(type) {
	case nil:
	case *client.Client:
		return c
	case *client.GClient:
		diags.AddError("플랫폼 불일치",
			"이 리소스/데이터소스는 D플랫폼 전용인데 provider 의 zone 이 G플랫폼입니다. "+
				"`ktcloud_g_` 로 시작하는 것을 쓰거나, zone 이 d1/d2/gd1/gd4 인 provider(alias)를 지정하세요.")
	default:
		diags.AddError("Provider 데이터 타입 오류", fmt.Sprintf("예상하지 못한 타입 %T 를 받았습니다.", data))
	}
	return nil
}

// gPlatformClient 는 G플랫폼 리소스용 클라이언트를 꺼냅니다. provider 설정 전이면 nil 입니다.
func gPlatformClient(data any, diags *diag.Diagnostics) *client.GClient {
	switch c := data.(type) {
	case nil:
	case *client.GClient:
		return c
	case *client.Client:
		diags.AddError("플랫폼 불일치",
			"이 리소스/데이터소스는 G플랫폼 전용인데 provider 의 zone 이 D플랫폼입니다. "+
				"zone 이 다음 중 하나인 provider(alias)를 지정하세요: "+strings.Join(client.GZones(), ", "))
	default:
		diags.AddError("Provider 데이터 타입 오류", fmt.Sprintf("예상하지 못한 타입 %T 를 받았습니다.", data))
	}
	return nil
}
