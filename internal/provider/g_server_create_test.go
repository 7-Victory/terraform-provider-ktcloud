package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/7-Victory/terraform-provider-ktcloud/internal/client"
)

// 최초 비밀번호는 생성 작업 결과에만 있고 VM 조회 응답에는 없습니다. 생성 후 태그 등을
// 적용하면서 VM 을 다시 조회해도 비밀번호가 state 에 남아야 합니다.
func TestGServerCreateKeepsPassword(t *testing.T) {
	const vm = `"id":"vm1","state":"Running","serviceofferingid":"so1"`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(map[string]string{
			"deployVirtualMachine": `{"deployvirtualmachineresponse":{"id":"vm1","jobid":"j"}}`,
			"queryAsyncJobResult":  `{"queryasyncjobresultresponse":{"jobstatus":1,"jobresult":{"virtualmachine":{` + vm + `,"password":"first-pw"}}}}`,
			"createTags":           `{"createtagsresponse":{"jobid":"j"}}`,
			"listVirtualMachines":  `{"listvirtualmachinesresponse":{"virtualmachine":[{` + vm + `}]}}`,
		}[r.URL.Query().Get("command")]))
	}))
	defer srv.Close()
	c, err := client.NewG(client.GConfig{APIBase: srv.URL, Zone: "kor-seoul-m2", APIKey: "k", SecretKey: "s"})
	if err != nil {
		t.Fatal(err)
	}

	ctx, r := context.Background(), &gServerResource{client: c}
	var sr resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &sr)
	objType := sr.Schema.Type().TerraformType(ctx).(tftypes.Object)
	vals := map[string]tftypes.Value{}
	for k, ty := range objType.AttributeTypes {
		vals[k] = tftypes.NewValue(ty, nil)
		if sr.Schema.Attributes[k].IsComputed() {
			vals[k] = tftypes.NewValue(ty, tftypes.UnknownValue)
		}
	}
	vals["zone_id"] = tftypes.NewValue(tftypes.String, "z1")
	vals["product_code"] = tftypes.NewValue(tftypes.String, "std_x_1x1_rootonly")
	vals["tags"] = tftypes.NewValue(objType.AttributeTypes["tags"], map[string]tftypes.Value{
		"env": tftypes.NewValue(tftypes.String, "dev"),
	})

	resp := resource.CreateResponse{State: tfsdk.State{Raw: tftypes.NewValue(objType, nil), Schema: sr.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Raw: tftypes.NewValue(objType, vals), Schema: sr.Schema}}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	var got gServerModel
	if d := resp.State.Get(ctx, &got); d.HasError() {
		t.Fatal(d)
	}
	if got.Password.ValueString() != "first-pw" {
		t.Errorf("password = %v", got.Password)
	}
	if !resp.State.Raw.IsFullyKnown() {
		t.Error("state 에 unknown 값이 남았습니다")
	}
}
