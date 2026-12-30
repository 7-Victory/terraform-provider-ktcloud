---
page_title: "ktcloud_g_product_types Data Source - terraform-provider-ktcloud"
subcategory: "G Platform"
description: |-
  kt cloud G플랫폼 VM 상품 목록을 조회합니다.
---

# ktcloud_g_product_types (Data Source)

kt cloud **G플랫폼** VM 상품(CPU/Memory, OS, 디스크 조합) 목록을 조회합니다. 전체 목록은 1,000건이 넘을 수 있으니 필터를 함께 쓰세요.

## Example Usage

```terraform
data "ktcloud_g_product_types" "small" {
  zone_id               = var.zone_id
  product_code_contains = "2x4"
}
```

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
