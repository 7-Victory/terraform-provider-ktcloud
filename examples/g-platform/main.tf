terraform {
  required_version = ">= 1.5.0"

  required_providers {
    ktcloud = {
      source = "7-Victory/ktcloud"
    }
  }
}

# 자격증명은 코드에 넣지 말고 환경변수를 쓰세요. (콘솔 > API Key 메뉴에서 확인)
#   export KTCLOUD_API_KEY='...'
#   export KTCLOUD_SECRET_KEY='...'
provider "ktcloud" {
  zone = "kor-seoul-m2" # G-G1 은 "g-g1"
}

variable "zone_id" {
  type        = string
  description = "VM 을 만들 Zone ID (아래 zones 출력에서 확인)"
}

variable "product_code" {
  type        = string
  description = "상품 코드 (아래 product_types 출력에서 확인, _rootonly 제외)"
}

data "ktcloud_g_zones" "all" {}

data "ktcloud_g_product_types" "small" {
  zone_id               = var.zone_id
  product_code_contains = "2x4"
}

resource "ktcloud_g_server" "web" {
  zone_id         = var.zone_id
  product_code    = "${var.product_code}_rootonly" # Seoul M2 는 _rootonly 필수
  name            = "tf-demo"
  display_name    = "tf-demo"
  usage_plan_type = "hourly"
}

output "zones" {
  value = data.ktcloud_g_zones.all.zones
}

output "product_types" {
  value = data.ktcloud_g_product_types.small.product_types
}

output "private_ip" {
  value = ktcloud_g_server.web.private_ip
}
