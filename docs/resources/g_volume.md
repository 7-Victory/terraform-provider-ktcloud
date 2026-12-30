---
page_title: "ktcloud_g_volume Resource - terraform-provider-ktcloud"
subcategory: "G Platform"
description: |-
  kt cloud G플랫폼 추가 볼륨을 관리합니다.
---

# ktcloud_g_volume (Resource)

kt cloud **G플랫폼** 추가 볼륨을 관리합니다. G-cloud server API 매뉴얼을 기준으로 구현했습니다.

> ⚠️ **API에 볼륨 수정 기능이 없어, 이름을 포함한 모든 변경은 기존 볼륨을 삭제하고 새로 만듭니다. 데이터가 사라집니다.** 중요한 볼륨에는 `lifecycle { prevent_destroy = true }`를 설정하세요.

## Example Usage

```terraform
resource "ktcloud_g_volume" "data" {
  name    = "data-01"
  zone_id = var.zone_id
  size    = 50
}

resource "ktcloud_g_volume_attachment" "data" {
  server_id = ktcloud_g_server.web.id
  volume_id = ktcloud_g_volume.data.id
}
```

## Schema

### Required

- `name` (String) 볼륨 이름. 변경 시 **재생성**.
- `zone_id` (String) 볼륨을 만들 Zone ID. 연결할 VM과 같은 Zone이어야 합니다. 변경 시 **재생성**.

### Optional

`size`와 `disk_offering_id` 중 하나를 지정해야 합니다.

- `size` (Number) 볼륨 크기(GB). 10~300, 10 단위. **`g-g1`에서만** 쓸 수 있으며, 매뉴얼의 용량별 디스크 상품 ID로 변환됩니다. 변경 시 **재생성**.
- `disk_offering_id` (String) 디스크 상품 ID를 직접 지정합니다. 변경 시 **재생성**.
- `usage_plan_type` (String) `hourly`(생략 시 API 기본값) 또는 `monthly`. 변경 시 **재생성**.

### Read-Only

- `id` (String) 볼륨 ID.
- `state` (String) 볼륨 상태(`Allocated`, `Ready` 등).
- `server_id` (String) 연결된 VM ID.
- `created_at` (String) 생성 시각.

## 주의사항

- 매뉴얼에 따르면 무약정으로 만든 볼륨은 **생성 당일 삭제할 수 없습니다.** VM과 함께 만들어진 볼륨은 삭제할 수 없습니다.
- 연결된 볼륨은 먼저 연결을 해제해야 삭제할 수 있습니다.

## Import

```shell
terraform import ktcloud_g_volume.data <VOLUME-ID>
```

> `name`, `zone_id`, 크기가 실제 값과 다르면 재생성이 계획됩니다. 적용 전에 반드시 `terraform plan`을 확인하세요.
