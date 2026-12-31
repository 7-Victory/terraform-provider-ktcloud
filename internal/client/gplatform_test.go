package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

// 공식 가이드의 서명 예제와 일치해야 합니다.
func TestGSignedQueryMatchesGuide(t *testing.T) {
	got := gSignedQuery(map[string]string{
		"apiKey":   "ktCloudApiKeyForTest",
		"command":  "listAvailableProductTypes",
		"zoneid":   "ABCDEF123456",
		"response": "json",
	}, "testSecretKey")
	want := "apiKey=ktCloudApiKeyForTest&command=listAvailableProductTypes&response=json" +
		"&zoneid=ABCDEF123456&signature=PUsx0feW1MOjhuPgcyTx6BNA7W0%3D"
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func TestGEncodeSpace(t *testing.T) {
	if got := gEncode("std_cent 7.6 64bit en_2x4"); got != "std_cent%207.6%2064bit%20en_2x4" {
		t.Fatal(got)
	}
	if got := gEncode("a+b"); got != "a%2Bb" {
		t.Fatal(got)
	}
}

func TestGZoneEndpoint(t *testing.T) {
	for zone, want := range map[string]string{
		"KOR-Central A": "/server/v1/client/api",
		"kor-ha":        "/server/v1/client/api",
		"KOR-Seoul M2":  "/server/v2/client/api",
		"G-G1":          "/gserver/v1/client/api",
	} {
		c, err := NewG(GConfig{Zone: zone, APIKey: "k", SecretKey: "s"})
		if err != nil {
			t.Fatal(err)
		}
		if c.endpoint != DefaultAPIBase+want {
			t.Errorf("%s: %s", zone, c.endpoint)
		}
	}
	for _, d := range []string{"d1", "d2", "gd1", "gd4", ""} {
		if IsGZone(d) {
			t.Errorf("%q 는 D플랫폼 zone 이어야 합니다", d)
		}
	}
}

// fakeG 는 command 별 응답을 순서대로 돌려주고 호출 기록을 남깁니다.
func fakeG(t *testing.T, replies map[string][]string) (*GClient, *[]string) {
	t.Helper()
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cmd := r.URL.Query().Get("command")
		calls = append(calls, cmd)
		q := replies[cmd]
		if len(q) == 0 {
			t.Errorf("예상하지 못한 호출: %s", cmd)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if len(q) > 1 {
			replies[cmd] = q[1:]
		}
		if strings.Contains(q[0], "errorcode") && !strings.Contains(q[0], "jobstatus") {
			w.WriteHeader(http.StatusInternalServerError)
		}
		_, _ = w.Write([]byte(q[0]))
	}))
	t.Cleanup(srv.Close)
	c, err := NewG(GConfig{APIBase: srv.URL, Zone: "g-g1", APIKey: "SECRET-API-KEY", SecretKey: "s"})
	if err != nil {
		t.Fatal(err)
	}
	c.requestInterval, c.pollInterval, c.nextCall = 0, time.Millisecond, time.Time{}
	return c, &calls
}

const (
	jobPending = `{"queryasyncjobresultresponse":{"jobstatus":0}}`
	jobDone    = `{"queryasyncjobresultresponse":{"jobstatus":1,"jobresult":{"success":true}}}`
	jobFailed  = `{"queryasyncjobresultresponse":{"jobstatus":2,"jobresult":{"errorcode":530,"errortext":"no capacity"}}}`
)

func vmList(state string) string {
	return `{"listvirtualmachinesresponse":{"virtualmachine":[{"id":"vm1","state":"` + state + `"}]}}`
}

func TestGDestroyStopsRunningVMFirst(t *testing.T) {
	c, calls := fakeG(t, map[string][]string{
		"listVirtualMachines":   {vmList("Running")},
		"stopVirtualMachine":    {`{"stopvirtualmachineresponse":{"jobid":"j1"}}`},
		"destroyVirtualMachine": {`{"destroyvirtualmachineresponse":{"jobid":2}}`},
		"queryAsyncJobResult":   {jobPending, jobDone},
	})
	if err := c.DestroyServer(context.Background(), "vm1", false, time.Minute); err != nil {
		t.Fatal(err)
	}
	want := []string{"listVirtualMachines", "stopVirtualMachine", "queryAsyncJobResult",
		"queryAsyncJobResult", "destroyVirtualMachine", "queryAsyncJobResult"}
	if !reflect.DeepEqual(*calls, want) {
		t.Fatalf("got %v", *calls)
	}
}

func TestGDestroyExpunge(t *testing.T) {
	gone := `{"listvirtualmachinesresponse":{}}`
	for name, tc := range map[string]struct {
		expunge bool
		reply   string
		after   string // 삭제 후 VM 조회 응답
		wantErr string
	}{
		"일반 삭제":     {false, `{"destroyvirtualmachineresponse":{"jobid":"j"}}`, gone, ""},
		"완전삭제":      {true, `{"destroyvirtualmachineresponse":{"jobid":"j"}}`, gone, ""},
		"동기 응답":     {true, `{"destroyvirtualmachineresponse":{"success":"true"}}`, gone, ""},
		"VM 이 남음":   {true, `{"destroyvirtualmachineresponse":{"success":"true"}}`, vmList("Stopped"), "남아 있습니다"},
		"API 가 거부함": {true, `{"destroyvirtualmachineresponse":{"errorcode":"531","errortext":"not allowed"}}`, gone, "not allowed"},
	} {
		t.Run(name, func(t *testing.T) {
			var sent []string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body := map[string]string{"queryAsyncJobResult": jobDone, "listVirtualMachines": vmList("Stopped")}
				switch q := r.URL.Query(); {
				case q.Get("command") == "destroyVirtualMachine":
					sent = append(sent, q.Get("expunge"))
					if strings.Contains(tc.reply, "errorcode") {
						w.WriteHeader(http.StatusInternalServerError)
					}
					_, _ = w.Write([]byte(tc.reply))
				case len(sent) > 0 && q.Get("command") == "listVirtualMachines":
					_, _ = w.Write([]byte(tc.after))
				default:
					_, _ = w.Write([]byte(body[q.Get("command")]))
				}
			}))
			defer srv.Close()
			c, err := NewG(GConfig{APIBase: srv.URL, Zone: "kor-seoul-m2", APIKey: "k", SecretKey: "s"})
			if err != nil {
				t.Fatal(err)
			}
			c.requestInterval, c.pollInterval, c.nextCall = 0, time.Millisecond, time.Time{}

			err = c.DestroyServer(context.Background(), "vm1", tc.expunge, time.Minute)
			if tc.wantErr == "" && err != nil || tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Errorf("err = %v", err)
			}
			want := []string{""}
			if tc.expunge {
				want[0] = "true"
			}
			if !reflect.DeepEqual(sent, want) {
				t.Errorf("expunge = %q", sent)
			}
		})
	}
}

func TestGResizeRestartsVMWhenChangeFails(t *testing.T) {
	c, calls := fakeG(t, map[string][]string{
		"listVirtualMachines":            {vmList("Running")},
		"stopVirtualMachine":             {`{"stopvirtualmachineresponse":{"jobid":"j1"}}`},
		"changeServiceForVirtualMachine": {`{"changeserviceforvirtualmachineresponse":{"errorcode":"431","errortext":"bad offering"}}`},
		"startVirtualMachine":            {`{"startvirtualmachineresponse":{"jobid":"j2"}}`},
		"queryAsyncJobResult":            {jobDone},
	})
	err := c.ChangeServer(context.Background(), "vm1", GServerChange{ServiceOfferingID: "so2"}, time.Minute)
	if err == nil || !strings.Contains(err.Error(), "bad offering") {
		t.Fatalf("err = %v", err)
	}
	if !strings.Contains(strings.Join(*calls, ","), "startVirtualMachine") {
		t.Fatalf("VM 을 다시 켜지 않았습니다: %v", *calls)
	}
}

func TestGWaitForJob(t *testing.T) {
	c, _ := fakeG(t, map[string][]string{"queryAsyncJobResult": {jobPending, jobFailed}})
	err := c.WaitForJob(context.Background(), "j", time.Minute, nil)
	if err == nil || !strings.Contains(err.Error(), "no capacity") {
		t.Fatalf("err = %v", err)
	}

	c, _ = fakeG(t, map[string][]string{"queryAsyncJobResult": {
		`{"queryasyncjobresultresponse":{"jobstatus":2,"jobresult":"not enough capacity"}}`}})
	err = c.WaitForJob(context.Background(), "j", time.Minute, nil)
	if err == nil || !strings.Contains(err.Error(), "not enough capacity") {
		t.Fatalf("문자열 실패 사유가 사라졌습니다: %v", err)
	}

	// 일시적인 조회 실패는 견뎌야 합니다.
	c, _ = fakeG(t, map[string][]string{"queryAsyncJobResult": {`{"errorresponse":{"errorcode":530}}`, jobDone}})
	if err := c.WaitForJob(context.Background(), "j", time.Minute, nil); err != nil {
		t.Fatal(err)
	}
}

func TestGGetServerMissing(t *testing.T) {
	for _, reply := range []string{
		`{"listvirtualmachinesresponse":{}}`,
		vmList("Destroyed"),
		`{"listvirtualmachinesresponse":{"errorcode":431,"errortext":"incorrect long value format, or entity does not exist"}}`,
	} {
		c, _ := fakeG(t, map[string][]string{"listVirtualMachines": {reply}})
		vm, err := c.GetServer(context.Background(), "vm1")
		if err != nil || vm != nil {
			t.Errorf("%s: vm=%v err=%v", reply, vm, err)
		}
	}

	// 그 밖의 오류를 "없음"으로 처리하면 VM 이 중복 생성되므로 반드시 오류여야 합니다.
	c, _ := fakeG(t, map[string][]string{"listVirtualMachines": {
		`{"listvirtualmachinesresponse":{"errorcode":"530","errortext":"sevice is not exist."}}`}})
	if _, err := c.GetServer(context.Background(), "vm1"); err == nil {
		t.Error("오류가 반환되어야 합니다")
	}
}

func TestGErrorsDoNotLeakAPIKey(t *testing.T) {
	c, err := NewG(GConfig{APIBase: "http://127.0.0.1:1", Zone: "g-g1", APIKey: "SECRET-API-KEY", SecretKey: "s"})
	if err != nil {
		t.Fatal(err)
	}
	err = c.Call(context.Background(), "listZones", nil, nil)
	if err == nil || strings.Contains(err.Error(), "SECRET-API-KEY") || strings.Contains(err.Error(), "signature") {
		t.Fatalf("err = %v", err)
	}
}

func TestGThrottle(t *testing.T) {
	c, _ := fakeG(t, map[string][]string{"listZones": {`{"listzonesresponse":{}}`}})
	c.requestInterval = 50 * time.Millisecond
	start := time.Now()
	for i := 0; i < 3; i++ {
		if _, err := c.ListZones(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if d := time.Since(start); d < 100*time.Millisecond {
		t.Fatalf("호출 간격이 지켜지지 않았습니다: %s", d)
	}
}
