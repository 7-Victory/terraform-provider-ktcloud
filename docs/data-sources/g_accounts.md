---
page_title: "ktcloud_g_accounts Data Source - terraform-provider-ktcloud"
subcategory: "G Platform"
description: |-
  kt cloud G플랫폼 계정 정보와 VM / 볼륨 / 공인 IP 한도를 조회합니다.
---

# ktcloud_g_accounts (Data Source)

kt cloud **G플랫폼** 계정 정보와 VM / 볼륨 / 공인 IP 한도를 조회합니다. API 응답에 포함된 사용자 API Key는 state에 저장하지 않습니다.

## Example Usage

```terraform
data "ktcloud_g_accounts" "me" {}
```

## Schema

### Optional

- `name` (String) 이 이름의 계정만 조회합니다.

### Read-Only

- `accounts` (Attributes List) 조회된 계정 목록.
  - `id`, `name`, `state` (String) 계정 ID, 이름, 상태.
  - `account_type` (String) `0`: 사용자, `1`: 관리자, `2`: 도메인 관리자.
  - `domain_id`, `domain` (String) Domain ID와 이름.
  - `vm_limit`, `vm_total`, `vm_available` (String) 최대 / 현재 / 추가 가능 VM 수. 제한이 없으면 `Unlimited`.
  - `volume_limit`, `volume_total`, `volume_available` (String) 최대 / 현재 / 추가 가능 볼륨 수.
  - `ip_limit`, `ip_total`, `ip_available` (String) 최대 / 현재 / 추가 가능 공인 IP 수.
