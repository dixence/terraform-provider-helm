// Copyright IBM Corp. 2017, 2026
// SPDX-License-Identifier: MPL-2.0

package helm

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestValuesUnknown(t *testing.T) {
	ctx := context.Background()
	known, unknown := types.StringValue("a"), types.StringUnknown()
	list := func(elements ...attr.Value) types.List {
		return types.ListValueMust(types.StringType, elements)
	}
	setListType := types.ObjectType{AttrTypes: map[string]attr.Type{
		"name":  types.StringType,
		"value": types.ListType{ElemType: types.StringType},
	}}
	setList := func(value types.List) types.List {
		one := set_listResourceModel{Name: types.StringValue("items"), Value: value}
		found, diags := types.ListValueFrom(ctx, setListType, []set_listResourceModel{one})
		if diags.HasError() {
			t.Fatal(diags)
		}
		return found
	}

	plan := func(change func(*HelmReleaseModel)) HelmReleaseModel {
		setType := types.ObjectType{AttrTypes: map[string]attr.Type{
			"name": types.StringType, "type": types.StringType, "value": types.StringType,
		}}
		made := HelmReleaseModel{
			Values:       types.ListNull(types.StringType),
			Set:          types.ListNull(setType),
			SetSensitive: types.ListNull(setType),
			SetList:      types.ListNull(setListType),
		}
		change(&made)
		return made
	}
	values := func(value types.List) HelmReleaseModel {
		return plan(func(made *HelmReleaseModel) { made.Values = value })
	}
	items := func(value types.List) HelmReleaseModel {
		return plan(func(made *HelmReleaseModel) { made.SetList = setList(value) })
	}

	for name, test := range map[string]struct {
		plan HelmReleaseModel
		want bool
	}{
		"nothing set":                    {plan(func(*HelmReleaseModel) {}), false},
		"known values":                   {values(list(known)), false},
		"unknown values":                 {values(types.ListUnknown(types.StringType)), true},
		"one unknown document of values": {values(list(known, unknown)), true},
		"known set_list":                 {items(list(known)), false},
		"unknown set_list value":         {items(types.ListUnknown(types.StringType)), true},
		"one unknown item of set_list":   {items(list(known, unknown)), true},
	} {
		t.Run(name, func(t *testing.T) {
			if got := valuesUnknown(test.plan); got != test.want {
				t.Fatalf("valuesUnknown is %v, want %v", got, test.want)
			}
		})
	}
}
