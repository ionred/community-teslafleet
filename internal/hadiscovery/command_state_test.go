package hadiscovery

import (
	"strings"
	"testing"

	"github.com/LasseLegarth/community-teslafleet/internal/commands"
	"github.com/LasseLegarth/community-teslafleet/internal/config"
	"github.com/LasseLegarth/community-teslafleet/internal/store"
)

// Controls whose real value the car streams must follow telemetry. As optimistic
// entities they kept showing the last commanded value after a change in the car.
func TestCommandEntitiesFollowTelemetry(t *testing.T) {
	want := map[string]string{
		"seat_heater_front_left":  "SeatHeaterLeft",
		"seat_heater_front_right": "SeatHeaterRight",
		"seat_heater_rear_left":   "SeatHeaterRearLeft",
		"seat_heater_rear_center": "SeatHeaterRearCenter",
		"seat_heater_rear_right":  "SeatHeaterRearRight",
		"seat_cooler_front_left":  "ClimateSeatCoolingFrontLeft",
		"seat_cooler_front_right": "ClimateSeatCoolingFrontRight",
		"climate_keeper":          "ClimateKeeperMode",
		"steering_wheel_heater":   "HvacSteeringWheelHeatLevel",
		"cabin_overheat":          "CabinOverheatProtectionMode",
		"guest_mode":              "GuestModeEnabled",
		"charging_amps":           "ChargeCurrentRequest",
	}
	p := newTestPublisher()
	for _, ce := range commands.Entities(config.Commands{}) {
		field, ok := want[ce.Key]
		if !ok {
			continue
		}
		delete(want, ce.Key)
		c := p.commandDiscoveryConfig(config.Vehicle{VIN: "VIN1"}, ce, nil, nil)
		if _, opt := c["optimistic"]; opt || c["state_topic"] == nil {
			t.Errorf("%s is optimistic; it has telemetry state", ce.Key)
		}
		tmpl, _ := c["value_template"].(string)
		if !strings.Contains(tmpl, "value_json."+field+" ") {
			t.Errorf("%s template %q does not read %s", ce.Key, tmpl, field)
		}
		// The template reads the raw key, so the generic pass must keep publishing it.
		snap := store.Snapshot{Fields: map[string]store.FieldValue{field: {Value: float64(2)}}}
		if _, ok := buildState(snap, store.Derived{}, config.Units{})[field]; !ok {
			t.Errorf("%s: state payload lacks %s", ce.Key, field)
		}
	}
	for k := range want {
		t.Errorf("command entity %s missing from catalog", k)
	}
}
