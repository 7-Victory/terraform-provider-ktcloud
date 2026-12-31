package client

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

func volList(serverID string) string {
	return `{"listvolumesresponse":{"count":1,"volume":[{"id":"v1","type":"DATADISK","size":53687091200,` +
		`"state":"Ready","destroyed":false,"deviceid":2,"virtualmachineid":"` + serverID + `"}]}}`
}

func TestGVolumeParsing(t *testing.T) {
	c, _ := fakeG(t, map[string][]string{"listVolumes": {volList("vm1")}})
	v, err := c.GetVolume(context.Background(), "v1")
	if err != nil || v == nil {
		t.Fatal(v, err)
	}
	if v.SizeGB() != 50 || v.DeviceID != "2" || v.ServerID != "vm1" {
		t.Fatalf("%+v", v)
	}
}

func TestGDetachOnlyFromExpectedServer(t *testing.T) {
	c, calls := fakeG(t, map[string][]string{"listVolumes": {volList("other-vm")}})
	if err := c.DetachVolume(context.Background(), "v1", "vm1", time.Minute); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(*calls, []string{"listVolumes"}) {
		t.Fatalf("다른 VM 의 볼륨을 분리하려 했습니다: %v", *calls)
	}

	c, calls = fakeG(t, map[string][]string{
		// 조회 지연: 연결된 볼륨이 처음에는 분리된 것으로, 분리 후에는 연결된 것으로 나옴
		"listVolumes":         {volList(""), volList("vm1"), volList("vm1"), volList("")},
		"detachVolume":        {`{"detachvolumeresponse":{"jobid":"j"}}`},
		"queryAsyncJobResult": {jobDone},
	})
	if err := c.DetachVolume(context.Background(), "v1", "vm1", time.Minute); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(*calls, []string{"listVolumes", "listVolumes", "detachVolume", "queryAsyncJobResult", "listVolumes", "listVolumes"}) {
		t.Fatal(*calls)
	}
}

func TestGDeleteVolume(t *testing.T) {
	c, _ := fakeG(t, map[string][]string{"listVolumes": {volList("vm1")}})
	if err := c.DeleteVolume(context.Background(), "v1"); err == nil {
		t.Fatal("연결된 볼륨을 삭제하면 안 됩니다")
	}

	// HTTP 200 이어도 success=false 면 실패입니다.
	c, _ = fakeG(t, map[string][]string{
		"listVolumes":  {volList("")},
		"deleteVolume": {`{"deletevolumeresponse":{"success":"false","displaytext":"delete refused"}}`},
	})
	if err := c.DeleteVolume(context.Background(), "v1"); err == nil || !strings.Contains(err.Error(), "delete refused") {
		t.Fatalf("err = %v", err)
	}

	c, _ = fakeG(t, map[string][]string{"listVolumes": {`{"listvolumesresponse":{}}`}})
	if err := c.DeleteVolume(context.Background(), "v1"); err != nil {
		t.Fatalf("이미 없는 볼륨은 성공이어야 합니다: %v", err)
	}
}

func TestGListPaging(t *testing.T) {
	page := func(from, n int) string {
		var items []string
		for i := from; i < from+n; i++ {
			items = append(items, fmt.Sprintf(`{"id":"v%d"}`, i))
		}
		return `{"listvolumesresponse":{"volume":[` + strings.Join(items, ",") + `]}}`
	}
	c, _ := fakeG(t, map[string][]string{"listVolumes": {page(0, gPageSize), page(gPageSize, 5)}})
	vols, err := c.ListVolumes(context.Background(), nil)
	if err != nil || len(vols) != gPageSize+5 {
		t.Fatal(len(vols), err)
	}

	// page 파라미터를 무시하고 항상 같은 목록을 주는 경우에도 끝나야 합니다.
	c, calls := fakeG(t, map[string][]string{"listVolumes": {page(0, gPageSize)}})
	vols, err = c.ListVolumes(context.Background(), nil)
	if err != nil || len(vols) != gPageSize || len(*calls) != 2 {
		t.Fatal(len(vols), len(*calls), err)
	}
}

func TestGVolumeProductCode(t *testing.T) {
	for _, tc := range []struct {
		zone, kind string
		size, iops int64
		want       string // 비어 있으면 오류여야 함
	}{
		{"kor-seoul-m2", "HDD", 100, 0, "STG 100G"},
		{"kor-seoul-m2", "HDD", 400, 0, "STG 400G"},
		{"kor-central-a", "HDD", 500, 0, "STG 500G"},
		{"kor-central-a", "HDD", 400, 0, ""},
		{"kor-central-a", "HDD", 15, 0, ""},
		{"kor-central-b", "SSD", 100, 6000, ""},
		{"kor-seoul-m2", "SSD", 10, 0, "SSD 10G"},
		{"kor-seoul-m2", "SSD", 600, 0, ""},
		{"kor-seoul-m2", "SSD", 600, 6000, "SSD 600G"},
		{"kor-seoul-m2", "SSD", 110, 6000, ""},
		{"kor-seoul-m2", "SSD", 100, 6500, ""},
		{"kor-seoul-m2", "SSD", 100, 21000, ""},
		{"kor-seoul-m", "SSD", 100, 0, ""},
		{"kor-seoul-m", "SSD", 100, 20000, "SSD 100G"},
		{"kor-seoul-m", "HDD", 100, 6000, ""},
	} {
		c := &GClient{cfg: GConfig{Zone: tc.zone}}
		got, err := c.GVolumeProductCode(tc.kind, tc.size, tc.iops)
		if got != tc.want || (err == nil) != (tc.want != "") {
			t.Errorf("%+v -> %q, %v", tc, got, err)
		}
	}
}

func TestGSetTags(t *testing.T) {
	c, calls := fakeG(t, map[string][]string{
		"deleteTags":          {`{"deletetagsresponse":{"jobid":"j"}}`},
		"createTags":          {`{"createtagsresponse":{"jobid":"j"}}`},
		"queryAsyncJobResult": {jobDone},
	})
	ctx, cur := context.Background(), map[string]string{"a": "1", "b": "2"}

	// 바뀐 것이 없으면 호출하지 않아야 합니다. 빈 deleteTags 는 모든 태그를 지웁니다.
	if err := c.SetTags(ctx, GTagVolume, "v1", cur, cur, time.Minute); err != nil || len(*calls) != 0 {
		t.Fatal(err, *calls)
	}
	if err := c.SetTags(ctx, GTagVolume, "v1", cur, map[string]string{"a": "1", "b": "3"}, time.Minute); err != nil {
		t.Fatal(err)
	}
	if want := []string{"deleteTags", "queryAsyncJobResult", "createTags", "queryAsyncJobResult"}; !reflect.DeepEqual(*calls, want) {
		t.Fatal(*calls)
	}
}

func TestGTagsParsing(t *testing.T) {
	for raw, want := range map[string]GTags{
		`{"tags":[{"key":"env","value":"dev"}]}`: {"env": "dev"},
		`{"tags":[]}`:                            {},
		`{"tags":"unexpected"}`:                  {},
	} {
		var s GServer
		if err := json.Unmarshal([]byte(raw), &s); err != nil || !reflect.DeepEqual(s.Tags, want) {
			t.Errorf("%s -> %v, %v", raw, s.Tags, err)
		}
	}
}

func TestGRootVolumeShrinkDoesNotStopVM(t *testing.T) {
	c, calls := fakeG(t, map[string][]string{
		"listVirtualMachines": {vmList("Running")},
		"listVolumes":         {strings.Replace(volList("vm1"), "DATADISK", "ROOT", 1)}, // 50GB
	})
	change := func(size int64) error {
		return c.ChangeServer(context.Background(), "vm1", GServerChange{RootVolumeSizeGB: size}, time.Minute)
	}
	if err := change(20); err == nil {
		t.Fatal("축소는 오류여야 합니다")
	}
	if err := change(50); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(*calls, ","), "stopVirtualMachine") {
		t.Fatalf("변경할 것이 없는데 VM 을 정지했습니다: %v", *calls)
	}
}

func TestGAttachWaitsUntilVisible(t *testing.T) {
	c, calls := fakeG(t, map[string][]string{
		"queryAsyncJobResult": {jobDone},
		"listVolumes":         {volList(""), volList(""), volList("vm1")},
	})
	v, err := c.WaitForAttach(context.Background(), "j", "v1", "vm1", time.Minute)
	if err != nil || v.ServerID != "vm1" || v.DeviceID != "2" || len(*calls) != 4 {
		t.Fatalf("%+v %v %v", v, err, *calls)
	}
}
