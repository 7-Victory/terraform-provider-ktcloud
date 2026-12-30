---
page_title: "ktcloud_g_zones Data Source - terraform-provider-ktcloud"
subcategory: "G Platform"
description: |-
  kt cloud G플랫폼 Zone 목록을 조회합니다.
---

# ktcloud_g_zones (Data Source)

kt cloud **G플랫폼**에서 사용 가능한 Zone 목록을 조회합니다. provider의 `zone`이 속한 Zone Group의 API를 사용합니다. 계정에서 쓸 수 있는 Zone만 나옵니다.

## Example Usage

```terraform
data "ktcloud_g_zones" "all" {}

output "zones" {
  value = data.ktcloud_g_zones.all.zones
}
```

## Schema

### Optional

- `name_contains` (String) 이름에 이 문자열이 포함된 Zone만 반환합니다 (대소문자 무시).

### Read-Only

- `zones` (Attributes List) 조회된 Zone 목록.
  - `id` (String) Zone ID. `ktcloud_g_server.zone_id`에 사용합니다.
  - `name` (String) Zone 이름.
  - `network_type` (String) 네트워크 종류.
  - `allocation_state` (String) 할당 상태.
