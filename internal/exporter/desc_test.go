// Copyright (c) 2026 Joshua Sing <joshua@joshuasing.dev>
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

package exporter

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func TestBuildDesc(t *testing.T) {
	t.Parallel()
	d := buildDesc(descOpts{
		Subsystem: dishSubsystem,
		Name:      "info",
		Help:      "info metric",
		Labels:    []string{"device_id", "version"},
	})
	if got, want := d.FQName(), "starlink_dish_info"; got != want {
		t.Errorf("FQName() = %q, want %q", got, want)
	}
	if got, want := d.Help(), "info metric"; got != want {
		t.Errorf("Help() = %q, want %q", got, want)
	}
	// The descriptor must accept exactly the declared labels.
	if _, err := prometheus.NewConstMetric(d.Desc(), prometheus.GaugeValue, 1, "id1", "v1"); err != nil {
		t.Errorf("NewConstMetric with 2 labels: %v", err)
	}
	if _, err := prometheus.NewConstMetric(d.Desc(), prometheus.GaugeValue, 1, "id1"); err == nil {
		t.Error("NewConstMetric with 1 label succeeded, want error")
	}
}

func TestDescsComplete(t *testing.T) {
	t.Parallel()
	// Verify all descriptors in the Descs slice are valid.
	seen := make(map[string]bool)
	for _, d := range Descs {
		fqName := d.FQName()
		if fqName == "" {
			t.Error("Desc with empty FQName")
		}
		if seen[fqName] {
			t.Errorf("duplicate descriptor: %s", fqName)
		}
		seen[fqName] = true

		if d.Help() == "" {
			t.Errorf("descriptor %s has empty help", fqName)
		}
		if d.Desc() == nil {
			t.Errorf("descriptor %s returned nil Desc()", fqName)
		}
	}
}
