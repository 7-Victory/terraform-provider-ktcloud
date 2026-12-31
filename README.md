# terraform-provider-ktcloud

> ⚠️ **2027년 1월 21일부터 API 호출 허용 IP를 반드시 등록해야 합니다.**
>
> kt cloud 정책에 따라 Open API 접속 허용 IP 등록이 필수가 됩니다. 이 Provider의 모든 기능은 Open API를 호출하므로, 등록하지 않은 IP에서는 `terraform plan`, `apply`, `destroy`를 사용할 수 없게 됩니다.
>
> - Terraform을 실행하는 **모든 환경의 공인 IP**(PC, 배포 서버, CI/CD 러너 등)를 시행일 전에 등록하세요.
> - 공인 IP가 바뀌는 환경이라면 고정 IP(NAT 등)를 거쳐 호출하도록 구성하세요.
> - 등록 방법은 [kt cloud](https://cloud.kt.com/) 공지사항의 "OPEN API 접속 허용 IP 등록 필수화 안내"를 확인하세요.

kt cloud **D플랫폼**과 **G플랫폼** Open API 용 Terraform Provider 입니다.
G플랫폼 사용법은 [G플랫폼](#g플랫폼) 절을 참고하세요.
[terraform-plugin-framework](https://github.com/hashicorp/terraform-plugin-framework) 기반, Protocol v6.

kt cloud @D Platform 의 Open API 는 RESTful 방식이며 OpenStack API 와 호환됩니다.
인증은 `POST /{zone}/identity/auth/tokens` 로 토큰을 발급받고, 이후 모든 요청의
`X-Auth-Token` 헤더에 그 토큰을 실어 보내는 구조입니다. 토큰 유효시간은 60분이며,
이 Provider 가 만료 5분 전과 `401` 응답 시 자동으로 재발급합니다.

> 참고 문서: <https://cloud.kt.com/docs/open-api-guide/d/guide/how-to-use>

---

## 지원 범위

| 종류 | 이름 | 설명 |
|---|---|---|
| Resource | `ktcloud_server` | 가상 서버(VM) |
| Resource | `ktcloud_keypair` | SSH 키페어 |
| Resource | `ktcloud_volume` | 블록 스토리지 볼륨 |
| Resource | `ktcloud_volume_attachment` | 볼륨 ↔ VM 연결 |
| Data Source | `ktcloud_flavors` | VM 스펙 목록 |
| Data Source | `ktcloud_images` | OS 이미지 목록 |
| Data Source | `ktcloud_networks` | 네트워크(Tier) 목록 |
| Resource | `ktcloud_g_server` | (G플랫폼) 가상 서버(VM) |
| Data Source | `ktcloud_g_zones` | (G플랫폼) Zone 목록 |
| Data Source | `ktcloud_g_product_types` | (G플랫폼) VM 상품 목록 |
| Data Source | `ktcloud_g_accounts` | (G플랫폼) 계정 정보 |
| Resource | `ktcloud_g_volume` | (G플랫폼) 추가 볼륨 |
| Resource | `ktcloud_g_volume_attachment` | (G플랫폼) 볼륨 ↔ VM 연결 |
| Data Source | `ktcloud_g_servers` | (G플랫폼) 기존 VM 목록 |
| Data Source | `ktcloud_g_volumes` | (G플랫폼) 기존 볼륨 목록 |

---

## Provider 설정

```hcl
provider "ktcloud" {
  zone     = "d1"       # 또는 KTCLOUD_ZONE
  username = "포털ID"    # 또는 KTCLOUD_USERNAME
  password = "비밀번호"   # 또는 KTCLOUD_PASSWORD
}
```

| 인자 | 필수 | 환경변수 | 기본값 | 설명 |
|---|---|---|---|---|
| `zone` | ✅ | `KTCLOUD_ZONE` | – | `d1`(DX-M1), `d2`(DX-Central), `gd1`(DX-G), `gd4`(DX-G-YS). G플랫폼 zone 은 [G플랫폼](#g플랫폼) 참고 |
| `username` | D ✅ | `KTCLOUD_USERNAME` | – | 포털 사용자 ID |
| `password` | D ✅ | `KTCLOUD_PASSWORD` | – | 포털 비밀번호 (sensitive) |
| `api_key` | G ✅ | `KTCLOUD_API_KEY` | – | G플랫폼 API Key (sensitive) |
| `secret_key` | G ✅ | `KTCLOUD_SECRET_KEY` | – | G플랫폼 Secret Key (sensitive) |
| `api_base` | | `KTCLOUD_API_BASE` | `https://api.ucloudbiz.olleh.com` | API 도메인 |
| `domain_id` | | `KTCLOUD_DOMAIN_ID` | `default` | 인증 domain id |
| `project_name` | | `KTCLOUD_PROJECT_NAME` | `username` 과 동일 | 인증 scope project name |
| `insecure` | | `KTCLOUD_INSECURE` | `false` | TLS 검증 생략 (테스트용) |
| `use_project_id_path` | | `KTCLOUD_USE_PROJECT_ID_PATH` | `false` | 요청 경로에 `project_id` 삽입 |
| `request_timeout` | | – | `60` | 개별 HTTP 요청 타임아웃(초) |

**자격증명은 HCL 에 하드코딩하지 말고 환경변수를 쓰세요.**

```bash
export KTCLOUD_USERNAME='your-id'
export KTCLOUD_PASSWORD='your-password'
export KTCLOUD_ZONE='d1'
```

---

## `ktcloud_server`

```hcl
resource "ktcloud_server" "web" {
  name             = "web-01"
  flavor_id        = data.ktcloud_flavors.small.flavors[0].id
  image_id         = data.ktcloud_images.rocky.images[0].id
  keypair_name     = ktcloud_keypair.demo.name
  root_volume_size = 50

  networks {
    uuid     = var.network_id
    fixed_ip = "172.25.0.11"   # 생략 시 자동 할당
  }

  user_data = file("cloud-init.sh")   # 평문 입력 → Provider 가 base64 인코딩
}
```

| 인자 | 타입 | 비고 |
|---|---|---|
| `name` | string, 필수 | 변경 시 재생성 없이 이름만 수정 |
| `flavor_id` | string, 필수 | 변경 시 재생성 없이 **resize API**로 처리 (resize → confirmResize) |
| `image_id` | string, 필수 | 변경 시 **재생성** |
| `keypair_name` | string, 필수 | kt cloud API 상 Null 불가. 변경 시 **재생성** |
| `availability_zone` | string | 생략 시 기본값 `"DX-M1"`(d1 zone 기준). 변경 시 **재생성** |
| `user_data` | string | 평문 입력. 변경 시 **재생성** |
| `root_volume_size` | number | GB. kt cloud API 상 **50(Linux) 또는 100(Windows)만 허용**. 생략 시 기본값 `50` |
| `root_volume_type` | string | `root_volume_size`와 함께 사용. `"SSD"`/`"HDD"` 축약형은 `root_volume_size`에 맞는 IOPS 등급으로 자동 변환되고(`ktcloud_volume.volume_type` 참고), 그 외엔 `GET /volume/{project_id}/types` 응답의 `name` 값을 그대로 씀. 생략 시 기본값 `"HDD"`. kt cloud 공식 서버 생성 가이드엔 없는 필드지만 실제로 반영됨을 확인(2026-10-14) |
| `metadata` | map(string) | 변경 시 **재생성** |
| `networks` | block × N | `uuid`(필수), `fixed_ip`(선택). 변경 시 **재생성** |

> ⚠️ **`networks.uuid` 는 kt cloud 자체 네트워크 관리 ID(`networkId`)가 아니라
> `refId` 값을 써야 합니다.** `networkId` 를 넣으면 `Network ... could not be found`
> 400 에러가 납니다. 아래 `ktcloud_networks` 데이터소스로 조회하면 `id` 필드가 바로
> `refId` 입니다.
>
> `availability_zone` 을 생략하면 provider 가 `"DX-M1"`을 기본값으로 채웁니다. **이건 d1 zone
> 전용 기본값**이라, `zone`을 `d2`/`gd1`/`gd4`로 쓰신다면 반드시 `availability_zone`을
> 직접 지정하세요. (예전엔 생략 시 `500 Internal server error`가 났었는데, 이제 기본값이
> 채워져서 d1 에서는 생략해도 됩니다.)

Computed: `id`, `status`, `private_ip`, `public_ip`, `created_at`

```bash
terraform import ktcloud_server.web <VM-UUID>
```

> import 직후에는 `networks` / `user_data` 가 state 에 없습니다. `terraform plan` 이
> 재생성을 제안하면, HCL 에 실제 값을 채워 넣거나 해당 블록을
> `lifecycle { ignore_changes = [...] }` 로 무시하세요.

---

## `ktcloud_keypair`

```hcl
resource "ktcloud_keypair" "demo" {
  name       = "tf-demo-key"
  public_key = file("~/.ssh/id_rsa.pub")   # 생략하면 kt cloud 가 새 키 생성
}
```

`public_key` 를 생략하면 `private_key` (sensitive) 에 개인키가 담깁니다.
**개인키가 tfstate 에 평문 저장되므로** state 를 암호화된 원격 백엔드에 두거나,
운영 환경에서는 로컬에서 만든 공개키를 등록하는 방식을 권장합니다.

```bash
terraform import ktcloud_keypair.demo <키페어이름>
```

---

## `ktcloud_volume` / `ktcloud_volume_attachment`

```hcl
resource "ktcloud_volume" "data" {
  name        = "data-01"
  size        = 100          # GB. 늘리면 os-extend, 줄이면 오류
  volume_type = "SSD"         # "SSD"/"HDD" 축약형은 size 에 맞는 IOPS 등급으로 자동 변환. 생략 시 HDD

  # usage_plan_type = "hourly"  # "hourly" | "monthly"(기본값). 단기 테스트면 hourly로 비용 절감
  # bootable      = true      # 부팅 가능 볼륨 여부, 기본값 false. 미검증 옵션
}

resource "ktcloud_volume_attachment" "data" {
  server_id = ktcloud_server.web.id
  volume_id = ktcloud_volume.data.id
  # device  = "/dev/vdb"   # 생략 시 자동 할당
}
```

> ⚠️ `size`는 가이드상 "300GB 초과 시 400/500/1000/2000만 가능"이라고 돼 있지만 실제로는
> `850` 같은 값도 생성됩니다(강제 아님).
>
> **`volume_type = "SSD"`/`"HDD"`는 `size`에 맞는 구체적인 IOPS 등급으로 자동 변환됩니다**
> (공식 가이드 `/home/cloud-user/terraform/volumeiops` 기준, 실 계정 100~700GB 전 구간 검증 완료):
>
> | 크기 | SSD | HDD |
> |---|---|---|
> | ~100GB | 2,000 IOPS | 2,000 IOPS |
> | ~200GB | 4,800 IOPS | 4,800 IOPS |
> | ~300GB | 6,400 IOPS | 5,600 IOPS |
> | ~400GB | 6,400 IOPS | 6,000 IOPS (400GB 이상 동일) |
> | ~600GB | 8,000 IOPS | 6,000 IOPS |
> | 700GB~ | 9,600 IOPS | 6,000 IOPS |
>
> `volume_type`을 생략하면 기본값은 `"HDD"`(size에 맞는 등급으로 자동 변환)입니다.
> 이 리소스는 `volume_type`을 조회로 재동기화하지 않아 state에는 config에 적은 값
> (`"SSD"`/`"HDD"` 등) 그대로 남고, 실제 적용된 정확한 등급 문자열은 콘솔에서 확인하세요.

```bash
terraform import ktcloud_volume.data            <VOLUME-UUID>
terraform import ktcloud_volume_attachment.data <SERVER-UUID>/<VOLUME-UUID>
```

---

## Data Sources

```hcl
data "ktcloud_flavors" "small" {
  name_contains = "2x4"     # 대소문자 무시 부분 일치. 생략하면 전체
}
# → flavors[*].{ id, name, vcpus, ram, disk }

data "ktcloud_images" "rocky" {
  name_contains = "rocky"
}
# → images[*].{ id, name, status, min_disk, min_ram }
# (내부적으로 limit=1000 고정 조회 — 안 그러면 kt cloud API가 일부만 돌려줌)

data "ktcloud_networks" "dmz" {
  name_contains = "DMZ"     # 대소문자 무시 부분 일치. 생략하면 전체
}
# → networks[*].{ id(=refId, networks.uuid 에 쓸 값), network_id, name, cidr, gateway_ip, type, status, shared }
```

> ⚠️ 일부 항목(외부 업링크 등, `type = "ENT"`)은 `id`(refId)가 비어 있습니다. VM에
> 연결할 땐 `id`가 비어있지 않은 항목만 쓰세요.

---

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
| `zone_id` | `ktcloud_g_zones` | `id` |
| `product_code` (상품 코드) | `ktcloud_g_product_types` | `product_code` |
| `service_offering_id` (CPU/Memory) | `ktcloud_g_product_types` | `service_offering_id` (설명: `service_offering_desc`) |
| `template_id` (OS) | `ktcloud_g_product_types` | `template_id` (설명: `template_desc`) |
| `disk_offering_id` (루트 디스크) | `ktcloud_g_product_types` | `disk_offering_id` (설명: `disk_offering_desc`) |

```hcl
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

### VM 생성

```hcl
resource "ktcloud_g_server" "web" {
  zone_id      = var.zone_id
  product_code = "${var.product_code}_rootonly"   # Seoul M2 는 조회한 코드 뒤에 "_rootonly" 를 붙임
  name         = "web-01"
}
```

삭제할 때는 VM 을 정지한 뒤 삭제하고, `service_offering_id` 를 바꾸면 VM 이 재시작됩니다.
전체 인자는 [docs/resources/g_server.md](docs/resources/g_server.md), 예제는
[examples/g-platform](examples/g-platform/main.tf) 를 참고하세요.

---

## 디버깅

```bash
TF_LOG=DEBUG terraform apply 2>&1 | tee tf.log
```

API 요청/응답 원문이 필요하면 `internal/client/client.go` 의 `roundTrip` 에
`tflog.Debug` 를 추가하세요. 오류 메시지에는 이미 요청 method/URL/HTTP status/응답 본문이
포함됩니다.

---

## 개발 · 기여

`GUIDE.md` 에 Rocky Linux 기준 전체 작업 절차(빌드 → 로컬 테스트 → git push → 배포)와
직접 수정해야 하는 파일 목록이 정리되어 있습니다.

## 라이선스

MPL-2.0 (HashiCorp Provider 관례). 필요에 따라 변경하세요.
