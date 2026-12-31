---
page_title: "ktcloud_g_volume Resource - terraform-provider-ktcloud"
subcategory: "G Platform"
description: |-
  kt cloud G플랫폼 추가 볼륨을 관리합니다.
---

# ktcloud_g_volume (Resource)

kt cloud **G플랫폼** 추가 볼륨을 관리합니다. G-G1은 G-cloud server API 매뉴얼을, 나머지 zone은 Open API 가이드를 기준으로 구현했습니다.

> ⚠️ **요금제와 태그를 제외하면 이름을 포함한 모든 변경은 기존 볼륨을 삭제하고 새로 만듭니다. 데이터가 사라집니다.** API에 추가 볼륨의 이름이나 크기를 바꾸는 기능이 없습니다. 중요한 볼륨에는 `lifecycle { prevent_destroy = true }`를 설정하세요.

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

IOPS를 지정한 SSD:

```terraform
resource "ktcloud_g_volume" "db" {
  name        = "db-01"
  zone_id     = var.zone_id
  size        = 100
  volume_type = "SSD"
  iops        = 6000
  tags        = { env = "dev" }
}
```

## Schema

### Required

- `name` (String) 볼륨 이름. 변경 시 **재생성**.
- `zone_id` (String) 볼륨을 만들 Zone ID. 연결할 VM과 같은 Zone이어야 합니다. 변경 시 **재생성**.

### Optional

`size`와 `disk_offering_id` 중 하나를 지정해야 합니다.

- `size` (Number) 볼륨 크기(GB). 가능한 값은 [아래 표](#zone별-가능한-볼륨)를 참고하세요. 변경 시 **재생성**.
- `volume_type` (String) `HDD`(생략 시 기본값) 또는 `SSD`. G-G1에서는 쓸 수 없습니다. 변경 시 **재생성**.
- `iops` (Number) SSD의 IOPS. 6000~20000, 1000 단위. 지정하면 SSD-Provisioned 상품이 됩니다. 변경 시 **재생성**.
- `disk_offering_id` (String) 디스크 상품 ID를 직접 지정합니다. 변경 시 **재생성**.
- `usage_plan_type` (String) `hourly`(생략 시 기본값) 또는 `monthly`. 재생성 없이 변경됩니다. 단, **G-G1은 요금제 변경 API가 없어 재생성**합니다.
- `tags` (Map of String) 태그. 지정하면 이 목록에 없는 기존 태그는 삭제됩니다. 생략하면 태그를 관리하지 않습니다.

### Read-Only

- `id` (String) 볼륨 ID.
- `state` (String) 볼륨 상태(`Allocated`, `Ready` 등).
- `server_id` (String) 연결된 VM ID.
- `created_at` (String) 생성 시각.

## Zone별 가능한 볼륨

| Zone | HDD | SSD | SSD + `iops` |
|---|---|---|---|
| `g-g1` | 10~300GB (`volume_type` 생략) | – | – |
| `kor-central-a`, `kor-central-b` | 10~300GB, 500GB | – | – |
| `kor-seoul-m` | 10~300GB, 500GB | – | 100~800GB |
| `kor-seoul-m2` | 10~300GB, 400~800GB | 10~300GB, 400GB, 500GB | 100~800GB |
| 그 외 | 10~300GB, 500GB | 10~300GB, 400GB, 500GB | 100~800GB |

300GB까지는 10 단위, 그 이상은 100 단위입니다. `iops`를 지정한 SSD는 항상 100 단위입니다. `kor-ha`, `enterprise-security`, `finance`는 가이드에 별도 설명이 없어 공통 규칙을 적용했습니다.

## 주의사항

- 매뉴얼에 따르면 무약정으로 만든 볼륨은 **생성 당일 삭제할 수 없습니다.** VM과 함께 만들어진 볼륨은 삭제할 수 없습니다.
- 연결된 볼륨은 먼저 연결을 해제해야 삭제할 수 있습니다.

## Import

```shell
terraform import ktcloud_g_volume.data <VOLUME-ID>
```

> `name`, `zone_id`, 크기가 실제 값과 다르면 재생성이 계획됩니다. 적용 전에 반드시 `terraform plan`을 확인하세요.
>
> 볼륨 종류와 IOPS는 API로 조회할 수 없습니다. import한 볼륨에 `volume_type`과 `iops`를 적으면 재생성 없이 state에 기록만 하고 경고를 표시합니다.
