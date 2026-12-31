package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// API 가 값을 알려주지 않아 state 가 비어 있는 Optional+Computed 항목은, 사용자가 적지 않았다면
// 다른 항목을 바꿀 때 재생성(기존 VM/볼륨 삭제)을 일으키면 안 됩니다.
func TestGUnsetComputedAttributesDoNotForceReplace(t *testing.T) {
	ctx := context.Background()
	for name, r := range map[string]resource.Resource{
		"server": NewGServerResource(), "volume": NewGVolumeResource(), "attachment": NewGVolumeAttachmentResource(),
	} {
		var sr resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &sr)

		// 모든 값이 null 인, 이미 존재하는 리소스
		objType := sr.Schema.Type().TerraformType(ctx).(tftypes.Object)
		vals := map[string]tftypes.Value{}
		for k, ty := range objType.AttributeTypes {
			vals[k] = tftypes.NewValue(ty, nil)
		}
		raw := tftypes.NewValue(objType, vals)
		state, plan := tfsdk.State{Raw: raw, Schema: sr.Schema}, tfsdk.Plan{Raw: raw, Schema: sr.Schema}

		checked := 0
		for attr, a := range sr.Schema.Attributes {
			if !a.IsComputed() {
				continue
			}
			switch a := a.(type) {
			case schema.StringAttribute:
				for _, m := range a.PlanModifiers {
					resp := planmodifier.StringResponse{PlanValue: types.StringUnknown()}
					m.PlanModifyString(ctx, planmodifier.StringRequest{State: state, Plan: plan,
						StateValue: types.StringNull(), ConfigValue: types.StringNull(), PlanValue: types.StringUnknown()}, &resp)
					checked++
					if resp.RequiresReplace {
						t.Errorf("%s.%s: 지정하지 않았는데 재생성됩니다", name, attr)
					}
				}
			case schema.Int64Attribute:
				for _, m := range a.PlanModifiers {
					resp := planmodifier.Int64Response{PlanValue: types.Int64Unknown()}
					m.PlanModifyInt64(ctx, planmodifier.Int64Request{State: state, Plan: plan,
						StateValue: types.Int64Null(), ConfigValue: types.Int64Null(), PlanValue: types.Int64Unknown()}, &resp)
					checked++
					if resp.RequiresReplace {
						t.Errorf("%s.%s: 지정하지 않았는데 재생성됩니다", name, attr)
					}
				}
			}
		}
		if checked == 0 {
			t.Errorf("%s: 검사한 항목이 없습니다", name)
		}
	}
}
