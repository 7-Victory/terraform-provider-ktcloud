package client

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

const gPageSize = 100

// gListAll 은 목록 조회 명령을 모든 페이지에 대해 호출합니다.
// page 를 무시하는 API 여도 끝나도록, 새 항목이 없는 페이지에서 멈춥니다.
func gListAll[T any](ctx context.Context, c *GClient, command, key string, filters map[string]string, id func(T) string) ([]T, error) {
	params := map[string]string{"pagesize": strconv.Itoa(gPageSize)}
	for k, v := range filters {
		params[k] = v
	}

	var all []T
	seen := map[string]bool{}
	for page := 1; ; page++ {
		params["page"] = strconv.Itoa(page)
		var res map[string]json.RawMessage
		if err := c.Call(ctx, command, params, &res); err != nil {
			return nil, err
		}
		var items []T
		if raw, ok := res[key]; ok {
			if err := json.Unmarshal(raw, &items); err != nil {
				return nil, fmt.Errorf("%s 응답 파싱 실패: %w", command, err)
			}
		}
		added := 0
		for _, item := range items {
			if !seen[id(item)] {
				seen[id(item)] = true
				all = append(all, item)
				added++
			}
		}
		// pagesize 를 다 채우지 못했으면 마지막 페이지입니다.
		if added == 0 || len(items) < gPageSize {
			return all, nil
		}
	}
}

// ---------------------------------------------------------------------------
// Volume
// ---------------------------------------------------------------------------

// gCloudDiskOfferings 는 G-cloud server API 매뉴얼 3.2.1 의 용량(GB)별 diskofferingid 입니다.
var gCloudDiskOfferings = map[int64]string{
	10:  "50c485c6-e41d-428f-830e-59f0ffd8154d",
	20:  "069526c4-bbf1-430a-8449-ab2570e40bdb",
	30:  "3e06c1e2-7e04-4fb4-8103-5cf76d971930",
	40:  "5ed915de-1453-4de3-977f-f5bf593ea72e",
	50:  "8cc52473-6ee5-4427-a976-aae0d77d285c",
	60:  "fbc58135-6ca4-454b-aba8-9dd384283503",
	70:  "35448ef3-f68c-4a3a-a5f7-c98d30b0a0cf",
	80:  "5c59eede-ebb4-4e9a-8bbb-de10db834c33",
	90:  "e41c4592-8f39-475b-ab52-ce2be8145b63",
	100: "9de06f34-dd64-481f-9056-cce800a55a86",
	110: "36bdf691-d478-4e2d-9cb4-313a93ef2d1d",
	120: "725bbe60-e431-4827-be8b-a1372e0f3e51",
	130: "dc646f03-fdf2-4af5-902e-8b79927259b5",
	140: "bbeb2aec-a9d2-4daa-a349-3c23ee34f967",
	150: "eef8bf04-878e-4b13-9698-7fbddfa0798c",
	160: "78ed08a2-43e3-4edf-b875-5728c63d0f70",
	170: "770cbc0d-3757-4c81-94a4-e59665c478ed",
	180: "7e398ee1-037f-4ca7-8e1e-3c202cab5d29",
	190: "b8a42f37-1620-4f78-9bb3-5ff5a9b1561a",
	200: "3273110c-1e7a-488d-b1f7-eba8b9a5b3ae",
	210: "f4b88a37-1dde-4ba0-9f7f-37b6f000b438",
	220: "ed8e4099-4265-44e0-8ef0-667f40e95662",
	230: "9af47123-322e-42e3-9dc6-85fb5fee2d4a",
	240: "fcc99b9f-2a03-4ff0-a478-eb0a65bedf0d",
	250: "dd934901-34b0-41a1-9ff5-2a79eb17961c",
	260: "1cdbb19b-da7f-45eb-adbb-4685f98e85e5",
	270: "d5ffc915-3db9-4fa9-bdd4-caa08eb19491",
	280: "73074db6-40aa-4a42-837c-2e39760b99bd",
	290: "2cad1a3a-9c3d-44f3-b249-b8cd0e7f1e73",
	300: "8ea0c75e-80c5-4cb4-8d8c-d6a93ee6c7e5",
}

// GCloudDiskOfferingID 는 용량(GB)에 해당하는 G-Cloud diskofferingid 를 반환합니다.
func GCloudDiskOfferingID(sizeGB int64) (string, bool) {
	id, ok := gCloudDiskOfferings[sizeGB]
	return id, ok
}

// GVolumeProductCode 는 볼륨 종류(HDD/SSD)와 크기를 상품 약어(productcode)로 바꿉니다.
// iops 가 0 이 아니면 SSD-Provisioned 상품입니다. zone 에서 만들 수 없는 조합이면 오류입니다.
func (c *GClient) GVolumeProductCode(volumeType string, sizeGB, iops int64) (string, error) {
	zone := c.cfg.Zone
	small := sizeGB >= 10 && sizeGB <= 300 && sizeGB%10 == 0
	hundreds := func(from, to int64) bool { return sizeGB >= from && sizeGB <= to && sizeGB%100 == 0 }

	switch volumeType {
	case "HDD":
		if iops != 0 {
			return "", fmt.Errorf("iops 는 SSD 에만 지정할 수 있습니다")
		}
		if zone == "kor-seoul-m2" {
			if !small && !hundreds(400, 800) {
				return "", fmt.Errorf("이 zone 의 HDD 는 10~300GB(10 단위), 400~800GB(100 단위)만 가능합니다. 입력값: %d", sizeGB)
			}
		} else if !small && sizeGB != 500 {
			return "", fmt.Errorf("HDD 는 10~300GB(10 단위), 500GB 만 가능합니다. 입력값: %d", sizeGB)
		}
		return fmt.Sprintf("STG %dG", sizeGB), nil

	case "SSD":
		if zone == "kor-central-a" || zone == "kor-central-b" {
			return "", fmt.Errorf("KOR-Central A/B 에서는 SSD 볼륨을 만들 수 없습니다")
		}
		if iops == 0 {
			if zone == "kor-seoul-m" {
				return "", fmt.Errorf("KOR-Seoul M 의 SSD 볼륨은 iops 를 지정해야 만들 수 있습니다")
			}
			if !small && !hundreds(400, 500) {
				return "", fmt.Errorf("SSD 는 10~300GB(10 단위), 400GB, 500GB 만 가능합니다. 입력값: %d", sizeGB)
			}
		} else {
			if iops < 6000 || iops > 20000 || iops%1000 != 0 {
				return "", fmt.Errorf("iops 는 6000~20000 사이 1000 단위여야 합니다. 입력값: %d", iops)
			}
			if !hundreds(100, 800) {
				return "", fmt.Errorf("iops 를 지정한 SSD 는 100~800GB(100 단위)만 가능합니다. 입력값: %d", sizeGB)
			}
		}
		return fmt.Sprintf("SSD %dG", sizeGB), nil
	}
	return "", fmt.Errorf("볼륨 종류는 HDD 또는 SSD 여야 합니다. 입력값: %q", volumeType)
}

// GVolume 은 볼륨 상세 정보입니다.
type GVolume struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	Type           string     `json:"type"` // ROOT / DATADISK
	State          string     `json:"state"`
	SizeBytes      FlexString `json:"size"`
	ZoneID         string     `json:"zoneid"`
	ZoneName       string     `json:"zonename"`
	DiskOfferingID string     `json:"diskofferingid"`
	DiskOffering   string     `json:"diskofferingname"`
	ServerID       string     `json:"virtualmachineid"`
	ServerName     string     `json:"vmname"`
	DeviceID       FlexString `json:"deviceid"`
	Destroyed      FlexString `json:"destroyed"`
	UsagePlan      string     `json:"usageplantype"`
	Tags           GTags      `json:"tags"`
	Created        string     `json:"created"`
}

// SizeGB 는 볼륨 크기를 GB 단위로 반환합니다. 알 수 없으면 0 입니다.
func (v *GVolume) SizeGB() int64 {
	bytes, err := strconv.ParseInt(string(v.SizeBytes), 10, 64)
	if err != nil {
		return 0
	}
	return bytes >> 30
}

type gVolumeResult struct {
	Volume GVolume `json:"volume"`
}

// CreateVolume 은 볼륨 생성을 요청하고 볼륨 ID 와 Job ID 를 반환합니다. (완료를 기다리지 않음)
func (c *GClient) CreateVolume(ctx context.Context, params map[string]string) (id, jobID string, err error) {
	var job gJob
	if err := c.Call(ctx, "createVolume", params, &job); err != nil {
		return "", "", err
	}
	return job.ID, string(job.JobID), nil
}

// WaitForVolumeJob 은 볼륨 생성/연결 작업의 완료를 기다리고 결과 볼륨을 반환합니다.
func (c *GClient) WaitForVolumeJob(ctx context.Context, jobID string, timeout time.Duration) (*GVolume, error) {
	var res gVolumeResult
	if err := c.WaitForJob(ctx, jobID, timeout, &res); err != nil {
		return nil, err
	}
	return &res.Volume, nil
}

// ListVolumes 는 볼륨 목록을 조회합니다. filters 는 zoneid, virtualmachineid 등 API 파라미터입니다.
func (c *GClient) ListVolumes(ctx context.Context, filters map[string]string) ([]GVolume, error) {
	return gListAll(ctx, c, "listVolumes", "volume", filters, func(v GVolume) string { return v.ID })
}

// GetVolume 은 볼륨을 조회합니다. 없거나 이미 삭제된 볼륨이면 nil 을 반환합니다.
func (c *GClient) GetVolume(ctx context.Context, id string) (*GVolume, error) {
	var res struct {
		Volumes []GVolume `json:"volume"`
	}
	if err := c.Call(ctx, "listVolumes", map[string]string{"id": id}, &res); err != nil {
		if isGNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	for i := range res.Volumes {
		v := &res.Volumes[i]
		if v.ID != id {
			continue
		}
		if v.Destroyed == "true" || v.State == "Destroy" || v.State == "Expunging" || v.State == "Expunged" {
			return nil, nil
		}
		return v, nil
	}
	return nil, nil
}

// GetRootVolume 은 VM 의 루트 볼륨을 조회합니다.
func (c *GClient) GetRootVolume(ctx context.Context, serverID string) (*GVolume, error) {
	vols, err := c.ListVolumes(ctx, map[string]string{"virtualmachineid": serverID})
	if err != nil {
		return nil, err
	}
	for i := range vols {
		if vols[i].Type == "ROOT" && vols[i].ServerID == serverID {
			return &vols[i], nil
		}
	}
	return nil, fmt.Errorf("VM %s 의 루트 볼륨을 찾을 수 없습니다", serverID)
}

// UpdateVolumeUsagePlan 은 추가 볼륨의 요금제를 변경합니다. (hourly / monthly)
func (c *GClient) UpdateVolumeUsagePlan(ctx context.Context, id, plan string) error {
	var res struct {
		Success FlexString `json:"success"`
		Text    FlexString `json:"text"`
	}
	if err := c.Call(ctx, "updateUsagePlanTypeForServer",
		map[string]string{"id": id, "type": "volume", "planType": plan}, &res); err != nil {
		return err
	}
	if res.Success != "true" {
		return fmt.Errorf("요금제 변경이 거부되었습니다: %s", res.Text)
	}
	return nil
}

// AttachVolume 은 볼륨 연결을 요청하고 Job ID 를 반환합니다. deviceID 가 비어 있으면 자동 할당됩니다.
// 완료 후에는 WaitForAttach 로 결과를 확인하세요.
func (c *GClient) AttachVolume(ctx context.Context, volumeID, serverID, deviceID string) (jobID string, err error) {
	var job gJob
	err = c.Call(ctx, "attachVolume",
		map[string]string{"id": volumeID, "virtualmachineid": serverID, "deviceid": deviceID}, &job)
	return string(job.JobID), err
}

// WaitForAttach 는 볼륨 연결 작업이 끝나고 조회 결과에 반영되기를 기다립니다.
func (c *GClient) WaitForAttach(ctx context.Context, jobID, volumeID, serverID string, timeout time.Duration) (*GVolume, error) {
	vol, err := c.WaitForVolumeJob(ctx, jobID, timeout)
	if err != nil {
		return nil, err
	}
	// 연결은 이미 성공했으므로, 조회에 반영되지 않거나 조회가 실패해도 오류로 처리하지 않습니다.
	if latest, attached, err := c.WaitVolumeAttached(ctx, volumeID, serverID, gAttachSettleTries); err == nil && attached {
		return latest, nil
	}
	return vol, nil
}

// gAttachSettleTries 는 연결/분리 작업이 끝난 뒤 조회 결과에 반영되기를 기다리는 횟수입니다.
const gAttachSettleTries = 12

// WaitVolumeAttached 는 볼륨이 serverID 에 연결된 것으로 조회될 때까지 최대 tries 번 확인하고,
// 마지막으로 확인한 볼륨과 연결 여부를 반환합니다. 연결 작업이 끝난 직후에는 조회 API 가 잠시
// 이전 상태(연결 안 됨)를 돌려주는 경우가 있습니다. 없는 볼륨이거나 다른 VM 에 연결돼 있으면
// 기다리지 않습니다.
func (c *GClient) WaitVolumeAttached(ctx context.Context, volumeID, serverID string, tries int) (*GVolume, bool, error) {
	for i := 1; ; i++ {
		v, err := c.GetVolume(ctx, volumeID)
		if err != nil {
			return nil, false, err
		}
		if v == nil || v.ServerID != "" || i >= tries {
			return v, v != nil && v.ServerID == serverID, nil
		}
		if err := sleepContext(ctx, c.pollInterval); err != nil {
			return nil, false, err
		}
	}
}

// DetachVolume 은 볼륨을 serverID 의 VM 에서 분리합니다. 이미 분리됐거나 다른 VM 에
// 연결된 볼륨이면 아무것도 하지 않습니다.
func (c *GClient) DetachVolume(ctx context.Context, volumeID, serverID string, timeout time.Duration) error {
	_, attached, err := c.WaitVolumeAttached(ctx, volumeID, serverID, 2)
	if err != nil || !attached {
		return err
	}
	if err := c.serverJob(ctx, "detachVolume", volumeID, timeout); err != nil {
		return err
	}
	// 분리는 이미 끝났으므로, 조회에 반영되지 않거나 조회가 실패해도 오류로 처리하지 않습니다.
	for i := 0; i < gAttachSettleTries; i++ {
		v, err := c.GetVolume(ctx, volumeID)
		if err != nil || v == nil || v.ServerID != serverID || sleepContext(ctx, c.pollInterval) != nil {
			break
		}
	}
	return nil
}

// DeleteVolume 은 볼륨을 삭제합니다. 다른 명령과 달리 동기식입니다.
func (c *GClient) DeleteVolume(ctx context.Context, id string) error {
	v, err := c.GetVolume(ctx, id)
	if err != nil || v == nil {
		return err
	}
	if v.ServerID != "" {
		return fmt.Errorf("볼륨이 VM %s 에 연결되어 있습니다. 먼저 연결을 해제하세요", v.ServerID)
	}
	var res struct {
		Success FlexString `json:"success"`
		Text    FlexString `json:"displaytext"`
	}
	if err := c.Call(ctx, "deleteVolume", map[string]string{"id": id}, &res); err != nil {
		return err
	}
	if res.Success != "true" {
		return fmt.Errorf("볼륨 삭제가 거부되었습니다: %s", res.Text)
	}
	return nil
}
