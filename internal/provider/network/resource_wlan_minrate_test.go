package network

import (
	"context"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
)

// liveAutoMinrateWLAN is the shape UniFi Network 10/11 reports for a WLAN left on automatic
// minimum data rates: the controller keeps a 1000 kbps 2.4GHz floor and no 5GHz floor.
func liveAutoMinrateWLAN() *unifi.WLAN {
	return &unifi.WLAN{
		ID:          "wlan1",
		Name:        "ssid",
		UserGroupID: "ug1",
		Security:    "wpapsk",
		XPassphrase: "12345678",
		PMFMode:     "disabled",

		MinrateSettingPreference: "auto",
		MinrateNgEnabled:         true,
		MinrateNgDataRateKbps:    1000,
		MinrateNaEnabled:         false,
		MinrateNaDataRateKbps:    6000,
	}
}

// minrateConfig is a minimal valid config plus extra.
func minrateConfig(extra map[string]any) map[string]any {
	cfg := map[string]any{
		"name":          "ssid",
		"user_group_id": "ug1",
		"security":      "wpapsk",
		"passphrase":    "12345678",
		"pmf_mode":      "disabled",
	}
	for k, v := range extra {
		cfg[k] = v
	}
	return cfg
}

// rawWLANConfig converts cfg to the cty object Terraform hands the provider, unset attributes null.
func rawWLANConfig(t *testing.T, cfg map[string]any) cty.Value {
	t.Helper()
	ty := schema.InternalMap(ResourceWLAN().Schema).CoreConfigSchema().ImpliedType()
	vals := make(map[string]cty.Value, len(ty.AttributeTypes()))
	for name, aty := range ty.AttributeTypes() {
		vals[name] = cty.NullVal(aty)
	}
	for k, v := range cfg {
		switch v := v.(type) {
		case string:
			vals[k] = cty.StringVal(v)
		case int:
			vals[k] = cty.NumberIntVal(int64(v))
		case bool:
			vals[k] = cty.BoolVal(v)
		default:
			t.Fatalf("unsupported config value %T for %s", v, k)
		}
	}
	return cty.ObjectVal(vals)
}

// planWLAN plans cfg against the state Read produced from live (nil: a create) and returns the
// planned diff plus the ResourceData Create/Update receive.
func planWLAN(t *testing.T, live *unifi.WLAN, cfg map[string]any) (*terraform.InstanceDiff, *schema.ResourceData, error) {
	t.Helper()
	r := ResourceWLAN()
	state := &terraform.InstanceState{}
	if live != nil {
		read := r.TestResourceData()
		read.SetId(live.ID)
		require.False(t, resourceWLANSetResourceData(live, read, "default").HasError())
		state = read.State()
	}
	state.RawConfig = rawWLANConfig(t, cfg)

	diff, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(cfg), nil)
	if err != nil {
		return nil, nil, err
	}
	d, err := schema.InternalMap(r.Schema).Data(state, diff)
	require.NoError(t, err)
	return diff, d, nil
}

func minrateMeta() *base.Client {
	return &base.Client{Site: "default", Version: base.AsVersion("9.0.0")}
}

func TestResourceWLANRead_minimumDataRateUnderAuto(t *testing.T) {
	d := ResourceWLAN().TestResourceData()
	require.False(t, resourceWLANSetResourceData(liveAutoMinrateWLAN(), d, "default").HasError())

	assert.Equal(t, 1000, d.Get("minimum_data_rate_2g_kbps"), "an enabled 2.4GHz floor is reported under auto")
	assert.Equal(t, 0, d.Get("minimum_data_rate_5g_kbps"), "a disabled band reports 0, not its stored rate")
	assert.Equal(t, "auto", d.Get("minimum_data_rate_setting_preference"))
}

// TestResourceWLANUpdate_unrelatedChangeKeepsMinimumDataRates guards the update that used to
// rewrite an auto WLAN's minrate as "auto, both floors off", switching off its 2.4GHz floor
// whenever any other attribute changed.
func TestResourceWLANUpdate_unrelatedChangeKeepsMinimumDataRates(t *testing.T) {
	diff, d, err := planWLAN(t, liveAutoMinrateWLAN(), minrateConfig(map[string]any{"name": "ssid-renamed"}))
	require.NoError(t, err)
	for _, key := range []string{"minimum_data_rate_2g_kbps", "minimum_data_rate_5g_kbps", "minimum_data_rate_setting_preference"} {
		assert.NotContains(t, diff.Attributes, key, "unset %s must not plan a change", key)
	}

	w, err := resourceWLANGetResourceData(d, minrateMeta())
	require.NoError(t, err)
	assert.Equal(t, "ssid-renamed", w.Name)
	assert.Equal(t, "auto", w.MinrateSettingPreference)
	assert.True(t, w.MinrateNgEnabled, "the live 2.4GHz floor must stay on")
	assert.Equal(t, 1000, w.MinrateNgDataRateKbps)
	assert.False(t, w.MinrateNaEnabled)
}

func TestResourceWLAN_minimumDataRateSingleBand(t *testing.T) {
	cases := map[string]struct {
		live      *unifi.WLAN
		extra     map[string]any
		want2g    int
		want5g    int
		wantPref  string
		wantNgOn  bool
		wantNaOn  bool
		plansPref bool
	}{
		"create with a 2.4GHz floor only": {
			extra:     map[string]any{"minimum_data_rate_2g_kbps": 2000},
			want2g:    2000,
			wantPref:  "manual",
			wantNgOn:  true,
			plansPref: true,
		},
		"create with a 5GHz floor only": {
			extra:     map[string]any{"minimum_data_rate_5g_kbps": 12000, "minimum_data_rate_2g_kbps": 0},
			want5g:    12000,
			wantPref:  "manual",
			wantNaOn:  true,
			plansPref: true,
		},
		"raising the 2.4GHz floor of an auto WLAN switches it to manual": {
			live:      liveAutoMinrateWLAN(),
			extra:     map[string]any{"minimum_data_rate_2g_kbps": 5500},
			want2g:    5500,
			wantPref:  "manual",
			wantNgOn:  true,
			plansPref: true,
		},
		"a configured rate equal to the auto value keeps auto": {
			live:     liveAutoMinrateWLAN(),
			extra:    map[string]any{"minimum_data_rate_2g_kbps": 1000},
			want2g:   1000,
			wantPref: "auto",
			wantNgOn: true,
		},
		"configured manual with no rates keeps the controller's floors": {
			live:      liveAutoMinrateWLAN(),
			extra:     map[string]any{"minimum_data_rate_setting_preference": "manual"},
			want2g:    1000,
			wantPref:  "manual",
			wantNgOn:  true,
			plansPref: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			diff, d, err := planWLAN(t, tc.live, minrateConfig(tc.extra))
			require.NoError(t, err, "a single-band floor must plan")
			if tc.plansPref {
				require.Contains(t, diff.Attributes, "minimum_data_rate_setting_preference")
				assert.Equal(t, tc.wantPref, diff.Attributes["minimum_data_rate_setting_preference"].New)
			}

			w, err := resourceWLANGetResourceData(d, minrateMeta())
			require.NoError(t, err, "a single-band floor must apply")
			assert.Equal(t, tc.wantPref, w.MinrateSettingPreference)
			assert.Equal(t, tc.wantNgOn, w.MinrateNgEnabled)
			assert.Equal(t, tc.want2g, w.MinrateNgDataRateKbps)
			assert.Equal(t, tc.wantNaOn, w.MinrateNaEnabled)
			assert.Equal(t, tc.want5g, w.MinrateNaDataRateKbps)
		})
	}
}

func TestResourceWLANCreate_minimumDataRateDefaults(t *testing.T) {
	_, d, err := planWLAN(t, nil, minrateConfig(nil))
	require.NoError(t, err)

	w, err := resourceWLANGetResourceData(d, minrateMeta())
	require.NoError(t, err)
	assert.Equal(t, "auto", w.MinrateSettingPreference)
	assert.False(t, w.MinrateNgEnabled)
	assert.False(t, w.MinrateNaEnabled)
}

// TestResourceWLANPlan_autoWithRateRejected checks the one remaining cross-field rule fails at
// plan time: under a configured auto preference the controller ignores a new rate.
func TestResourceWLANPlan_autoWithRateRejected(t *testing.T) {
	_, _, err := planWLAN(t, liveAutoMinrateWLAN(), minrateConfig(map[string]any{
		"minimum_data_rate_setting_preference": "auto",
		"minimum_data_rate_2g_kbps":            5500,
	}))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "minimum_data_rate_setting_preference")

	// Restating the controller's auto values is not a conflict.
	_, _, err = planWLAN(t, liveAutoMinrateWLAN(), minrateConfig(map[string]any{
		"minimum_data_rate_setting_preference": "auto",
		"minimum_data_rate_2g_kbps":            1000,
		"minimum_data_rate_5g_kbps":            0,
	}))
	assert.NoError(t, err)
}

func TestResourceWLAN_minimumDataRatesOptionalComputed(t *testing.T) {
	s := ResourceWLAN().Schema
	for _, key := range []string{"minimum_data_rate_2g_kbps", "minimum_data_rate_5g_kbps", "minimum_data_rate_setting_preference"} {
		assert.True(t, s[key].Optional, "%s must be Optional", key)
		assert.True(t, s[key].Computed, "%s must be Computed so an unset attribute keeps the controller's value", key)
	}
}
