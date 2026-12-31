package client

import (
	"context"
	"crypto/hmac"
	"crypto/sha1" // #nosec G505 - kt cloud G플랫폼 규격이 HMAC-SHA1 을 요구함
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ---------------------------------------------------------------------------
// G플랫폼 (CloudStack 계열) Open API 클라이언트
//
// D플랫폼(client.go)과 달리 토큰이 없고, 모든 요청이
//   GET {api_base}/{server/v1|server/v2|gserver/v1}/client/api?apiKey=..&command=..&signature=..
// 형태입니다. 응답은 {"<command 소문자>response": {...}} 로 감싸져 옵니다.
// ---------------------------------------------------------------------------

// gZonePaths 는 zone 이름별 API End Point 경로입니다.
var gZonePaths = map[string]string{
	// Zone Group 1
	"kor-central-a": "server/v1",
	"kor-central-b": "server/v1",
	"kor-seoul-m":   "server/v1",
	"kor-ha":        "server/v1",
	// Zone Group 2
	"kor-seoul-m2":        "server/v2",
	"enterprise-security": "server/v2",
	"finance":             "server/v2",
	// 공공(G-Cloud). 일반 가이드에는 없고 "G-cloud server API" 매뉴얼에 있는 주소입니다.
	"g-g1": "gserver/v1",
}

const (
	// 호출 제한은 초당 1건입니다. 네트워크 지연 편차를 감안해 약간 여유를 둡니다.
	gRequestInterval = 1100 * time.Millisecond
	gPollInterval    = 5 * time.Second
	// Job 조회가 연속으로 이만큼 실패해야 포기합니다. (일시 장애로 생성 중인 VM 을 놓치지 않도록)
	gMaxPollErrors = 5
)

// NormalizeGZone 은 "KOR-Seoul M2" 같은 표기를 "kor-seoul-m2" 로 통일합니다.
func NormalizeGZone(zone string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.ReplaceAll(zone, "_", "-")), "-"))
}

// IsGZone 은 G플랫폼 zone 이름인지 판단합니다.
func IsGZone(zone string) bool {
	_, ok := gZonePaths[NormalizeGZone(zone)]
	return ok
}

// GZones 는 지원하는 G플랫폼 zone 이름 목록입니다.
func GZones() []string {
	names := make([]string, 0, len(gZonePaths))
	for name := range gZonePaths {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// GConfig 는 GClient 생성에 필요한 설정입니다.
type GConfig struct {
	APIBase   string
	Zone      string
	APIKey    string
	SecretKey string
	Insecure  bool
	Timeout   time.Duration
}

// GClient 는 G플랫폼 Open API 호출용 클라이언트입니다.
type GClient struct {
	cfg      GConfig
	endpoint string
	http     *http.Client

	requestInterval time.Duration
	pollInterval    time.Duration

	mu       sync.Mutex
	nextCall time.Time
}

// GAPIError 는 G플랫폼 API 오류입니다. URL 에는 apiKey 와 서명이, 응답 본문에는 VM
// 비밀번호가 들어갈 수 있으므로 둘 다 오류에 담지 않습니다.
type GAPIError struct {
	Command    string
	StatusCode int
	Code       string
	Text       string
}

func (e *GAPIError) Error() string {
	return fmt.Sprintf("kt cloud G플랫폼 API 오류: %s -> HTTP %d, errorcode=%s: %s",
		e.Command, e.StatusCode, e.Code, e.Text)
}

// FlexString 은 같은 필드가 문자열/숫자/불리언으로 섞여 오는 응답을 문자열로 통일합니다.
type FlexString string

// UnmarshalJSON 은 json.Unmarshaler 구현입니다.
func (s *FlexString) UnmarshalJSON(data []byte) error {
	raw := strings.TrimSpace(string(data))
	switch {
	case raw == "null":
		*s = ""
	case strings.HasPrefix(raw, `"`):
		var v string
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		*s = FlexString(v)
	case strings.HasPrefix(raw, "{"), strings.HasPrefix(raw, "["):
		return fmt.Errorf("스칼라 값이 필요한 위치에 객체/배열이 왔습니다")
	default:
		*s = FlexString(raw)
	}
	return nil
}

// IsGCloud 는 공공(G-Cloud) API 를 쓰는지 반환합니다. 일부 파라미터 규격이 다릅니다.
func (c *GClient) IsGCloud() bool { return gZonePaths[c.cfg.Zone] == "gserver/v1" }

// Zone 은 provider 에 지정된 zone 이름을 "kor-seoul-m2" 형태로 반환합니다.
func (c *GClient) Zone() string { return c.cfg.Zone }

// NewG 는 설정을 검증하고 GClient 를 생성합니다.
func NewG(cfg GConfig) (*GClient, error) {
	cfg.Zone = NormalizeGZone(cfg.Zone)
	apiPath, ok := gZonePaths[cfg.Zone]
	if !ok {
		return nil, fmt.Errorf("알 수 없는 G플랫폼 zone %q (사용 가능: %s)", cfg.Zone, strings.Join(GZones(), ", "))
	}
	if cfg.APIKey == "" || cfg.SecretKey == "" {
		return nil, fmt.Errorf("G플랫폼은 api_key 와 secret_key 가 모두 필요합니다")
	}
	if cfg.APIBase == "" {
		cfg.APIBase = DefaultAPIBase
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 60 * time.Second
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	if cfg.Insecure {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} // #nosec G402 - 사용자가 명시적으로 선택
	}

	return &GClient{
		cfg:             cfg,
		endpoint:        strings.TrimRight(cfg.APIBase, "/") + "/" + apiPath + "/client/api",
		http:            &http.Client{Timeout: cfg.Timeout, Transport: transport},
		requestInterval: gRequestInterval,
		pollInterval:    gPollInterval,
		// 직전 단계(plan 등)의 provider 프로세스가 막 호출을 끝냈을 수 있어 첫 호출도 기다립니다.
		nextCall: time.Now().Add(gRequestInterval),
	}, nil
}

// gEncode 는 규격대로 공백을 "+" 가 아닌 "%20" 으로 인코딩합니다.
func gEncode(v string) string {
	return strings.ReplaceAll(url.QueryEscape(v), "+", "%20")
}

// gSignedQuery 는 서명이 포함된 최종 query string 을 만듭니다.
// 값 인코딩 → 이름순 정렬 → 전체 소문자 → HMAC-SHA1 → base64 → URL 인코딩 순서입니다.
func gSignedQuery(params map[string]string, secretKey string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return strings.ToLower(keys[i]) < strings.ToLower(keys[j]) })

	pairs := make([]string, 0, len(keys))
	for _, k := range keys {
		pairs = append(pairs, k+"="+gEncode(params[k]))
	}
	query := strings.Join(pairs, "&")

	mac := hmac.New(sha1.New, []byte(secretKey))
	mac.Write([]byte(strings.ToLower(query)))
	return query + "&signature=" + gEncode(base64.StdEncoding.EncodeToString(mac.Sum(nil)))
}

func sleepContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// throttle 은 동시에 처리되는 리소스가 많아도 호출 간격을 지키도록 순번을 예약합니다.
func (c *GClient) throttle(ctx context.Context) error {
	c.mu.Lock()
	now := time.Now()
	at := c.nextCall
	if at.Before(now) {
		at = now
	}
	c.nextCall = at.Add(c.requestInterval)
	c.mu.Unlock()
	return sleepContext(ctx, at.Sub(now))
}

// Call 은 command 를 호출하고 "<command>response" 내부를 out 에 언마샬합니다.
// 값이 빈 파라미터는 보내지 않습니다. 생성 요청이 GET 이라 중복 생성 위험이 있으므로
// 여기서는 어떤 경우에도 자동 재시도하지 않습니다.
func (c *GClient) Call(ctx context.Context, command string, params map[string]string, out any) error {
	all := map[string]string{"apiKey": c.cfg.APIKey, "command": command, "response": "json"}
	for k, v := range params {
		if v != "" {
			all[k] = v
		}
	}

	if err := c.throttle(ctx); err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint+"?"+gSignedQuery(all, c.cfg.SecretKey), nil)
	if err != nil {
		return fmt.Errorf("%s 요청 생성 실패 (api_base 를 확인하세요)", command)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		// *url.Error 메시지에는 apiKey 가 포함된 URL 이 들어 있어 내부 오류만 꺼냅니다.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return fmt.Errorf("%s 요청 실패: %w", command, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("%s 응답 본문 읽기 실패: %w", command, err)
	}

	// 오류 응답은 "errorresponse" 등 다른 키로 올 수 있어, 키 이름 대신 유일한 값을 꺼냅니다.
	var envelope map[string]json.RawMessage
	var body json.RawMessage
	parseErr := json.Unmarshal(raw, &envelope)
	if parseErr == nil {
		body = envelope[strings.ToLower(command)+"response"]
		if body == nil && len(envelope) == 1 {
			for _, v := range envelope {
				body = v
			}
		}
	}

	var apiErr struct {
		Code FlexString `json:"errorcode"`
		Text FlexString `json:"errortext"`
	}
	if body != nil {
		_ = json.Unmarshal(body, &apiErr)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 || apiErr.Code != "" {
		return &GAPIError{Command: command, StatusCode: resp.StatusCode, Code: string(apiErr.Code), Text: string(apiErr.Text)}
	}
	if body == nil {
		return fmt.Errorf("%s 응답이 예상한 JSON 형식이 아닙니다 (HTTP %d)", command, resp.StatusCode)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("%s 응답 파싱 실패: %w", command, err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// 비동기 Job
// ---------------------------------------------------------------------------

type gJob struct {
	ID    string     `json:"id"`
	JobID FlexString `json:"jobid"`
}

type gJobResult struct {
	Status FlexString      `json:"jobstatus"` // 0: 진행 중, 1: 성공, 2: 실패
	Result json.RawMessage `json:"jobresult"`
}

// WaitForJob 은 비동기 작업이 끝날 때까지 기다리고, 성공 시 jobresult 를 out 에 담습니다.
func (c *GClient) WaitForJob(ctx context.Context, jobID string, timeout time.Duration, out any) error {
	if jobID == "" {
		return fmt.Errorf("응답에 jobid 가 없어 작업 결과를 확인할 수 없습니다")
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	failures := 0
	for {
		var job gJobResult
		err := c.Call(ctx, "queryAsyncJobResult", map[string]string{"jobid": jobID}, &job)
		if ctx.Err() != nil {
			return fmt.Errorf("작업(jobid=%s) 완료 대기 중단: %w", jobID, ctx.Err())
		}
		if err != nil {
			failures++
			if failures >= gMaxPollErrors {
				return fmt.Errorf("작업(jobid=%s) 상태 조회 실패: %w", jobID, err)
			}
		} else {
			failures = 0
			switch job.Status {
			case "1":
				if out == nil || len(job.Result) == 0 {
					return nil
				}
				if err := json.Unmarshal(job.Result, out); err != nil {
					return fmt.Errorf("작업(jobid=%s) 결과 파싱 실패: %w", jobID, err)
				}
				return nil
			case "2":
				var e struct {
					Code FlexString `json:"errorcode"`
					Text FlexString `json:"errortext"`
				}
				// 실패 사유는 {errorcode, errortext} 객체 또는 문자열로 옵니다.
				if json.Unmarshal(job.Result, &e) != nil {
					_ = json.Unmarshal(job.Result, &e.Text)
				}
				return fmt.Errorf("작업(jobid=%s) 실패: errorcode=%s: %s", jobID, e.Code, e.Text)
			}
		}
		if err := sleepContext(ctx, c.pollInterval); err != nil {
			return fmt.Errorf("작업(jobid=%s) 완료 대기 중단: %w", jobID, err)
		}
	}
}

// ---------------------------------------------------------------------------
// Virtual Machine
// ---------------------------------------------------------------------------

// GNic 은 VM 의 네트워크 인터페이스입니다.
type GNic struct {
	NetworkID string     `json:"networkid"`
	IPAddress string     `json:"ipaddress"`
	IsDefault FlexString `json:"isdefault"`
}

// GServer 는 VM 상세 정보입니다.
type GServer struct {
	ID                string     `json:"id"`
	Name              string     `json:"name"`
	DisplayName       string     `json:"displayname"`
	State             string     `json:"state"`
	ZoneID            string     `json:"zoneid"`
	ZoneName          string     `json:"zonename"`
	ServiceOfferingID string     `json:"serviceofferingid"`
	ServiceOffering   string     `json:"serviceofferingname"`
	TemplateID        string     `json:"templateid"`
	Template          string     `json:"templatename"`
	DiskOfferingID    string     `json:"diskofferingid"`
	CPUs              FlexString `json:"cpunumber"`
	MemoryMB          FlexString `json:"memory"`
	HAEnabled         FlexString `json:"haenable"`
	Tags              GTags      `json:"tags"`
	Created           string     `json:"created"`
	Password          string     `json:"password"`
	Nics              []GNic     `json:"nic"`
}

// PrivateIP 는 기본 NIC 의 IP 를 반환합니다. 기본 NIC 표시가 없으면 첫 NIC 을 씁니다.
func (s *GServer) PrivateIP() string {
	for _, n := range s.Nics {
		if n.IsDefault == "true" {
			return n.IPAddress
		}
	}
	if len(s.Nics) > 0 {
		return s.Nics[0].IPAddress
	}
	return ""
}

type gServerResult struct {
	VM GServer `json:"virtualmachine"`
}

// DeployServer 는 VM 생성을 요청하고 VM ID 와 Job ID 를 반환합니다. (완료를 기다리지 않음)
func (c *GClient) DeployServer(ctx context.Context, params map[string]string) (id, jobID string, err error) {
	var job gJob
	if err := c.Call(ctx, "deployVirtualMachine", params, &job); err != nil {
		return "", "", err
	}
	return job.ID, string(job.JobID), nil
}

// WaitForDeploy 는 VM 생성 작업의 완료를 기다립니다. 최초 비밀번호가 이 결과에 담깁니다.
func (c *GClient) WaitForDeploy(ctx context.Context, jobID string, timeout time.Duration) (*GServer, error) {
	var res gServerResult
	if err := c.WaitForJob(ctx, jobID, timeout, &res); err != nil {
		return nil, err
	}
	return &res.VM, nil
}

// isGNotExist 는 ID 로 조회한 대상이 없다는 오류인지 판단합니다.
func isGNotExist(err error) bool {
	var apiErr *GAPIError
	return errors.As(err, &apiErr) && strings.Contains(apiErr.Text, "entity does not exist")
}

// GetServer 는 VM 을 조회합니다. 없거나 이미 삭제된 VM 이면 nil 을 반환합니다.
func (c *GClient) GetServer(ctx context.Context, id string) (*GServer, error) {
	var res struct {
		VMs []GServer `json:"virtualmachine"`
	}
	err := c.Call(ctx, "listVirtualMachines", map[string]string{"id": id}, &res)
	if err != nil {
		if isGNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	for i := range res.VMs {
		if res.VMs[i].ID != id {
			continue
		}
		switch res.VMs[i].State {
		case "Destroyed", "Expunging", "Expunged":
			return nil, nil
		}
		return &res.VMs[i], nil
	}
	return nil, nil
}

// ListServers 는 VM 목록을 조회합니다. filters 는 zoneid, state 등 API 파라미터입니다.
func (c *GClient) ListServers(ctx context.Context, filters map[string]string) ([]GServer, error) {
	return gListAll(ctx, c, "listVirtualMachines", "virtualmachine", filters, func(s GServer) string { return s.ID })
}

func (c *GClient) serverJob(ctx context.Context, command, id string, timeout time.Duration) error {
	var job gJob
	if err := c.Call(ctx, command, map[string]string{"id": id}, &job); err != nil {
		return err
	}
	return c.WaitForJob(ctx, string(job.JobID), timeout, nil)
}

// StartServer 는 VM 을 시작하고 완료를 기다립니다.
func (c *GClient) StartServer(ctx context.Context, id string, timeout time.Duration) error {
	return c.serverJob(ctx, "startVirtualMachine", id, timeout)
}

// StopServer 는 VM 을 정지하고 완료를 기다립니다.
func (c *GClient) StopServer(ctx context.Context, id string, timeout time.Duration) error {
	return c.serverJob(ctx, "stopVirtualMachine", id, timeout)
}

// DestroyServer 는 VM 을 삭제합니다. API 가 정지된 VM 만 삭제할 수 있어 먼저 정지합니다.
// expunge 가 true 면 완전삭제합니다. 복구할 수 없는 대신 hostname 을 바로 다시 쓸 수 있습니다.
func (c *GClient) DestroyServer(ctx context.Context, id string, expunge bool, timeout time.Duration) error {
	vm, err := c.GetServer(ctx, id)
	if err != nil {
		return err
	}
	if vm == nil {
		return nil
	}
	// 생성에 실패한 VM(Error)은 정지할 수 없으므로 바로 삭제합니다.
	if vm.State != "Stopped" && vm.State != "Error" {
		if err := c.StopServer(ctx, id, timeout); err != nil {
			return fmt.Errorf("삭제 전 VM 정지 실패: %w", err)
		}
	}
	if !expunge {
		return c.serverJob(ctx, "destroyVirtualMachine", id, timeout)
	}

	// expunge 는 kt cloud 가이드에 없는 CloudStack 파라미터입니다.
	var job gJob
	if err := c.Call(ctx, "destroyVirtualMachine", map[string]string{"id": id, "expunge": "true"}, &job); err != nil {
		return fmt.Errorf("완전삭제 요청 실패: %w", err)
	}
	if job.JobID != "" {
		return c.WaitForJob(ctx, string(job.JobID), timeout, nil)
	}
	// 비동기 작업 없이 바로 처리된 경우에는 VM 이 없어졌는지로 확인합니다.
	if vm, err = c.GetServer(ctx, id); err != nil {
		return fmt.Errorf("완전삭제 결과 확인 실패: %w", err)
	}
	if vm != nil {
		return fmt.Errorf("완전삭제를 요청했지만 VM %s 이(가) 남아 있습니다 (상태: %s)", id, vm.State)
	}
	return nil
}

// GServerChange 는 VM 이 정지된 상태에서만 할 수 있는 변경입니다. 빈 값은 변경하지 않습니다.
type GServerChange struct {
	ServiceOfferingID string
	RootVolumeSizeGB  int64
	Windows           bool // RootVolumeSizeGB 를 바꿀 때 필요
	KeepStopped       bool // 변경 후 VM 을 다시 켜지 않음
}

// ChangeServer 는 사양과 루트 볼륨 크기를 변경합니다. 실행 중인 VM 은 한 번만 정지해 모두
// 변경한 뒤 다시 시작합니다. 변경이 실패해도 원래 실행 중이던 VM 은 다시 켭니다.
func (c *GClient) ChangeServer(ctx context.Context, id string, change GServerChange, timeout time.Duration) error {
	vm, err := c.GetServer(ctx, id)
	if err != nil {
		return err
	}
	if vm == nil {
		return fmt.Errorf("VM %s 을(를) 찾을 수 없습니다", id)
	}

	// 할 수 없는 변경 때문에 VM 을 정지하지 않도록 루트 볼륨은 먼저 확인합니다.
	var root *GVolume
	if change.RootVolumeSizeGB != 0 {
		if root, err = c.GetRootVolume(ctx, id); err != nil {
			return err
		}
		switch size := root.SizeGB(); {
		case size == change.RootVolumeSizeGB:
			root = nil
		case size > change.RootVolumeSizeGB:
			return fmt.Errorf("루트 볼륨은 줄일 수 없습니다 (현재 %dGB, 요청 %dGB)", size, change.RootVolumeSizeGB)
		}
	}
	if change.ServiceOfferingID == vm.ServiceOfferingID {
		change.ServiceOfferingID = ""
	}
	if root == nil && change.ServiceOfferingID == "" {
		return nil
	}

	wasStopped := vm.State == "Stopped"
	if !wasStopped {
		if err := c.StopServer(ctx, id, timeout); err != nil {
			return fmt.Errorf("변경 전 VM 정지 실패: %w", err)
		}
	}
	changeErr := c.changeStoppedServer(ctx, id, change, root, timeout)
	if !wasStopped && !(change.KeepStopped && changeErr == nil) {
		if err := c.StartServer(ctx, id, timeout); err != nil {
			return errors.Join(changeErr, fmt.Errorf("변경 후 VM 시작 실패 (VM 이 정지 상태일 수 있습니다): %w", err))
		}
	}
	return changeErr
}

func (c *GClient) changeStoppedServer(ctx context.Context, id string, change GServerChange, root *GVolume, timeout time.Duration) error {
	if change.ServiceOfferingID != "" {
		if err := c.Call(ctx, "changeServiceForVirtualMachine",
			map[string]string{"id": id, "serviceofferingid": change.ServiceOfferingID}, nil); err != nil {
			return fmt.Errorf("사양 변경 실패: %w", err)
		}
	}
	if root != nil {
		isLinux := "Y"
		if change.Windows {
			isLinux = "N"
		}
		var job gJob
		if err := c.Call(ctx, "resizeVolume", map[string]string{
			"id": root.ID, "vmid": id, "size": strconv.FormatInt(change.RootVolumeSizeGB, 10), "isLinux": isLinux,
		}, &job); err != nil {
			return fmt.Errorf("루트 볼륨 크기 변경 실패: %w", err)
		}
		if err := c.WaitForJob(ctx, string(job.JobID), timeout, nil); err != nil {
			return fmt.Errorf("루트 볼륨 크기 변경 실패: %w", err)
		}
	}
	return nil
}

// UpdateServerHA 는 VM 의 HA(고가용성) 기능을 켜거나 끕니다.
func (c *GClient) UpdateServerHA(ctx context.Context, id string, enabled bool) error {
	return c.Call(ctx, "updateVirtualMachine",
		map[string]string{"id": id, "haenable": strconv.FormatBool(enabled)}, nil)
}

// UpdateServerDisplayName 은 VM 표시 이름을 변경합니다.
func (c *GClient) UpdateServerDisplayName(ctx context.Context, id, displayName string) error {
	return c.Call(ctx, "updateVirtualMachine", map[string]string{"id": id, "displayname": displayName}, nil)
}

// GetServerUsagePlan 은 VM 의 요금제를 조회합니다. 정보가 없으면 빈 문자열입니다.
func (c *GClient) GetServerUsagePlan(ctx context.Context, id string) (string, error) {
	var res struct {
		Lists []struct {
			ID   string `json:"id"`
			Plan string `json:"usageplantype"`
		} `json:"lists"`
	}
	if err := c.Call(ctx, "listVirtualMachineForCharge", map[string]string{"id": id}, &res); err != nil {
		return "", err
	}
	for _, l := range res.Lists {
		if l.ID == id {
			return l.Plan, nil
		}
	}
	return "", nil
}

// UpdateServerUsagePlan 은 VM 의 요금제를 변경합니다. (hourly / monthly)
func (c *GClient) UpdateServerUsagePlan(ctx context.Context, id, plan string) error {
	var res struct {
		Success FlexString `json:"success"`
		Text    FlexString `json:"text"`
	}
	if err := c.Call(ctx, "updateVirtualMachineForCharge",
		map[string]string{"id": id, "usageplantype": plan}, &res); err != nil {
		return err
	}
	if res.Success != "true" {
		return fmt.Errorf("요금제 변경이 거부되었습니다: %s", res.Text)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Platform (Zone / 상품 / Account)
// ---------------------------------------------------------------------------

// GZone 은 Zone 정보입니다.
type GZone struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	NetworkType     string `json:"networktype"`
	AllocationState string `json:"allocationstate"`
}

// ListZones 는 Zone 목록을 조회합니다.
func (c *GClient) ListZones(ctx context.Context) ([]GZone, error) {
	var res struct {
		Zones []GZone `json:"zone"`
	}
	err := c.Call(ctx, "listZones", map[string]string{"available": "true"}, &res)
	return res.Zones, err
}

// GProductType 은 VM 상품(사양 + OS + 디스크 조합) 정보입니다.
type GProductType struct {
	ProductCode         string `json:"productid"`
	Product             string `json:"product"`
	State               string `json:"productstate"`
	ServiceOfferingID   string `json:"serviceofferingid"`
	ServiceOfferingDesc string `json:"serviceofferingdesc"`
	TemplateID          string `json:"templateid"`
	TemplateDesc        string `json:"templatedesc"`
	DiskOfferingID      string `json:"diskofferingid"`
	DiskOfferingDesc    string `json:"diskofferingdesc"`
	ZoneID              string `json:"zoneid"`
	ZoneDesc            string `json:"zonedesc"`
}

// ListProductTypes 는 VM 상품 목록을 조회합니다. zoneID 가 비어 있으면 API 가 KOR-Seoul M 상품만 돌려줍니다.
func (c *GClient) ListProductTypes(ctx context.Context, zoneID string) ([]GProductType, error) {
	var res struct {
		Products []GProductType `json:"producttypes"`
	}
	err := c.Call(ctx, "listAvailableProductTypes", map[string]string{"zoneid": zoneID}, &res)
	return res.Products, err
}

// GAccount 는 계정 정보입니다. 실제 응답에는 사용자별 apikey 도 들어 있지만
// state 에 남지 않도록 일부러 매핑하지 않습니다.
type GAccount struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	AccountType     FlexString `json:"accounttype"`
	DomainID        string     `json:"domainid"`
	Domain          string     `json:"domain"`
	State           string     `json:"state"`
	VMLimit         FlexString `json:"vmlimit"`
	VMTotal         FlexString `json:"vmtotal"`
	VMAvailable     FlexString `json:"vmavailable"`
	VolumeLimit     FlexString `json:"volumelimit"`
	VolumeTotal     FlexString `json:"volumetotal"`
	VolumeAvailable FlexString `json:"volumeavailable"`
	IPLimit         FlexString `json:"iplimit"`
	IPTotal         FlexString `json:"iptotal"`
	IPAvailable     FlexString `json:"ipavailable"`
}

// ListAccounts 는 계정 목록을 조회합니다.
func (c *GClient) ListAccounts(ctx context.Context, name string) ([]GAccount, error) {
	var res struct {
		Accounts []GAccount `json:"account"`
	}
	err := c.Call(ctx, "listAccounts", map[string]string{"name": name}, &res)
	return res.Accounts, err
}
