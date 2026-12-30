package client

import (
	"context"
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
		"listVolumes":         {volList("vm1")},
		"detachVolume":        {`{"detachvolumeresponse":{"jobid":"j"}}`},
		"queryAsyncJobResult": {jobDone},
	})
	if err := c.DetachVolume(context.Background(), "v1", "vm1", time.Minute); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(*calls, []string{"listVolumes", "detachVolume", "queryAsyncJobResult"}) {
		t.Fatal(*calls)
	}
}

func TestGDeleteVolume(t *testing.T) {
	c, _ := fakeG(t, map[string][]string{"listVolumes": {volList("vm1")}})
	if err := c.DeleteVolume(context.Background(), "v1"); err == nil {
		t.Fatal("연결된 볼륨을 삭제하면 안 됩니다")
	}

	// HTTP 200 이어도 success=false 면 실패입니다. (당일 삭제 제한 등)
	c, _ = fakeG(t, map[string][]string{
		"listVolumes":  {volList("")},
		"deleteVolume": {`{"deletevolumeresponse":{"success":"false","displaytext":"same day"}}`},
	})
	if err := c.DeleteVolume(context.Background(), "v1"); err == nil || !strings.Contains(err.Error(), "same day") {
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
