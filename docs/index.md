---
page_title: "ktcloud Provider"
description: |-
  kt cloud D플랫폼 / G플랫폼 Open API 용 Terraform Provider.
---

# ktcloud Provider

> ⚠️ **2027년 1월 21일부터 API 호출 허용 IP를 반드시 등록해야 합니다.**
>
> kt cloud 정책에 따라 Open API 접속 허용 IP 등록이 필수가 됩니다. 이 Provider의 모든 기능은 Open API를 호출하므로, 등록하지 않은 IP에서는 `terraform plan`, `apply`, `destroy`를 사용할 수 없게 됩니다.
>
> - Terraform을 실행하는 **모든 환경의 공인 IP**(PC, 배포 서버, CI/CD 러너 등)를 시행일 전에 등록하세요.
> - 공인 IP가 바뀌는 환경이라면 고정 IP(NAT 등)를 거쳐 호출하도록 구성하세요.
> - 등록 방법은 [kt cloud](https://cloud.kt.com/) 공지사항의 "OPEN API 접속 허용 IP 등록 필수화 안내"를 확인하세요.

kt cloud **D플랫폼**과 **G플랫폼** Open API 용 Terraform Provider입니다. [terraform-plugin-framework](https://github.com/hashicorp/terraform-plugin-framework) 기반, Protocol v6로 동작합니다.

kt cloud @D Platform의 Open API는 RESTful 방식이며 OpenStack API와 호환됩니다. 인증은 `POST /{zone}/identity/auth/tokens`로 토큰을 발급받고, 이후 모든 요청의 `X-Auth-Token` 헤더에 그 토큰을 실어 보내는 구조입니다. 토큰 유효시간은 60분이며, 이 Provider가 만료 5분 전과 `401` 응답 시 자동으로 재발급합니다.

> 참고 문서: <https://cloud.kt.com/docs/open-api-guide/d/guide/how-to-use>

## Example Usage

```terraform
terraform {
  required_providers {
    ktcloud = {
      source  = "7-Victory/ktcloud"
      version = "~> 0.1"
    }
  }
}

provider "ktcloud" {
  zone = "d1" # 또는 환경변수 KTCLOUD_ZONE
}
```

자격증명은 절대 HCL에 하드코딩하지 말고 환경변수를 사용하세요.

```shell
export KTCLOUD_USERNAME='포털ID'
export KTCLOUD_PASSWORD='비밀번호'
export KTCLOUD_ZONE='d1'
```

## Schema

### Optional

- `api_base` (String) API 기본 도메인. 기본값 `https://api.ucloudbiz.olleh.com`. 환경변수 `KTCLOUD_API_BASE`.
- `zone` (String) Zone 약어. `d1`(DX-M1), `d2`(DX-Central), `gd1`(DX-G), `gd4`(DX-G-YS). G플랫폼 zone은 [G플랫폼](#g플랫폼) 절 참고. 환경변수 `KTCLOUD_ZONE`. 실질적으로는 필수값입니다 — 비어 있으면 인증 단계에서 에러가 납니다.
- `username` (String) kt cloud 포털 사용자 ID. 환경변수 `KTCLOUD_USERNAME`. D플랫폼에서는 필수값입니다.
- `password` (String, Sensitive) kt cloud 포털 비밀번호. 환경변수 `KTCLOUD_PASSWORD`. D플랫폼에서는 필수값입니다.
- `api_key` (String, Sensitive) G플랫폼 API Key. 환경변수 `KTCLOUD_API_KEY`. G플랫폼에서는 필수값입니다.
- `secret_key` (String, Sensitive) G플랫폼 Secret Key. 환경변수 `KTCLOUD_SECRET_KEY`. G플랫폼에서는 필수값입니다.
- `domain_id` (String) 인증 domain id. 기본값 `default`. 환경변수 `KTCLOUD_DOMAIN_ID`.
- `project_name` (String) 인증 scope의 project name. 미지정 시 `username`과 동일하게 사용합니다. 환경변수 `KTCLOUD_PROJECT_NAME`.
- `insecure` (Boolean) TLS 인증서 검증을 건너뜁니다. 테스트 용도로만 사용하세요. 환경변수 `KTCLOUD_INSECURE`.
- `use_project_id_path` (Boolean) `true`로 설정하면 (volume 서비스를 제외한) 요청 경로에 project_id를 넣습니다 (`/{zone}/server/{project_id}/servers`). volume 서비스는 이 옵션과 무관하게 project_id가 항상 강제로 들어갑니다. 규격서와 경로가 다를 때만 사용하세요. 환경변수 `KTCLOUD_USE_PROJECT_ID_PATH`.
- `request_timeout` (Number) 개별 HTTP 요청 타임아웃(초). 기본값 `60`.

## 지원 범위

| 종류 | 이름 | 설명 |
|---|---|---|
| Resource | [`ktcloud_server`](resources/server.md) | 가상 서버(VM) |
| Resource | [`ktcloud_keypair`](resources/keypair.md) | SSH 키페어 |
| Resource | [`ktcloud_volume`](resources/volume.md) | 블록 스토리지 볼륨 |
| Resource | [`ktcloud_volume_attachment`](resources/volume_attachment.md) | 볼륨 ↔ VM 연결 |
| Data Source | [`ktcloud_flavors`](data-sources/flavors.md) | VM 스펙 목록 |
| Data Source | [`ktcloud_images`](data-sources/images.md) | OS 이미지 목록 |
| Data Source | [`ktcloud_networks`](data-sources/networks.md) | 네트워크(Tier) 목록 |
| Resource | [`ktcloud_g_server`](resources/g_server.md) | (G플랫폼) 가상 서버(VM) |
| Data Source | [`ktcloud_g_zones`](data-sources/g_zones.md) | (G플랫폼) Zone 목록 |
| Data Source | [`ktcloud_g_product_types`](data-sources/g_product_types.md) | (G플랫폼) VM 상품 목록 |
| Data Source | [`ktcloud_g_accounts`](data-sources/g_accounts.md) | (G플랫폼) 계정 정보 |
| Resource | [`ktcloud_g_volume`](resources/g_volume.md) | (G플랫폼) 추가 볼륨 |
| Resource | [`ktcloud_g_volume_attachment`](resources/g_volume_attachment.md) | (G플랫폼) 볼륨 ↔ VM 연결 |
| Data Source | [`ktcloud_g_servers`](data-sources/g_servers.md) | (G플랫폼) 기존 VM 목록 |
| Data Source | [`ktcloud_g_volumes`](data-sources/g_volumes.md) | (G플랫폼) 기존 볼륨 목록 |

## G플랫폼

`zone`에 G플랫폼 zone을 지정하면 G플랫폼 API를 사용합니다. D플랫폼과 인증 방식이 달라 `username`/`password` 대신 콘솔의 API Key 메뉴에서 확인한 키를 씁니다.

```bash
export KTCLOUD_API_KEY='...'
export KTCLOUD_SECRET_KEY='...'
```

```hcl
provider "ktcloud" {
  zone = "kor-seoul-m2"
}
```

| Zone Group | `zone` 값 | API |
|---|---|---|
| 1 | `kor-central-a`, `kor-central-b`, `kor-seoul-m`, `kor-ha` | `/server/v1/client/api` |
| 2 | `kor-seoul-m2`, `enterprise-security`, `finance` | `/server/v2/client/api` |
| 공공(G-Cloud) | `g-g1` | `/gserver/v1/client/api` |

- `g-g1`(G-G1)은 일반 Open API 가이드에 없는 공공 Zone이라 [G-cloud server API 매뉴얼](https://gcloud.kt.com/manual/G-cloud%20server%20API%20devguide_v1.4.5%20%28160503%29.pdf)의 주소를 사용합니다. API에서는 `G-G1`이 아니라 **`g-DMZ`와 `g-priv` 두 Zone**으로 나오므로, `ktcloud_g_zones`로 조회해 원하는 쪽의 ID를 `zone_id`에 쓰세요. VM과 볼륨 목록에서는 `g-DMZ`가 `g-pub`이라는 이름으로 나오지만 ID는 같습니다.
- provider의 `zone`은 API 주소를 고르는 값입니다. VM이 실제로 만들어질 위치는 `ktcloud_g_server.zone_id`로 지정합니다.
- D플랫폼 리소스와 G플랫폼(`ktcloud_g_*`) 리소스는 서로 다른 provider 설정이 필요합니다. 함께 쓰려면 `alias`로 provider를 두 개 선언하세요.
- G플랫폼 API는 **초당 1건**으로 제한되어 Provider가 호출 간격을 자동으로 조절합니다. G플랫폼 provider를 `alias`로 여러 개 쓰거나 여러 Terraform을 동시에 실행하면 간격이 서로 조절되지 않습니다.
- 실제 계정으로 `kor-central-a`와 `kor-seoul-m2`에서 VM 생성, 이름·태그·사양 변경, 삭제와 볼륨 생성, 연결, 분리, 삭제를 확인했습니다(2026-12-31). VM 완전삭제(`expunge_on_destroy`)는 `kor-seoul-m2`에서 확인했습니다. `kor-seoul-m`과 `g-g1`은 **조회만** 확인했고, 나머지 zone은 확인하지 않았습니다.
- 루트 볼륨 크기 변경, `ha_enabled` 변경, IOPS 지정 SSD, 요금제 변경은 공식 API 규격과 모의 서버로만 검증했습니다.

### ID와 상품 코드 조회

VM 생성에 필요한 값은 데이터소스로 조회합니다. 조회만 하므로 요금이 발생하지 않습니다.

| 필요한 값 | 조회 방법 | 결과에서 볼 항목 |
|---|---|---|
| `zone_id` | [`ktcloud_g_zones`](data-sources/g_zones.md) | `id` |
| `product_code` (상품 코드) | [`ktcloud_g_product_types`](data-sources/g_product_types.md) | `product_code` |
| `service_offering_id` (CPU/Memory) | [`ktcloud_g_product_types`](data-sources/g_product_types.md) | `service_offering_id` (설명: `service_offering_desc`) |
| `template_id` (OS) | [`ktcloud_g_product_types`](data-sources/g_product_types.md) | `template_id` (설명: `template_desc`) |
| `disk_offering_id` (루트 디스크) | [`ktcloud_g_product_types`](data-sources/g_product_types.md) | `disk_offering_id` (설명: `disk_offering_desc`) |

```terraform
provider "ktcloud" {
  zone = "kor-central-a"
}

data "ktcloud_g_zones" "this" {
  name_contains = "Central A" # 대소문자 무시 부분 일치. 생략하면 전체
}

data "ktcloud_g_product_types" "rocky" {
  zone_id                = data.ktcloud_g_zones.this.zones[0].id
  template_desc_contains = "Rocky 8.10"
  product_code_contains  = "_1x1" # 1vCore 1GB
}

output "zone_id" {
  value = data.ktcloud_g_zones.this.zones[0].id
}

output "products" {
  value = data.ktcloud_g_product_types.rocky.product_types
}
```

`terraform apply`를 실행하면 결과가 이런 형태로 출력됩니다.

```
products = [
  {
    product_code          = "std_rocky8.10-261105_1x1"
    service_offering_desc = "XS71 1vCore 1GB"
    service_offering_id   = "385df834-6cf7-485b-bca8-de4d4f59b0b0"
    template_desc         = "Rocky 8.10 64bit"
    template_id           = "ae471a7c-5bca-4982-a64c-66f0bbb03fc0"
    disk_offering_desc    = "20GB"
    disk_offering_id      = ""
    ...
  },
]
```

- ID는 **Zone마다 다를 수 있습니다.** 같은 OS와 사양이라도 VM을 만들 Zone으로 조회하세요.
- `disk_offering_id`가 빈 값이면 기본 루트 디스크(20GB) 상품입니다. 이때는 `disk_offering_id`를 생략하세요. 같은 OS와 사양이 루트 디스크 크기별로 여러 건 나올 수 있는데, 이때 `product_code`는 서로 같으므로 크기를 고르려면 ID로 지정하세요.
- KOR-Seoul M2의 상품 코드는 조회 결과 뒤에 `_rootonly`를 직접 붙여야 합니다.
- 나중에 사양을 바꿀 VM은 `product_code` 대신 `service_offering_id` + `template_id`로 만드세요. `product_code`를 바꾸면 VM이 **재생성**됩니다.
- 조회한 값은 변수 등에 **고정해서** 쓰세요. 데이터소스를 VM에 바로 연결하면 kt cloud의 상품 목록이 바뀔 때 `template_id`가 달라져 VM 재생성이 계획될 수 있습니다.

## 알아두어야 할 것

- `ktcloud_server.networks.uuid`에는 `networkId`가 아니라 **`refId`** 값을 써야 합니다. `networkId`를 넣으면 `Network ... could not be found` 400 에러가 납니다. `ktcloud_networks` 데이터소스로 조회하면 `id` 필드가 바로 `refId`입니다.
- `ktcloud_server.availability_zone`을 생략하면 `"DX-M1"`(d1 zone 기준)으로 기본 설정됩니다. `d1`이 아닌 zone(`d2`/`gd1`/`gd4`)을 쓰신다면 반드시 직접 지정하세요.
- 개인키(`ktcloud_keypair.private_key`)는 **tfstate에 평문으로 저장**됩니다. state를 암호화된 원격 백엔드에 두거나, 운영 환경에서는 로컬에서 만든 공개키를 등록하는 방식을 권장합니다.
