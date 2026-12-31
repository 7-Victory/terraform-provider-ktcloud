package client

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

// 태그를 붙일 수 있는 자원 종류입니다. (createTags 의 resourcetype)
const (
	GTagServer = "userVm"
	GTagVolume = "Volume"
)

// GTags 는 조회 응답의 tags 배열([{key, value}])을 map 으로 바꾼 것입니다.
type GTags map[string]string

// UnmarshalJSON 은 json.Unmarshaler 구현입니다. 태그 형식이 예상과 달라도 VM/볼륨 조회
// 전체가 실패하지 않도록, 해석할 수 없는 값은 태그 없음으로 처리합니다.
func (t *GTags) UnmarshalJSON(data []byte) error {
	*t = GTags{}
	var list []struct {
		Key   string     `json:"key"`
		Value FlexString `json:"value"`
	}
	if json.Unmarshal(data, &list) != nil {
		return nil
	}
	for _, tag := range list {
		(*t)[tag.Key] = string(tag.Value)
	}
	return nil
}

// SetTags 는 자원의 태그를 current 에서 want 로 바꿉니다. 이미 있는 key 는 다시 만들 수
// 없으므로, 값이 바뀐 태그는 지운 뒤 새로 만듭니다.
func (c *GClient) SetTags(ctx context.Context, resourceType, id string, current, want map[string]string, timeout time.Duration) error {
	remove, add := map[string]string{}, map[string]string{}
	for k, v := range current {
		if w, ok := want[k]; !ok || w != v {
			remove[k] = v
		}
	}
	for k, v := range want {
		if cur, ok := current[k]; !ok || cur != v {
			add[k] = v
		}
	}
	if err := c.tagJob(ctx, "deleteTags", resourceType, id, remove, timeout); err != nil {
		return fmt.Errorf("태그 삭제 실패: %w", err)
	}
	if err := c.tagJob(ctx, "createTags", resourceType, id, add, timeout); err != nil {
		return fmt.Errorf("태그 생성 실패: %w", err)
	}
	return nil
}

func (c *GClient) tagJob(ctx context.Context, command, resourceType, id string, tags map[string]string, timeout time.Duration) error {
	// deleteTags 는 태그를 지정하지 않으면 전부 지우므로 빈 목록으로는 절대 호출하지 않습니다.
	if len(tags) == 0 {
		return nil
	}
	keys := make([]string, 0, len(tags))
	for k := range tags {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	params := map[string]string{"resourceids": id, "resourcetype": resourceType}
	for i, k := range keys {
		params[fmt.Sprintf("tags[%d].key", i)] = k
		params[fmt.Sprintf("tags[%d].value", i)] = tags[k]
	}
	var job gJob
	if err := c.Call(ctx, command, params, &job); err != nil {
		return err
	}
	return c.WaitForJob(ctx, string(job.JobID), timeout, nil)
}
