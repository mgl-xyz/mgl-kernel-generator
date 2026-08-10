package gen

import (
	"testing"

	"github.com/mgl-ee/mgl-kernel-generator/internal/config"
	"github.com/mgl-ee/mgl-kernel-generator/internal/model"
)

func TestGetBusinessName(t *testing.T) {
	config.GenAutoRemovePre = true
	config.GenTablePrefix = "sys_"
	t.Cleanup(func() {
		config.GenAutoRemovePre = false
		config.GenTablePrefix = "sys_"
	})

	cases := []struct {
		table, module, want string
	}{
		{"sys_user", "system", "user"},
		{"sys_system_user", "system", "user"},
		{"system_user", "system", "user"},
		{"sys_order_item", "system", "orderItem"},
		{"sys_system_config", "system", "config"},
		{"sys_user_v2", "v2", "user"},
		{"sys_v2_user", "v2", "user"},
		{"sys_v2_user_v2", "v2", "user"},
		{"sys_config_v2", "v2", "config"},
		{"msg_notify_receiver", "notify", "msgReceiver"},
	}
	for _, c := range cases {
		got := GetBusinessName(c.table, c.module)
		if got != c.want {
			t.Errorf("GetBusinessName(%q, %q) = %q, want %q", c.table, c.module, got, c.want)
		}
	}
}

func TestStripModuleDupParts(t *testing.T) {
	got := stripModuleDupParts([]string{"v2", "user", "v2"}, "v2")
	if len(got) != 1 || got[0] != "user" {
		t.Fatalf("strip both ends: %#v", got)
	}
	got = stripModuleDupParts([]string{"msg", "notify", "receiver"}, "notify")
	if len(got) != 2 || got[0] != "msg" || got[1] != "receiver" {
		t.Fatalf("strip middle: %#v", got)
	}
}

func TestMergeJavaPackageWithBusiness(t *testing.T) {
	if got := MergeJavaPackageWithBusiness("pub.mgl", "v2", "vehicleCars"); got != "pub.mgl.v2.vehicle" {
		t.Fatalf("got %q, want pub.mgl.v2.vehicle", got)
	}
	if got := MergeJavaPackageWithBusiness("pub.mgl", "v2", "vehicleCarsV2"); got != "pub.mgl.v2.vehicle" {
		t.Fatalf("got %q, want pub.mgl.v2.vehicle", got)
	}
	if got := MergeJavaPackageWithBusiness("pub.mgl.system", "system", "user"); got != "pub.mgl.system.user" {
		t.Fatalf("got %q, want pub.mgl.system.user", got)
	}
}

func TestMergeJavaPackageName(t *testing.T) {
	if got := MergeJavaPackageName("pub.mgl.system", "system"); got != "pub.mgl.system" {
		t.Fatalf("dedupe suffix: got %q", got)
	}
	if got := MergeJavaPackageName("pub.mgl", "system"); got != "pub.mgl.system" {
		t.Fatalf("append module: got %q", got)
	}
	if got := MergeJavaPackageName("pub.mgl.V2", "V2"); got != "pub.mgl.v2" {
		t.Fatalf("lowercase package: got %q", got)
	}
}

func TestBusinessNameToAPIPath(t *testing.T) {
	cases := []struct {
		business, module, want string
	}{
		{"vehicleCars", "v2", "vehicle/cars"},
		{"vehicleCarsV2", "v2", "vehicle/cars"},
		{"VehicleCarsV2", "v2", "vehicle/cars"},
		{"user", "system", "user"},
		{"msgNotifyReceiver", "notify", "msg/receiver"},
	}
	for _, c := range cases {
		got := BusinessNameToAPIPath(c.business, c.module)
		if got != c.want {
			t.Errorf("BusinessNameToAPIPath(%q, %q) = %q, want %q", c.business, c.module, got, c.want)
		}
	}
}

func TestFrontendRelDir(t *testing.T) {
	cases := []struct {
		module, business, want string
	}{
		{"v2", "vehicleCars", "v2/vehicle/vehicleCars"},
		{"system", "user", "system/user"},
		{"vehicle", "vehicleCars", "vehicle/vehicleCars"},
	}
	for _, c := range cases {
		if got := FrontendRelDir(c.module, c.business); got != c.want {
			t.Errorf("FrontendRelDir(%q, %q) = %q, want %q", c.module, c.business, got, c.want)
		}
	}
}

func TestColumnNameToJavaField(t *testing.T) {
	cases := []struct{ col, want string }{
		{"brand", "brand"},
		{"day_price", "dayPrice"},
		{"creator_id", "creatorId"},
		{"user_name", "userName"},
	}
	for _, c := range cases {
		if got := ColumnNameToJavaField(c.col); got != c.want {
			t.Errorf("ColumnNameToJavaField(%q) = %q, want %q", c.col, got, c.want)
		}
	}
}

func TestResolveModuleName(t *testing.T) {
	tbl := &model.GenTable{
		TableName:   "v2_vehicle_cars",
		ClassName:   "VehicleCarsV2",
		PackageName: "pub.mgl.v2",
		ModuleName:  "VehicleCarsV2",
	}
	if got := ResolveModuleName(tbl); got != "v2" {
		t.Fatalf("ResolveModuleName = %q, want v2", got)
	}
}
