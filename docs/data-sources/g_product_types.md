---
page_title: "ktcloud_g_product_types Data Source - terraform-provider-ktcloud"
subcategory: "G Platform"
description: |-
  kt cloud G플랫폼 VM 상품 목록을 조회합니다.
---

# ktcloud_g_product_types (Data Source)

kt cloud **G플랫폼** VM 상품(CPU/Memory, OS, 디스크 조합) 목록을 조회합니다. `ktcloud_g_server`에 쓰는 `product_code`, `service_offering_id`, `template_id`, `disk_offering_id`를 여기서 확인합니다. 전체 목록은 1,000건이 넘을 수 있으니 필터를 함께 쓰세요.

## Example Usage

```terraform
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

## 사용할 때 주의할 점

- ID는 **Zone마다 다를 수 있습니다.** 같은 OS와 사양이라도 VM을 만들 Zone으로 조회하세요.
- `disk_offering_id`가 빈 값이면 기본 루트 디스크(20GB) 상품입니다. 이때는 `disk_offering_id`를 생략하세요. 같은 OS와 사양이 루트 디스크 크기별로 여러 건 나올 수 있는데, 이때 `product_code`는 서로 같으므로 크기를 고르려면 ID로 지정하세요.
- KOR-Seoul M2의 상품 코드는 조회 결과 뒤에 `_rootonly`를 직접 붙여야 합니다.
- 나중에 사양을 바꿀 VM은 `product_code` 대신 `service_offering_id` + `template_id`로 만드세요. `product_code`를 바꾸면 VM이 **재생성**됩니다.
- 조회한 값은 변수 등에 **고정해서** 쓰세요. 데이터소스를 VM에 바로 연결하면 kt cloud의 상품 목록이 바뀔 때 `template_id`가 달라져 VM 재생성이 계획될 수 있습니다.

## Schema

### Optional

- `zone_id` (String) 이 Zone의 상품만 조회합니다. **생략하면 전체가 아니라 KOR-Seoul M의 상품만 나오므로 항상 지정하세요.**
- `product_code_contains` (String) 상품 코드에 이 문자열이 포함된 상품만 반환합니다 (대소문자 무시).
- `template_desc_contains` (String) OS 설명에 이 문자열이 포함된 상품만 반환합니다 (대소문자 무시).

### Read-Only

- `product_types` (Attributes List) 조회된 상품 목록.
  - `product_code` (String) 상품 코드. `ktcloud_g_server.product_code`에 사용합니다. KOR-Seoul M2는 뒤에 `_rootonly`를 붙여야 합니다.
  - `product` (String) 상품 종류.
  - `state` (String) 사용 가능 여부(`available` / `stop`).
  - `service_offering_id`, `service_offering_desc` (String) CPU/Memory 사양.
  - `template_id`, `template_desc` (String) OS 템플릿.
  - `disk_offering_id`, `disk_offering_desc` (String) 디스크 상품. 기본 디스크를 쓰는 상품은 `disk_offering_id`가 비어 있습니다.
  - `zone_id`, `zone_desc` (String) Zone.
