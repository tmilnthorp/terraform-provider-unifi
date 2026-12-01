package network

import (
	"context"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
)

// fakeWLANClient is a minimal unifi.Client for driving resourceWLANUpdate. It embeds the
// unifi.Client interface so every method it does not override panics if unexpectedly called.
type fakeWLANClient struct {
	unifi.Client

	getResp *unifi.WLAN
	getErr  error

	// updateReq is the request body handed to UpdateWLAN.
	updateReq *unifi.WLAN
}

// GetWLAN returns a copy, like the real client returns a freshly decoded object, so a caller that
// mutates its result (Update overlays onto it) cannot alter later reads.
func (f *fakeWLANClient) GetWLAN(_ context.Context, _ string, _ string) (*unifi.WLAN, error) {
	if f.getResp == nil {
		return nil, f.getErr
	}
	cp := *f.getResp
	return &cp, f.getErr
}

// UpdateWLAN records the request body and echoes it back as the controller's response.
func (f *fakeWLANClient) UpdateWLAN(_ context.Context, _ string, w *unifi.WLAN) (*unifi.WLAN, error) {
	f.updateReq = w
	cp := *w
	return &cp, nil
}

func newFakeWLANMeta(fake *fakeWLANClient) *base.Client {
	return &base.Client{Client: fake, Site: "default", Version: base.AsVersion("9.0.0")}
}

func newWLANUpdateData(t *testing.T) *schema.ResourceData {
	t.Helper()
	d := ResourceWLAN().TestResourceData()
	d.SetId("wlan1")
	require.NoError(t, d.Set("site", "default"))
	require.NoError(t, d.Set("name", "ssid-renamed"))
	require.NoError(t, d.Set("user_group_id", "ug1"))
	require.NoError(t, d.Set("security", "wpapsk"))
	require.NoError(t, d.Set("passphrase", "12345678"))
	require.NoError(t, d.Set("pmf_mode", "disabled"))
	return d
}

// TestResourceWLANUpdate_PreservesUnmodeledFields guards the read-modify-write in Update: settings
// the schema does not model must keep their live values instead of being reset to the zero value
// by the controller's full-replacement PUT.
func TestResourceWLANUpdate_PreservesUnmodeledFields(t *testing.T) {
	live := &unifi.WLAN{
		ID:          "wlan1",
		Name:        "ssid",
		Security:    "wpapsk",
		XPassphrase: "12345678",
		Enabled:     true,

		// Unmodeled by the schema.
		IappEnabled:                 true,
		RrmEnabled:                  true,
		MloEnabled:                  true,
		EnhancedIot:                 true,
		OptimizeIotWifiConnectivity: true,
		WPA3FastRoaming:             true,
		SaeAntiClogging:             5,
		SaeSync:                     5,
		XIappKey:                    "0123456789abcdef0123456789abcdef",
		VLANEnabled:                 true,
		VLAN:                        42,
	}
	fake := &fakeWLANClient{getResp: live}

	d := newWLANUpdateData(t)
	diags := resourceWLANUpdate(context.Background(), d, newFakeWLANMeta(fake))
	require.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)

	req := fake.updateReq
	require.NotNil(t, req, "Update must call UpdateWLAN")
	assert.Equal(t, "wlan1", req.ID)
	assert.Equal(t, "default", req.SiteID)
	assert.Equal(t, "ssid-renamed", req.Name, "managed field must carry the configured value")
	assert.Equal(t, "12345678", req.XPassphrase, "passphrase must carry the configured value")
	assert.True(t, req.IappEnabled, "iapp_enabled must be preserved")
	assert.True(t, req.RrmEnabled, "rrm_enabled must be preserved")
	assert.True(t, req.MloEnabled, "mlo_enabled must be preserved")
	assert.True(t, req.EnhancedIot, "enhanced_iot must be preserved")
	assert.True(t, req.OptimizeIotWifiConnectivity, "optimize_iot_wifi_connectivity must be preserved")
	assert.True(t, req.WPA3FastRoaming, "wpa3_fast_roaming must be preserved")
	assert.Equal(t, 5, req.SaeAntiClogging, "sae_anti_clogging must be preserved")
	assert.Equal(t, 5, req.SaeSync, "sae_sync must be preserved")
	assert.Equal(t, "0123456789abcdef0123456789abcdef", req.XIappKey, "x_iapp_key must be preserved")
	assert.True(t, req.VLANEnabled, "vlan_enabled must be preserved")
	assert.Equal(t, 42, req.VLAN, "vlan must be preserved")

	assert.Equal(t, "12345678", d.Get("passphrase"), "passphrase must round-trip into state")
}

// TestResourceWLANUpdate_DeletedOutOfBand checks a WLAN deleted outside Terraform is dropped from
// state, not PUT, when Update cannot read it.
func TestResourceWLANUpdate_DeletedOutOfBand(t *testing.T) {
	fake := &fakeWLANClient{getErr: unifi.ErrNotFound}

	d := newWLANUpdateData(t)
	diags := resourceWLANUpdate(context.Background(), d, newFakeWLANMeta(fake))

	require.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)
	assert.Nil(t, fake.updateReq, "a deleted WLAN must not be PUT")
	assert.Empty(t, d.Id(), "a deleted WLAN must be removed from state")
}

// TestResourceWLANUpdate_ReadError surfaces a failed read instead of PUTting a partial object.
func TestResourceWLANUpdate_ReadError(t *testing.T) {
	fake := &fakeWLANClient{getErr: assert.AnError}

	d := newWLANUpdateData(t)
	diags := resourceWLANUpdate(context.Background(), d, newFakeWLANMeta(fake))

	assert.True(t, diags.HasError(), "a failed read must fail the update")
	assert.Nil(t, fake.updateReq, "nothing may be PUT after a failed read")
}

// wlanControllerManagedKeys are the Optional+Computed settings whose value the controller keeps
// when they are unset.
var wlanControllerManagedKeys = []string{
	"roaming_assistant_5g_enabled", "roaming_assistant_5g_rssi",
	"roaming_assistant_6g_enabled", "roaming_assistant_6g_rssi",
	"dtim_mode", "dtim_2g", "dtim_5g", "dtim_6g",
	"group_rekey", "wpa3_fast_roaming", "mlo_enabled",
	"optimize_iot_wifi_connectivity", "enhanced_iot",
	"iapp_enabled", "rrm_enabled", "sae_anti_clogging", "sae_sync",
}

// liveTunedWLAN is a controller WLAN whose controller-managed settings all differ from both the
// zero value and the create defaults, so a test can tell "kept" from "reset".
func liveTunedWLAN() *unifi.WLAN {
	return &unifi.WLAN{
		ID:          "wlan1",
		Name:        "ssid",
		UserGroupID: "ug1",
		Security:    "wpapsk",
		XPassphrase: "12345678",
		PMFMode:     "disabled",

		RoamingAssistantNaEnabled:   true,
		RoamingAssistantNaRssi:      -75,
		RoamingAssistant6EEnabled:   true,
		RoamingAssistant6ERssi:      -78,
		DTIMMode:                    "custom",
		DTIMNg:                      1,
		DTIMNa:                      3,
		DTIM6E:                      5,
		GroupRekey:                  7200,
		WPA3FastRoaming:             true,
		MloEnabled:                  true,
		OptimizeIotWifiConnectivity: true,
		EnhancedIot:                 true,
		IappEnabled:                 true,
		RrmEnabled:                  true,
		SaeAntiClogging:             5,
		SaeSync:                     5,
	}
}

func TestResourceWLAN_controllerManagedOptionalComputed(t *testing.T) {
	s := ResourceWLAN().Schema
	for _, key := range wlanControllerManagedKeys {
		require.Contains(t, s, key)
		assert.True(t, s[key].Optional, "%s must be Optional", key)
		assert.True(t, s[key].Computed, "%s must be Computed so an unset attribute keeps the controller's value", key)
	}
}

// TestResourceWLANRead_mapsControllerManaged checks every controller-managed struct field lands in
// its attribute.
func TestResourceWLANRead_mapsControllerManaged(t *testing.T) {
	d := ResourceWLAN().TestResourceData()
	require.False(t, resourceWLANSetResourceData(liveTunedWLAN(), d, "default").HasError())

	want := map[string]any{
		"roaming_assistant_5g_enabled":   true,
		"roaming_assistant_5g_rssi":      -75,
		"roaming_assistant_6g_enabled":   true,
		"roaming_assistant_6g_rssi":      -78,
		"dtim_mode":                      "custom",
		"dtim_2g":                        1,
		"dtim_5g":                        3,
		"dtim_6g":                        5,
		"group_rekey":                    7200,
		"wpa3_fast_roaming":              true,
		"mlo_enabled":                    true,
		"optimize_iot_wifi_connectivity": true,
		"enhanced_iot":                   true,
		"iapp_enabled":                   true,
		"rrm_enabled":                    true,
		"sae_anti_clogging":              5,
		"sae_sync":                       5,
	}
	require.Len(t, want, len(wlanControllerManagedKeys))
	for key, v := range want {
		assert.Equal(t, v, d.Get(key), key)
	}
}

// wlanUpdateConfig is a config for liveTunedWLAN that renames it and sets none of the
// controller-managed settings.
func wlanUpdateConfig() map[string]any {
	return map[string]any{
		"name":          "ssid-renamed",
		"user_group_id": "ug1",
		"security":      "wpapsk",
		"passphrase":    "12345678",
		"pmf_mode":      "disabled",
	}
}

// newWLANPlannedUpdate returns the ResourceData Update receives when config is planned against the
// state Read produced from live.
func newWLANPlannedUpdate(t *testing.T, live *unifi.WLAN, config map[string]any) *schema.ResourceData {
	t.Helper()
	r := ResourceWLAN()
	read := r.TestResourceData()
	read.SetId(live.ID)
	require.False(t, resourceWLANSetResourceData(live, read, "default").HasError())
	state := read.State()

	diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
	require.NoError(t, err)
	d, err := schema.InternalMap(r.Schema).Data(state, diff)
	require.NoError(t, err)
	return d
}

// TestResourceWLANUpdate_unsetControllerManagedKeepsLive checks an update that does not configure
// the controller-managed settings PUTs their live values, including group_rekey and dtim_mode,
// which Update used to force to 3600 and default.
func TestResourceWLANUpdate_unsetControllerManagedKeepsLive(t *testing.T) {
	fake := &fakeWLANClient{getResp: liveTunedWLAN()}

	d := newWLANPlannedUpdate(t, liveTunedWLAN(), wlanUpdateConfig())
	require.False(t, resourceWLANUpdate(context.Background(), d, newFakeWLANMeta(fake)).HasError())

	req := fake.updateReq
	require.NotNil(t, req)
	assert.Equal(t, "ssid-renamed", req.Name)
	live := liveTunedWLAN()
	assert.Equal(t, live.RoamingAssistantNaEnabled, req.RoamingAssistantNaEnabled)
	assert.Equal(t, live.RoamingAssistantNaRssi, req.RoamingAssistantNaRssi)
	assert.Equal(t, live.RoamingAssistant6EEnabled, req.RoamingAssistant6EEnabled)
	assert.Equal(t, live.RoamingAssistant6ERssi, req.RoamingAssistant6ERssi)
	assert.Equal(t, live.DTIMMode, req.DTIMMode)
	assert.Equal(t, live.DTIMNg, req.DTIMNg)
	assert.Equal(t, live.DTIMNa, req.DTIMNa)
	assert.Equal(t, live.DTIM6E, req.DTIM6E)
	assert.Equal(t, live.GroupRekey, req.GroupRekey)
	assert.Equal(t, live.WPA3FastRoaming, req.WPA3FastRoaming)
	assert.Equal(t, live.MloEnabled, req.MloEnabled)
	assert.Equal(t, live.OptimizeIotWifiConnectivity, req.OptimizeIotWifiConnectivity)
	assert.Equal(t, live.EnhancedIot, req.EnhancedIot)
	assert.Equal(t, live.IappEnabled, req.IappEnabled)
	assert.Equal(t, live.RrmEnabled, req.RrmEnabled)
	assert.Equal(t, live.SaeAntiClogging, req.SaeAntiClogging)
	assert.Equal(t, live.SaeSync, req.SaeSync)
}

// TestResourceWLANUpdate_configuredControllerManagedOverridesLive checks a changed setting reaches
// the PUT, including a bool switched off, while an unchanged one keeps its live value.
func TestResourceWLANUpdate_configuredControllerManagedOverridesLive(t *testing.T) {
	fake := &fakeWLANClient{getResp: liveTunedWLAN()}

	config := wlanUpdateConfig()
	config["roaming_assistant_5g_rssi"] = -70
	config["roaming_assistant_6g_enabled"] = false
	config["dtim_mode"] = "default"
	config["group_rekey"] = 600
	config["mlo_enabled"] = false
	config["iapp_enabled"] = true // equal to live: no change
	d := newWLANPlannedUpdate(t, liveTunedWLAN(), config)
	require.False(t, resourceWLANUpdate(context.Background(), d, newFakeWLANMeta(fake)).HasError())

	req := fake.updateReq
	require.NotNil(t, req)
	assert.Equal(t, -70, req.RoamingAssistantNaRssi)
	assert.False(t, req.RoamingAssistant6EEnabled)
	assert.Equal(t, "default", req.DTIMMode)
	assert.Equal(t, 600, req.GroupRekey)
	assert.False(t, req.MloEnabled)
	assert.True(t, req.IappEnabled)
	assert.Equal(t, -78, req.RoamingAssistant6ERssi, "an unconfigured setting keeps its live value")
	assert.True(t, req.RoamingAssistantNaEnabled, "an unconfigured setting keeps its live value")
}

// TestResourceWLANCreate_controllerManagedDefaults checks a new WLAN keeps the long-standing
// group_rekey/dtim_mode defaults unless configured.
func TestResourceWLANCreate_controllerManagedDefaults(t *testing.T) {
	meta := newFakeWLANMeta(&fakeWLANClient{})
	base := map[string]any{
		"name":          "ssid",
		"user_group_id": "ug1",
		"security":      "wpapsk",
		"passphrase":    "12345678",
	}

	t.Run("unset", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, ResourceWLAN().Schema, base)
		w, err := resourceWLANGetResourceData(d, meta)
		require.NoError(t, err)
		assert.Equal(t, 3600, w.GroupRekey)
		assert.Equal(t, "default", w.DTIMMode)
		assert.False(t, w.RoamingAssistantNaEnabled)
		assert.Zero(t, w.RoamingAssistantNaRssi, "unset RSSI must be omitted from the request")
	})

	t.Run("configured", func(t *testing.T) {
		raw := map[string]any{
			"group_rekey":                  1800,
			"dtim_mode":                    "custom",
			"dtim_5g":                      3,
			"roaming_assistant_5g_enabled": true,
			"roaming_assistant_5g_rssi":    -75,
			"iapp_enabled":                 true,
		}
		for k, v := range base {
			raw[k] = v
		}
		d := schema.TestResourceDataRaw(t, ResourceWLAN().Schema, raw)
		w, err := resourceWLANGetResourceData(d, meta)
		require.NoError(t, err)
		assert.Equal(t, 1800, w.GroupRekey)
		assert.Equal(t, "custom", w.DTIMMode)
		assert.Equal(t, 3, w.DTIMNa)
		assert.True(t, w.RoamingAssistantNaEnabled)
		assert.Equal(t, -75, w.RoamingAssistantNaRssi)
		assert.True(t, w.IappEnabled)
	})
}

// TestResourceWLAN_unsetControllerManagedPlansNoDiff is the zero-diff guard for adopters: a
// config that sets none of the controller-managed settings must plan no change to them, whatever
// the controller holds.
func TestResourceWLAN_unsetControllerManagedPlansNoDiff(t *testing.T) {
	r := ResourceWLAN()
	d := r.TestResourceData()
	d.SetId("wlan1")
	require.False(t, resourceWLANSetResourceData(liveTunedWLAN(), d, "default").HasError())
	state := d.State()

	config := map[string]any{
		"name":          "ssid",
		"user_group_id": "ug1",
		"security":      "wpapsk",
		"passphrase":    "12345678",
		"pmf_mode":      "disabled",
	}

	diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
	require.NoError(t, err)
	if diff != nil {
		for _, key := range wlanControllerManagedKeys {
			assert.NotContains(t, diff.Attributes, key, "unset %s must not plan a change", key)
		}
	}

	// Control: configuring one of them does plan a change.
	config["roaming_assistant_5g_rssi"] = -70
	diff, err = r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
	require.NoError(t, err)
	require.NotNil(t, diff)
	assert.Contains(t, diff.Attributes, "roaming_assistant_5g_rssi")
}
