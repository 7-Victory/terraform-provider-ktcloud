---
page_title: "ktcloud_g_volumes Data Source - terraform-provider-ktcloud"
subcategory: "G Platform"
description: |-
  kt cloud G플랫폼의 기존 볼륨 목록을 조회합니다.
---

# ktcloud_g_volumes (Data Source)

kt cloud **G플랫폼**의 기존 볼륨 목록을 조회합니다. VM의 루트 볼륨도 포함됩니다.

## Example Usage

```terraform
data "ktcloud_g_volumes" "web" {
  server_id = var.server_id
}
```

## Schema

### Optional

- `zone_id` (String) 이 Zone의 볼륨만 조회합니다.
- `server_id` (String) 이 VM에 연결된 볼륨만 조회합니다.
- `name_contains` (String) 이름에 이 문자열이 포함된 볼륨만 반환합니다 (대소문자 무시).

### Read-Only

- `volumes` (Attributes List) 조회된 볼륨 목록.
  - `id`, `name`, `state` (String)
  - `type` (String) `ROOT` 또는 `DATADISK`.
  - `size` (Number) 크기(GB).
  - `zone_id`, `zone_name` (String)
  - `disk_offering_id`, `disk_offering_name` (String) 디스크 상품.
  - `server_id`, `server_name` (String) 연결된 VM. 연결되지 않았으면 빈 문자열.
  - `device_id` (Number) 연결된 장치 번호.
  - `usage_plan_type` (String) 요금제. API가 알려주지 않으면 빈 문자열.
  - `created_at` (String) 생성 시각.
