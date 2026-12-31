---
page_title: "ktcloud_g_server Resource - terraform-provider-ktcloud"
subcategory: "G Platform"
description: |-
  kt cloud G플랫폼 가상 서버(VM)를 관리합니다.
---

# ktcloud_g_server (Resource)

kt cloud **G플랫폼** 가상 서버(VM)를 관리합니다. provider의 `zone`이 G플랫폼 zone이어야 합니다.

## Example Usage

상품 코드로 지정:

```terraform
resource "ktcloud_g_server" "web" {
  zone_id      = var.zone_id
  product_code = "${var.product_code}_rootonly" # Seoul M2. 다른 zone 은 조회한 코드 그대로
  name         = "web-01"
  display_name = "web-01"
  keypair_name = "my-key"
}
```

ID로 지정 (생성 후 사양 변경이 필요하면 이 방식을 쓰세요):

```terraform
resource "ktcloud_g_server" "web" {
  zone_id             = var.zone_id
  service_offering_id = var.service_offering_id
  template_id         = var.template_id
  disk_offering_id    = var.disk_offering_id
  name                = "web-01"
}
```

루트 볼륨, 전원 상태, 태그까지 지정 (G-G1은 `power_state`와 `tags`만 가능):

```terraform
resource "ktcloud_g_server" "web" {
  zone_id             = var.zone_id
  service_offering_id = var.service_offering_id
  template_id         = var.template_id
  os_type             = "linux"
  root_volume_size    = 50
  ha_enabled          = true
  power_state         = "running"
  tags                = { env = "dev" }
}
```

## Schema

### Required

- `zone_id` (String) VM을 만들 Zone ID. [`ktcloud_g_zones`](../data-sources/g_zones.md)로 조회합니다. 변경 시 **재생성**.

### Optional

`product_code`를 지정하거나, `service_offering_id`와 `template_id`를 모두 지정해야 합니다. 두 방식은 함께 쓸 수 없습니다. 예외로 사용자 이미지를 쓸 때는 `product_code = "std_usertemplate_1x1"`처럼 적고 `template_id`에 이미지 ID를 함께 지정합니다.

- `product_code` (String) 상품 코드(`상품종류_OS약어_사양`). **KOR-Seoul M2는 [`ktcloud_g_product_types`](../data-sources/g_product_types.md)로 조회한 코드 뒤에 `_rootonly`를 직접 붙여야 합니다.** 조회 결과에는 붙어 있지 않습니다. 변경 시 **재생성**.
- `service_offering_id` (String) CPU/Memory 사양 ID. [`ktcloud_g_product_types`](../data-sources/g_product_types.md)로 조회합니다. 변경 시 재생성하지 않지만 **VM이 정지됐다가 다시 시작됩니다.** 이미 정지된 VM은 정지 상태로 둡니다.
- `template_id` (String) OS 템플릿 ID. [`ktcloud_g_product_types`](../data-sources/g_product_types.md)로 조회합니다. 변경 시 **재생성**.
- `disk_offering_id` (String) 루트 디스크 상품 ID. [`ktcloud_g_product_types`](../data-sources/g_product_types.md)로 조회합니다. 생략하면 기본 20GB. 변경 시 **재생성**.
- `name` (String) VM hostname. 생략하면 임의로 생성됩니다. 변경 시 **재생성**.
- `display_name` (String) VM 표시 이름. 재생성 없이 변경됩니다.
- `usage_plan_type` (String) `hourly`(생략 시 기본값), `monthly`, `1year`, `2year`, `3year`. G-G1은 `hourly`, `monthly`, `1year`만 됩니다. 생성 후에는 `hourly`와 `monthly`로만 변경할 수 있습니다.
- `keypair_name` (String) SSH 키페어 이름. 변경 시 **재생성**.
- `network_ids` (List of String) 연결할 네트워크 ID 목록. Enterprise Security에서는 필수입니다. 변경 시 **재생성**.
- `user_data` (String) 생성 직후 실행할 스크립트. 평문으로 입력하면 Provider가 base64로 인코딩합니다. 최대 2KB. 변경 시 **재생성**.
- `account` (String), `domain_id` (String) 특정 계정에 VM을 만들 때 함께 지정합니다. 변경 시 **재생성**.
- `group` (String) VM 옵션 그룹. 변경 시 **재생성**.
- `hypervisor` (String) VM을 배포할 하이퍼바이저. 변경 시 **재생성**.
- `keyboard` (String) 키보드 유형(`us`, `jp` 등). 변경 시 **재생성**.
- `run_sysprep` (Boolean) 사용자 Custom Windows 이미지 사용 시 Sysprep 수행 여부. 변경 시 **재생성**.
- `root_volume_size` (Number) 루트 볼륨 크기(GB). `50`(Linux만), `80`, `100`. `os_type`과 함께 지정합니다. 줄일 수 없고, **변경할 때 VM이 정지됐다가 다시 시작됩니다.** VM을 만든 뒤 적용하는 방식이라 생성할 때 지정해도 한 번 정지합니다. G-G1에서는 쓸 수 없습니다.
- `os_type` (String) `linux` 또는 `windows`. `root_volume_size`를 지정할 때 필요합니다.
- `ha_enabled` (Boolean) HA(고가용성) 기능 사용 여부. 재생성 없이 변경됩니다. G-G1에서는 쓸 수 없습니다.
- `power_state` (String) 유지할 전원 상태. `running` 또는 `stopped`. 생략하면 전원 상태를 관리하지 않습니다.
- `expunge_on_destroy` (Boolean) `true`면 VM을 삭제할 때(재생성 포함) **완전삭제**합니다. **복구할 수 없습니다.** 생략하면 일반 삭제입니다. G-G1에서는 쓸 수 없습니다.
- `tags` (Map of String) 태그. 지정하면 이 목록에 없는 기존 태그는 삭제됩니다. 생략하면 태그를 관리하지 않습니다.

### Read-Only

- `id` (String) VM ID.
- `state` (String) VM 상태(`Running`, `Stopped` 등).
- `private_ip` (String) 기본 NIC의 사설 IP.
- `zone_name` (String) Zone 이름.
- `password` (String, Sensitive) VM 최초 비밀번호. **tfstate에 평문으로 저장됩니다.**
- `created_at` (String) 생성 시각.

## 주의사항

- G플랫폼 API는 정지된 VM만 삭제할 수 있어, `terraform destroy`는 VM을 **정지한 뒤 삭제**합니다.
- VM을 일반 삭제하면 **24시간 동안 같은 `name`(hostname)으로 VM을 만들 수 없습니다.** `name`을 지정한 VM이 재생성되면 기존 VM은 삭제되고 새 VM 생성은 실패할 수 있습니다. 바로 다시 써야 하면 `expunge_on_destroy = true`를 **먼저 apply한 뒤** 삭제하거나 재생성하세요. 완전삭제한 VM은 복구할 수 없습니다.
- `_rootonly`가 아닌 상품 코드는 데이터 볼륨을 함께 만듭니다. Provider는 이 볼륨을 관리하지 않으므로, 삭제 후 볼륨이 남아 과금되지 않는지 콘솔에서 확인하세요.
- G-Cloud 매뉴얼에 따르면 월 단위나 1년 약정으로 만든 VM은 **생성 당일 삭제할 수 없습니다.** 시험용 VM은 `hourly`로 만드세요.
- `service_offering_id`와 `root_volume_size`를 함께 바꾸면 VM을 한 번만 정지합니다.
- `root_volume_size`, `ha_enabled`, `power_state`, `tags`는 VM을 만든 뒤 적용합니다. 이 단계에서 실패하면 리소스가 tainted 상태가 되어 다음 apply 때 VM이 재생성됩니다. 기존 VM을 유지하려면 `terraform untaint`를 먼저 실행하세요.
- 신규 계정은 가입 5분 후부터 VM을 만들 수 있습니다.

## Import

```shell
terraform import ktcloud_g_server.web <VM-ID>
```

> `product_code`, `keypair_name`, `network_ids`, `user_data` 등은 API로 조회할 수 없습니다. import한 VM의 HCL에 이 값을 적으면 **재생성(기존 VM 삭제)** 이 계획됩니다. import한 VM은 `service_offering_id` + `template_id` 방식으로 작성하고, 나머지는 `lifecycle { ignore_changes = [...] }`로 무시하세요. 적용 전에 반드시 `terraform plan`을 확인하세요.
