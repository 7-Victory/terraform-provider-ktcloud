---
page_title: "ktcloud_g_volume_attachment Resource - terraform-provider-ktcloud"
subcategory: "G Platform"
description: |-
  kt cloud G플랫폼 볼륨을 VM에 연결합니다.
---

# ktcloud_g_volume_attachment (Resource)

kt cloud **G플랫폼** 볼륨을 VM에 연결(attach)합니다. 이 리소스를 삭제하면 연결만 해제(detach)되고 볼륨은 남습니다.

## Example Usage

```terraform
resource "ktcloud_g_volume_attachment" "data" {
  server_id = ktcloud_g_server.web.id
  volume_id = ktcloud_g_volume.data.id
}
```

## Schema

모든 변경은 분리 후 다시 연결합니다.

### Required

- `server_id` (String) VM ID.
- `volume_id` (String) 볼륨 ID.

### Optional

- `device_id` (Number) 장치 번호. 생략하면 자동 할당됩니다. Linux 기준 `1`=`/dev/xvdb`, `2`=`/dev/xvdc`, `4`=`/dev/xvde`, `5`=`/dev/xvdf`, `6`=`/dev/xvdg`, `7`=`/dev/xvdh`, `8`=`/dev/xvdi`, `9`=`/dev/xvdj`입니다.

### Read-Only

- `id` (String) `<server_id>/<volume_id>` 형식의 복합 ID.

## 주의사항

- 분리하기 전에 VM 안에서 파일시스템을 unmount하세요.
- 볼륨과 VM의 상품 유형(standard / premium)이 같아야 합니다.
- VM과 함께 만들어진 볼륨은 분리할 수 없습니다.

## Import

```shell
terraform import ktcloud_g_volume_attachment.data <SERVER-ID>/<VOLUME-ID>
```
