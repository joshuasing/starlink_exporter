// Copyright (c) 2024-2025 Joshua Sing <joshua@joshuasing.dev>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

// Package exporter exports Prometheus metrics from a Starlink dish.
package exporter

import (
	"github.com/prometheus/client_golang/prometheus"
)

const (
	namespace         = "starlink"
	dishSubsystem     = "dish"
	exporterSubsystem = "exporter"
)

var (
	// Exporter
	exporterScrapesTotal = newDesc(descOpts{
		Subsystem: exporterSubsystem,
		Name:      "scrapes_total",
		Help:      "Total number of Starlink dish scrapes",
	})
	exporterScrapeDurationSeconds = newDesc(descOpts{
		Subsystem: exporterSubsystem,
		Name:      "scrape_duration_seconds",
		Help:      "Time taken to scrape metrics from the Starlink dish",
	})

	// Informational
	dishUp = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "up",
		Help:      "Whether scraping metrics from the Starlink dish was successful",
	})
	dishInfo = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "info",
		Help:      "Starlink dish software information",
		Labels: []string{
			"device_id",
			"hardware_version",
			"board_rev",
			"software_version",
			"manufactured_version",
			"generation_number",
			"country_code",
			"utc_offset",
			"boot_count",
			"mobility_class",
		},
	})
	dishUptimeSeconds = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "uptime_seconds",
		Help:      "Starlink dish uptime in seconds",
	})
	dishMobilityClass = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "mobility_class",
		Help:      "Starlink dish mobility class",
	})

	// Signal-to-noise ratio
	dishSnrAboveNoiseFloor = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "snr_above_noise_floor",
		Help:      "Whether Starlink dish signal-to-noise ratio is above noise floor",
	})
	dishSnrPersistentlyLow = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "snr_persistently_low",
		Help:      "Whether Starlink dish signal-to-noise ratio is persistently low",
	})

	// Obstruction
	dishCurrentlyObstructed = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "currently_obstructed",
		Help:      "Whether the Starlink dish is currently obstructed",
	})
	dishFractionObstructionRatio = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "fraction_obstruction_ratio",
		Help:      "Fraction of Starlink dish that is obstructed",
	})
	dishLast24HoursObstructedSeconds = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "last_24h_obstructed_seconds",
		Help:      "Number of seconds the Starlink dish was obstructed in the past 24 hours",
	})

	// Throughput
	dishUplinkThroughputBps = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "uplink_throughput_bps",
		Help:      "Starlink dish uplink throughput in bits/sec",
	})
	dishDownlinkThroughputBps = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "downlink_throughput_bps",
		Help:      "Starlink dish downlink throughput in bit/sec",
	})
	dishUplinkThroughputHistogram = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "uplink_throughput_bps_histogram",
		Help:      "Histogram of Starlink dish uplink throughput in bits/sec over last 15 minutes",
	})
	dishDownlinkThroughputHistogram = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "downlink_throughput_bps_histogram",
		Help:      "Histogram of Starlink dish downlink throughput over last 15 minutes",
	})

	// PoP ping
	dishPopPingDropRatio = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "pop_ping_drop_ratio",
		Help:      "Starlink PoP ping drop ratio",
	})
	dishPopPingLatencySeconds = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "pop_ping_latency_seconds",
		Help:      "Starlink PoP ping latency in seconds",
	})
	dishPopPingLatencyHistogram = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "pop_ping_latency_seconds_histogram",
		Help:      "Histogram of Starlink dish PoP ping latency in seconds over last 15 minutes",
	})

	// Power
	dishPowerInput = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "power_input_watts",
		Help:      "Current power input for the Starlink dish",
	})
	dishPowerInputHistogram = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "power_input_watts_histogram",
		Help:      "Histogram of Starlink dish power input in watts over last 15 minutes",
	})

	// Orientation
	dishTiltAngleDeg = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "tilt_angle_deg",
		Help:      "Starlink dish tilt angle degrees",
	})
	dishBoresightAzimuthDeg = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "boresight_azimuth_deg",
		Help:      "Starlink dish boresight azimuth degrees",
	})
	dishBoresightElevationDeg = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "boresight_elevation_deg",
		Help:      "Starlink dish boresight elevation degrees",
	})
	dishDesiredBoresightAzimuthDeg = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "desired_boresight_azimuth_deg",
		Help:      "Starlink dish desired boresight azimuth degrees",
	})
	dishDesiredBoresightElevationDeg = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "desired_boresight_elevation_deg",
		Help:      "Starlink dish desired boresight elevation degrees",
	})

	// GPS
	dishGPSValid = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "gps_valid",
		Help:      "Whether the Starlink dish GPS is valid",
	})
	dishGPSSatellites = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "gps_satellites",
		Help:      "Number of GPS satellites visible to the Starlink dish",
	})

	// Location
	dishLocationInfo = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "location_info",
		Help:      "Dish location information",
		Labels:    []string{"location_source", "lat", "lon", "alt"},
	})
	dishLocationLatitude = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "location_latitude_deg",
		Help:      "Location latitude in degrees",
	})
	dishLocationLongitude = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "location_longitude_deg",
		Help:      "Location longitude in degrees",
	})
	dishLocationAltitude = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "location_altitude_meters",
		Help:      "Location altitude in meters above sea level",
	})

	// Software update
	dishSoftwareUpdateState = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "software_update_state",
		Help:      "Starlink dish update state",
	})
	dishSoftwareUpdateRebootReady = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "software_update_reboot_ready",
		Help:      "Whether the Starlink dish is ready to reboot to apply a software update",
	})

	// Alerts
	dishAlertUnexpectedLocation = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "alert_unexpected_location",
		Help:      "Whether the Starlink dish is in an unexpected location",
	})
	dishAlertInstallPending = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "alert_install_pending",
		Help:      "Whether a Starlink Dish software update is pending installation",
	})
	dishAlertIsHeating = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "alert_is_heating",
		Help:      "Whether the Starlink dish is heating (snow melting)",
	})
	dishAlertIsPowerSaveIdle = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "alert_is_power_save_idle",
		Help:      "Whether the Starlink dish is currently in power saving mode",
	})
	dishAlertSignalLowerThanPredicted = newDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "alert_signal_lower_than_predicted",
		Help:      "Whether the Starlink dish signal is lower than predicted",
	})
)

// Descs contains all metric descriptors, in the order they are declared.
var Descs []*Desc

// descOpts describes a metric for newDesc.
type descOpts struct {
	Subsystem string
	Name      string
	Help      string
	Labels    []string
}

// Desc describes a metric exported by the exporter.
type Desc struct {
	fqName string
	help   string
	desc   *prometheus.Desc
}

// newDesc returns a Desc for the starlink_<subsystem>_<name> metric, and adds
// it to Descs. It must only be called in package-level variable declarations,
// as Descs is not safe to modify once the exporter is running.
func newDesc(o descOpts) *Desc {
	d := buildDesc(o)
	Descs = append(Descs, d)
	return d
}

// buildDesc returns a Desc without adding it to the Descs registry.
func buildDesc(o descOpts) *Desc {
	fqName := prometheus.BuildFQName(namespace, o.Subsystem, o.Name)
	return &Desc{
		fqName: fqName,
		help:   o.Help,
		desc:   prometheus.NewDesc(fqName, o.Help, o.Labels, nil),
	}
}

// FQName returns the fully-qualified metric name.
func (d *Desc) FQName() string {
	return d.fqName
}

// Help returns the metric help text.
func (d *Desc) Help() string {
	return d.help
}

// Desc returns the *prometheus.Desc.
func (d *Desc) Desc() *prometheus.Desc {
	return d.desc
}
