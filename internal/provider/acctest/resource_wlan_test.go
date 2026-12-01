package acctest

import (
	"context"
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/filipowm/terraform-provider-unifi/internal/provider/base"
	pt "github.com/filipowm/terraform-provider-unifi/internal/provider/testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestAccWLAN_wpapsk(t *testing.T) {
	name := acctest.RandomWithPrefix("tfacc")
	subnet, vlan := pt.GetTestVLAN(t)

	AcceptanceTest(t, AcceptanceTestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccWLANConfigWpapsk(name, subnet, vlan, "disabled"),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
		},
	})
}

func TestAccWLAN_open(t *testing.T) {
	name := acctest.RandomWithPrefix("tfacc")
	subnet, vlan := pt.GetTestVLAN(t)

	AcceptanceTest(t, AcceptanceTestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccWLANConfigOpen(name, subnet, vlan),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
			{
				Config: testAccWLANConfigOpenMacFilter(name, subnet, vlan),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
			{
				Config: testAccWLANConfigOpen(name, subnet, vlan),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
		},
	})
}

func TestAccWLAN_change_security_and_pmf(t *testing.T) {
	name := acctest.RandomWithPrefix("tfacc")
	subnet, vlan := pt.GetTestVLAN(t)

	AcceptanceTest(t, AcceptanceTestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccWLANConfigWpapsk(name, subnet, vlan, "disabled"),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
			{
				Config: testAccWLANConfigOpen(name, subnet, vlan),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
			{
				Config: testAccWLANConfigWpapsk(name, subnet, vlan, "optional"),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
			{
				Config: testAccWLANConfigWpapsk(name, subnet, vlan, "required"),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
			{
				Config: testAccWLANConfigWpapsk(name, subnet, vlan, "disabled"),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
		},
	})
}

func TestAccWLAN_schedule(t *testing.T) {
	name := acctest.RandomWithPrefix("tfacc")
	subnet, vlan := pt.GetTestVLAN(t)

	AcceptanceTest(t, AcceptanceTestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccWLANConfigSchedule(name, subnet, vlan),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
			// remove schedule
			{
				Config: testAccWLANConfigOpen(name, subnet, vlan),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
		},
	})
}

func TestAccWLAN_wpaeap(t *testing.T) {
	name := acctest.RandomWithPrefix("tfacc")
	subnet, vlan := pt.GetTestVLAN(t)

	AcceptanceTest(t, AcceptanceTestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccWLANConfigWpaeap(name, subnet, vlan),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
		},
	})
}

func TestAccWLAN_wlan_band(t *testing.T) {
	name := acctest.RandomWithPrefix("tfacc")
	subnet, vlan := pt.GetTestVLAN(t)

	AcceptanceTest(t, AcceptanceTestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccWLANConfigWlanBand(name, subnet, vlan),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
		},
	})
}

func TestAccWLAN_wlan_bands(t *testing.T) {
	name := acctest.RandomWithPrefix("tfacc")
	subnet, vlan := pt.GetTestVLAN(t)

	AcceptanceTest(t, AcceptanceTestCase{
		Steps: []resource.TestStep{
			// Start on the legacy single-band field, then switch to wlan_bands.
			// This exercises the wlan_band -> wlan_bands handoff in
			// resourceWLANGetResourceData and proves the stale Computed array
			// from the first step is not echoed back over the new config.
			{
				Config: testAccWLANConfigWlanBand(name, subnet, vlan),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("unifi_wlan.test", "wlan_band", "5g"),
				),
			},
			{
				Config: testAccWLANConfigWlanBands(name, subnet, vlan),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("unifi_wlan.test", "wlan_bands.#", "2"),
					resource.TestCheckTypeSetElemAttr("unifi_wlan.test", "wlan_bands.*", "2g"),
					resource.TestCheckTypeSetElemAttr("unifi_wlan.test", "wlan_bands.*", "5g"),
					resource.TestCheckResourceAttr("unifi_wlan.test", "wlan_band", "both"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
		},
	})
}

func TestAccWLAN_no2ghz_oui(t *testing.T) {
	name := acctest.RandomWithPrefix("tfacc")
	subnet, vlan := pt.GetTestVLAN(t)

	AcceptanceTest(t, AcceptanceTestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccWLANConfigNo2ghzOui(name, subnet, vlan),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
		},
	})
}

func TestAccWLAN_proxy_arp(t *testing.T) {
	name := acctest.RandomWithPrefix("tfacc")
	subnet, vlan := pt.GetTestVLAN(t)

	AcceptanceTest(t, AcceptanceTestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccWLANConfigProxyArp(name, subnet, vlan, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("unifi_wlan.test", "proxy_arp", "true"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
		},
	})
}

func TestAccWLAN_bss_transition(t *testing.T) {
	name := acctest.RandomWithPrefix("tfacc")
	subnet, vlan := pt.GetTestVLAN(t)

	AcceptanceTest(t, AcceptanceTestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccWLANConfigBssTransition(name, subnet, vlan, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("unifi_wlan.test", "bss_transition", "false"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
		},
	})
}

func TestAccWLAN_uapsd(t *testing.T) {
	name := acctest.RandomWithPrefix("tfacc")
	subnet, vlan := pt.GetTestVLAN(t)

	AcceptanceTest(t, AcceptanceTestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccWLANConfigUapsd(name, subnet, vlan),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
		},
	})
}

func TestAccWLAN_fast_roaming_enabled(t *testing.T) {
	name := acctest.RandomWithPrefix("tfacc")
	subnet, vlan := pt.GetTestVLAN(t)

	AcceptanceTest(t, AcceptanceTestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccWLANConfigFastRoamingEnabled(name, subnet, vlan, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("unifi_wlan.test", "fast_roaming_enabled", "true"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
		},
	})
}

func TestAccWLAN_wpa3(t *testing.T) {
	name := acctest.RandomWithPrefix("tfacc")
	subnet, vlan := pt.GetTestVLAN(t)

	AcceptanceTest(t, AcceptanceTestCase{
		MinVersion: base.ControllerVersionWPA3,
		Steps: []resource.TestStep{
			{
				Config: testAccWLANConfigWpa3(name, subnet, vlan, false, "required"),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
			{
				Config: testAccWLANConfigWpa3(name, subnet, vlan, true, "optional"),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
			{
				Config: testAccWLANConfigWpa3(name, subnet, vlan, false, "required"),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
		},
	})
}

func TestAccWLAN_minimum_data_rate(t *testing.T) {
	name := acctest.RandomWithPrefix("tfacc")
	subnet, vlan := pt.GetTestVLAN(t)

	AcceptanceTest(t, AcceptanceTestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccWLANConfigMinimumDataRate(name, subnet, vlan, 5500, 18000),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
			{
				Config: testAccWLANConfigMinimumDataRate(name, subnet, vlan, 1000, 18000),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
			{
				Config: testAccWLANConfigMinimumDataRate(name, subnet, vlan, 0, 0),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
			{
				Config: testAccWLANConfigMinimumDataRate(name, subnet, vlan, 6000, 9000),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
			{
				Config: testAccWLANConfigMinimumDataRate(name, subnet, vlan, 18000, 6000),
				Check:  resource.ComposeTestCheckFunc(
				// testCheckNetworkExists(t, "name"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
		},
	})
}

// TestAccWLAN_preservesUnmodeledFields guards the read-modify-write in Update: settings with no
// schema attribute (set here through the SDK, as the UniFi UI would) must survive an update of an
// unrelated attribute instead of being reset to zero values by the update request.
func TestAccWLAN_preservesUnmodeledFields(t *testing.T) {
	name := acctest.RandomWithPrefix("tfacc")
	subnet, vlan := pt.GetTestVLAN(t)

	// setUnmodeled writes settings the provider does not manage, bypassing Terraform.
	setUnmodeled := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["unifi_wlan.test"]
		if !ok {
			return errors.New("unifi_wlan.test not found in state")
		}
		ctx := context.Background()
		w, err := testClient.GetWLAN(ctx, rs.Primary.Attributes["site"], rs.Primary.ID)
		if err != nil {
			return err
		}
		w.IappEnabled = true
		w.RrmEnabled = true
		// go-unifi reports a successful-but-empty PUT response as ErrNotFound (issue #98); the
		// checkUnmodeled that follows confirms whether the write landed.
		_, err = testClient.UpdateWLAN(ctx, rs.Primary.Attributes["site"], w)
		if err != nil && !errors.Is(err, unifi.ErrNotFound) {
			return err
		}
		return nil
	}

	// checkUnmodeled reads the WLAN back from the controller and checks the seeded settings are
	// still set. failure says what a mismatch means in the step that runs it.
	checkUnmodeled := func(failure string) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			rs, ok := s.RootModule().Resources["unifi_wlan.test"]
			if !ok {
				return errors.New("unifi_wlan.test not found in state")
			}
			w, err := testClient.GetWLAN(context.Background(), rs.Primary.Attributes["site"], rs.Primary.ID)
			if err != nil {
				return err
			}
			var bad []string
			if !w.IappEnabled {
				bad = append(bad, "iapp_enabled")
			}
			if !w.RrmEnabled {
				bad = append(bad, "rrm_enabled")
			}
			if len(bad) > 0 {
				return fmt.Errorf("%s: %v", failure, bad)
			}
			return nil
		}
	}

	AcceptanceTest(t, AcceptanceTestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccWLANConfigProxyArp(name, subnet, vlan, false),
				// Prove the seed persisted, so a failure in the next step is the update's.
				Check: resource.ComposeTestCheckFunc(
					setUnmodeled,
					checkUnmodeled("controller did not persist the seeded unmodeled settings"),
				),
			},
			{
				// Change only an unrelated attribute.
				Config: testAccWLANConfigProxyArp(name, subnet, vlan, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("unifi_wlan.test", "proxy_arp", "true"),
					checkUnmodeled("unmodeled settings were reset by update"),
				),
			},
		},
	})
}

func TestAccWLAN_controllerManagedSettings(t *testing.T) {
	name := acctest.RandomWithPrefix("tfacc")
	subnet, vlan := pt.GetTestVLAN(t)

	AcceptanceTest(t, AcceptanceTestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccWLANConfigSettings(name, subnet, vlan, `
	dtim_mode         = "custom"
	dtim_2g           = 1
	dtim_5g           = 3
	group_rekey       = 1800
	iapp_enabled      = true
	rrm_enabled       = true
	sae_anti_clogging = 7
	sae_sync          = 7
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("unifi_wlan.test", "dtim_mode", "custom"),
					resource.TestCheckResourceAttr("unifi_wlan.test", "dtim_2g", "1"),
					resource.TestCheckResourceAttr("unifi_wlan.test", "dtim_5g", "3"),
					resource.TestCheckResourceAttr("unifi_wlan.test", "group_rekey", "1800"),
					resource.TestCheckResourceAttr("unifi_wlan.test", "iapp_enabled", "true"),
					resource.TestCheckResourceAttr("unifi_wlan.test", "rrm_enabled", "true"),
					resource.TestCheckResourceAttr("unifi_wlan.test", "sae_anti_clogging", "7"),
					resource.TestCheckResourceAttr("unifi_wlan.test", "sae_sync", "7"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
			{
				Config: testAccWLANConfigSettings(name, subnet, vlan, `
	dtim_mode    = "custom"
	dtim_2g      = 1
	dtim_5g      = 2
	group_rekey  = 7200
	iapp_enabled = true
	rrm_enabled  = false
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("unifi_wlan.test", "dtim_5g", "2"),
					resource.TestCheckResourceAttr("unifi_wlan.test", "group_rekey", "7200"),
					resource.TestCheckResourceAttr("unifi_wlan.test", "rrm_enabled", "false"),
				),
			},
			{
				// Dropping the attributes keeps the controller's values and plans nothing.
				Config: testAccWLANConfigProxyArp(name, subnet, vlan, false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("unifi_wlan.test", "dtim_5g", "2"),
					resource.TestCheckResourceAttr("unifi_wlan.test", "group_rekey", "7200"),
					resource.TestCheckResourceAttr("unifi_wlan.test", "rrm_enabled", "false"),
				),
			},
		},
	})
}

func TestAccWLAN_roamingAssistant(t *testing.T) {
	name := acctest.RandomWithPrefix("tfacc")
	subnet, vlan := pt.GetTestVLAN(t)

	AcceptanceTest(t, AcceptanceTestCase{
		// UniFi Network 10.0.162, the newest test image, neither returns nor stores the roaming
		// assistant keys; later releases do.
		VersionConstraint: "> 10.0.162",
		Steps: []resource.TestStep{
			{
				Config: testAccWLANConfigProxyArp(name, subnet, vlan, false),
			},
			{
				Config: testAccWLANConfigSettings(name, subnet, vlan, `
	roaming_assistant_5g_enabled = true
	roaming_assistant_5g_rssi    = -75
	roaming_assistant_6g_enabled = true
	roaming_assistant_6g_rssi    = -78
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("unifi_wlan.test", "roaming_assistant_5g_enabled", "true"),
					resource.TestCheckResourceAttr("unifi_wlan.test", "roaming_assistant_5g_rssi", "-75"),
					resource.TestCheckResourceAttr("unifi_wlan.test", "roaming_assistant_6g_enabled", "true"),
					resource.TestCheckResourceAttr("unifi_wlan.test", "roaming_assistant_6g_rssi", "-78"),
				),
			},
			pt.ImportStep("unifi_wlan.test"),
			{
				Config: testAccWLANConfigProxyArp(name, subnet, vlan, false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("unifi_wlan.test", "roaming_assistant_5g_enabled", "true"),
					resource.TestCheckResourceAttr("unifi_wlan.test", "roaming_assistant_5g_rssi", "-75"),
				),
			},
		},
	})
}

func testAccWLANBaseConfig(name string, subnet *net.IPNet, vlan int) string {
	return fmt.Sprintf(`
data "unifi_ap_group" "default" {}

data "unifi_user_group" "default" {}

resource "unifi_network" "test" {
	name    = "%[1]s"
	purpose = "corporate"
	subnet  = "%[2]s"
    vlan_id = "%[3]d"
}`, name, subnet, vlan)
}

func testAccWLANConfigWpapsk(name string, subnet *net.IPNet, vlan int, pmf string) string {
	return testAccWLANBaseConfig(name, subnet, vlan) + fmt.Sprintf(`
resource "unifi_wlan" "test" {
	name          = "%[1]s-wpapsk"
	network_id    = unifi_network.test.id
	passphrase    = "12345678"
	ap_group_ids  = [data.unifi_ap_group.default.id]
	user_group_id = data.unifi_user_group.default.id
	security      = "wpapsk"
	
	multicast_enhance = true

	pmf_mode = %[2]q
}
`, name, pmf)
}

func testAccWLANConfigWpaeap(name string, subnet *net.IPNet, vlan int) string {
	return testAccWLANBaseConfig(name, subnet, vlan) + fmt.Sprintf(`
data "unifi_radius_profile" "default" {}

resource "unifi_setting_radius" "this" {
	enabled = true
	secret  = "securepw"
}

resource "unifi_wlan" "test" {
	name          = "%[1]s-wpapsk"
	network_id    = unifi_network.test.id
	passphrase    = "12345678"
	ap_group_ids  = [data.unifi_ap_group.default.id]
	user_group_id = data.unifi_user_group.default.id
	security      = "wpaeap"

	radius_profile_id = data.unifi_radius_profile.default.id
}
`, name)
}

func testAccWLANConfigOpen(name string, subnet *net.IPNet, vlan int) string {
	return testAccWLANBaseConfig(name, subnet, vlan) + fmt.Sprintf(`
resource "unifi_wlan" "test" {
	name          = "%[1]s-open"
	network_id    = unifi_network.test.id
	ap_group_ids  = [data.unifi_ap_group.default.id]
	user_group_id = data.unifi_user_group.default.id
	security      = "open"
}
`, name)
}

func testAccWLANConfigSchedule(name string, subnet *net.IPNet, vlan int) string {
	return testAccWLANBaseConfig(name, subnet, vlan) + fmt.Sprintf(`
resource "unifi_wlan" "test" {
	name          = "%[1]s-sched"
	network_id    = unifi_network.test.id
	ap_group_ids  = [data.unifi_ap_group.default.id]
	user_group_id = data.unifi_user_group.default.id
	security      = "open"

	schedule {
		day_of_week = "mon"
		start_hour  = 3
		duration    = 60*6
	}

	schedule {
		day_of_week  = "wed"
		start_hour   = 13
		start_minute = 30
		duration     = (60*3)+30
		name         = "minute"
	}

	schedule {
		day_of_week = "thu"
		start_hour  = 19
		duration    = 60*1
	}

	schedule {
		day_of_week = "fri"
		start_hour  = 19
		duration    = 60*1
	}
}
`, name)
}

func testAccWLANConfigOpenMacFilter(name string, subnet *net.IPNet, vlan int) string {
	return testAccWLANBaseConfig(name, subnet, vlan) + fmt.Sprintf(`
resource "unifi_wlan" "test" {
	name          = "%[1]s-open"
	network_id    = unifi_network.test.id
	ap_group_ids  = [data.unifi_ap_group.default.id]
	user_group_id = data.unifi_user_group.default.id
	security      = "open"

	mac_filter_enabled = true
	mac_filter_list    = ["ab:cd:ef:12:34:56"]
	mac_filter_policy  = "allow"
}
`, name)
}

func testAccWLANConfigWlanBand(name string, subnet *net.IPNet, vlan int) string {
	return testAccWLANBaseConfig(name, subnet, vlan) + fmt.Sprintf(`
resource "unifi_wlan" "test" {
	name              = "%[1]s-wpapsk"
	network_id        = unifi_network.test.id
	passphrase        = "12345678"
	ap_group_ids      = [data.unifi_ap_group.default.id]
	user_group_id     = data.unifi_user_group.default.id
	security          = "wpapsk"
	wlan_band         = "5g"
	multicast_enhance = true
}
`, name)
}

func testAccWLANConfigWlanBands(name string, subnet *net.IPNet, vlan int) string {
	return testAccWLANBaseConfig(name, subnet, vlan) + fmt.Sprintf(`
resource "unifi_wlan" "test" {
	name              = "%[1]s-wpapsk"
	network_id        = unifi_network.test.id
	passphrase        = "12345678"
	ap_group_ids      = [data.unifi_ap_group.default.id]
	user_group_id     = data.unifi_user_group.default.id
	security          = "wpapsk"
	wlan_bands        = ["2g", "5g"]
	multicast_enhance = true
}
`, name)
}

func testAccWLANConfigNo2ghzOui(name string, subnet *net.IPNet, vlan int) string {
	return testAccWLANBaseConfig(name, subnet, vlan) + fmt.Sprintf(`
resource "unifi_wlan" "test" {
	name              = "%[1]s-wpapsk"
	network_id        = unifi_network.test.id
	passphrase        = "12345678"
	ap_group_ids      = [data.unifi_ap_group.default.id]
	user_group_id     = data.unifi_user_group.default.id
	security          = "wpapsk"
	no2ghz_oui        = false
	multicast_enhance = true
}
`, name)
}

func testAccWLANConfigProxyArp(name string, subnet *net.IPNet, vlan int, proxyArp bool) string {
	return testAccWLANBaseConfig(name, subnet, vlan) + fmt.Sprintf(`
resource "unifi_wlan" "test" {
	name          = "%[1]s"
	network_id    = unifi_network.test.id
	passphrase    = "12345678"
    ap_group_ids  = [data.unifi_ap_group.default.id]
    user_group_id = data.unifi_user_group.default.id
	security      = "wpapsk"
	proxy_arp     = %[2]t
}
`, name, proxyArp)
}

func testAccWLANConfigBssTransition(name string, subnet *net.IPNet, vlan int, bssTransition bool) string {
	return testAccWLANBaseConfig(name, subnet, vlan) + fmt.Sprintf(`
resource "unifi_wlan" "test" {
	name           = "%[1]s"
	network_id     = unifi_network.test.id
	passphrase     = "12345678"
    ap_group_ids   = [data.unifi_ap_group.default.id]
    user_group_id  = data.unifi_user_group.default.id
	security       = "wpapsk"
	bss_transition = %[2]t
}
`, name, bssTransition)
}

func testAccWLANConfigUapsd(name string, subnet *net.IPNet, vlan int) string {
	return testAccWLANBaseConfig(name, subnet, vlan) + fmt.Sprintf(`
resource "unifi_wlan" "test" {
	name          = "%[1]s-wpapsk"
	network_id    = unifi_network.test.id
	passphrase    = "12345678"
	ap_group_ids  = [data.unifi_ap_group.default.id]
	user_group_id = data.unifi_user_group.default.id
	security      = "wpapsk"
	uapsd         = true
}
`, name)
}

func testAccWLANConfigFastRoamingEnabled(name string, subnet *net.IPNet, vlan int, fastRoamingEnabled bool) string {
	return testAccWLANBaseConfig(name, subnet, vlan) + fmt.Sprintf(`
resource "unifi_wlan" "test" {
	name                 = "%[1]s"
	network_id           = unifi_network.test.id
	passphrase           = "12345678"
    ap_group_ids         = [data.unifi_ap_group.default.id]
    user_group_id        = data.unifi_user_group.default.id
	security             = "wpapsk"
	fast_roaming_enabled = %[2]t
}
`, name, fastRoamingEnabled)
}

func testAccWLANConfigWpa3(name string, subnet *net.IPNet, vlan int, wpa3Transition bool, pmf string) string {
	return testAccWLANBaseConfig(name, subnet, vlan) + fmt.Sprintf(`
resource "unifi_wlan" "test" {
	name          = "%[1]s-wpapsk"
	network_id    = unifi_network.test.id
	passphrase    = "12345678"
	ap_group_ids  = [data.unifi_ap_group.default.id]
	user_group_id = data.unifi_user_group.default.id
	security      = "wpapsk"

	wpa3_support    = true
	wpa3_transition = %[2]t
	pmf_mode        = %[3]q
}
`, name, wpa3Transition, pmf)
}

func testAccWLANConfigMinimumDataRate(name string, subnet *net.IPNet, vlan int, min2g int, min5g int) string {
	return testAccWLANBaseConfig(name, subnet, vlan) + fmt.Sprintf(`
resource "unifi_wlan" "test" {
	name          = "%[1]s-wpapsk"
	network_id    = unifi_network.test.id
	passphrase    = "12345678"
	ap_group_ids  = [data.unifi_ap_group.default.id]
	user_group_id = data.unifi_user_group.default.id
	security      = "wpapsk"

	multicast_enhance = true

	minimum_data_rate_2g_kbps = %[2]d
	minimum_data_rate_5g_kbps = %[3]d
}
`, name, min2g, min5g)
}

// testAccWLANConfigSettings is testAccWLANConfigProxyArp(proxy_arp = false) plus the attributes in
// settings, so dropping them returns to that config.
func testAccWLANConfigSettings(name string, subnet *net.IPNet, vlan int, settings string) string {
	return testAccWLANBaseConfig(name, subnet, vlan) + fmt.Sprintf(`
resource "unifi_wlan" "test" {
	name          = "%[1]s"
	network_id    = unifi_network.test.id
	passphrase    = "12345678"
    ap_group_ids  = [data.unifi_ap_group.default.id]
    user_group_id = data.unifi_user_group.default.id
	security      = "wpapsk"
	proxy_arp     = false
%[2]s}
`, name, settings)
}
