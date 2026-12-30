---
page_title: "ktcloud_g_servers Data Source - terraform-provider-ktcloud"
subcategory: "G Platform"
description: |-
  kt cloud G플랫폼의 기존 VM 목록을 조회합니다.
---

# ktcloud_g_servers (Data Source)

kt cloud **G플랫폼**의 기존 VM 목록을 조회합니다. API 응답에 포함된 VM 비밀번호는 state에 저장하지 않습니다.

## Example Usage

```terraform
data "ktcloud_g_servers" "running" {
  state = "Running"
}
```

## Schema

### Optional

- `zone_id` (String) 이 Zone의 VM만 조회합니다.
- `state` (String) 이 상태의 VM만 조회합니다(`Running`, `Stopped` 등).
- `name_contains` (String) 이름이나 표시 이름에 이 문자열이 포함된 VM만 반환합니다 (대소문자 무시).

### Read-Only

- `servers` (Attributes List) 조회된 VM 목록.
  - `id`, `name`, `display_name`, `state` (String)
  - `zone_id`, `zone_name` (String)
  - `service_offering_id`, `service_offering_name` (String) CPU/Memory 사양.
  - `template_id`, `template_name` (String) OS 템플릿.
  - `cpus` (Number) vCore 수.
  - `memory_mb` (Number) 메모리(MB).
  - `private_ip` (String) 기본 NIC의 사설 IP.
  - `created_at` (String) 생성 시각.
