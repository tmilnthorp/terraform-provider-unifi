package network

import (
	"context"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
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
