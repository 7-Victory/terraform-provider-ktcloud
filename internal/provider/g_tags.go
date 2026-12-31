package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func gTagsAttribute() schema.MapAttribute {
	return schema.MapAttribute{
		Optional:    true,
		ElementType: types.StringType,
		MarkdownDescription: "태그. 지정하면 이 목록에 없는 기존 태그는 삭제됩니다. " +
			"생략하면 태그를 관리하지 않습니다. 재생성 없이 변경됩니다.",
	}
}

// tagMap 은 태그 속성을 map 으로 바꿉니다. null 이면 nil 입니다.
func tagMap(ctx context.Context, m types.Map, diags *diag.Diagnostics) map[string]string {
	if m.IsNull() || m.IsUnknown() {
		return nil
	}
	out := map[string]string{}
	diags.Append(m.ElementsAs(ctx, &out, false)...)
	return out
}

func tagValue(tags map[string]string) types.Map {
	elems := map[string]types.String{}
	for k, v := range tags {
		elems[k] = types.StringValue(v)
	}
	m, _ := types.MapValueFrom(context.Background(), types.StringType, elems)
	return m
}

// validateTags 는 API 로 보낼 수 없는 빈 key / value 를 막습니다.
func validateTags(tags types.Map, diags *diag.Diagnostics) {
	for k, v := range tags.Elements() {
		s, ok := v.(types.String)
		if !ok || s.IsUnknown() {
			continue
		}
		if k == "" || s.ValueString() == "" {
			diags.AddAttributeError(path.Root("tags"), "잘못된 태그", "태그의 key 와 value 는 비워 둘 수 없습니다.")
		}
	}
}
