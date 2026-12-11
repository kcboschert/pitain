package flavor_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/kcboschert/pitain/internal/flavor"
)

type fakeExecer struct {
	available map[string]bool
	outputs   map[string]fakeResult
	glob      []string
}

type fakeResult struct {
	out string
	err error
}

func (f fakeExecer) LookPath(file string) (string, error) {
	if f.available[file] {
		return "/usr/bin/" + file, nil
	}
	return "", errors.New("not found")
}

func (f fakeExecer) Output(name string, args ...string) (string, error) {
	key := name + " " + strings.Join(args, " ")
	r, ok := f.outputs[key]
	if !ok {
		return "", fmt.Errorf("unexpected call: %q", key)
	}
	return r.out, r.err
}

func (f fakeExecer) Glob(pattern string) ([]string, error) {
	return f.glob, nil
}

const nvidiaQuery = "nvidia-smi --query-gpu=driver_version --format=csv,noheader"

func TestSuffix(t *testing.T) {
	tests := []struct {
		name    string
		backend string
		host    flavor.Host
		want    string
	}{
		{"forced cpu", "cpu", flavor.Host{}, ""},
		{"forced cuda", "cuda", flavor.Host{}, "-cuda"},
		{"nvidia driver 580", "", flavor.Host{Nvidia: true, NvidiaDriver: "580.65"}, "-cuda13"},
		{"nvidia driver 570", "", flavor.Host{Nvidia: true, NvidiaDriver: "570.86"}, "-cuda"},
		{"nvidia garbage driver", "", flavor.Host{Nvidia: true, NvidiaDriver: "garbage"}, "-cuda"},
		{"nvidia empty driver", "", flavor.Host{Nvidia: true, NvidiaDriver: ""}, "-cuda"},
		{"amd", "", flavor.Host{Vendor: "amd"}, "-vulkan"},
		{"intel", "", flavor.Host{Vendor: "intel"}, "-intel"},
		{"moore", "", flavor.Host{Vendor: "moore"}, "-musa"},
		{"renderD", "", flavor.Host{RenderD: true}, "-vulkan"},
		{"nothing", "", flavor.Host{}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := flavor.Suffix(tt.backend, tt.host); got != tt.want {
				t.Fatalf("Suffix(%q, %+v) = %q, want %q", tt.backend, tt.host, got, tt.want)
			}
		})
	}
}

func TestProbeNvidia(t *testing.T) {
	e := fakeExecer{
		available: map[string]bool{"nvidia-smi": true},
		outputs: map[string]fakeResult{
			"nvidia-smi -L": {out: "GPU 0: NVIDIA RTX A6000"},
			nvidiaQuery:     {out: "580.65\n"},
		},
	}
	h := flavor.Probe(e)
	if !h.Nvidia || h.NvidiaDriver != "580.65" {
		t.Fatalf("host = %+v", h)
	}
}

func TestProbeNvidiaFirstLineOnly(t *testing.T) {
	e := fakeExecer{
		available: map[string]bool{"nvidia-smi": true},
		outputs: map[string]fakeResult{
			"nvidia-smi -L": {out: "GPU 0\nGPU 1"},
			nvidiaQuery:     {out: "580.65\n570.00\n"},
		},
	}
	h := flavor.Probe(e)
	if h.NvidiaDriver != "580.65" {
		t.Fatalf("driver = %q, want first line", h.NvidiaDriver)
	}
}

func TestProbeNvidiaEmptyDriver(t *testing.T) {
	e := fakeExecer{
		available: map[string]bool{"nvidia-smi": true},
		outputs: map[string]fakeResult{
			"nvidia-smi -L": {out: "GPU 0"},
			nvidiaQuery:     {err: errors.New("query failed")},
		},
	}
	h := flavor.Probe(e)
	if !h.Nvidia || h.NvidiaDriver != "" {
		t.Fatalf("host = %+v, want Nvidia true with empty driver", h)
	}
}

func TestProbeNvidiaListFails(t *testing.T) {
	e := fakeExecer{
		available: map[string]bool{"nvidia-smi": true},
		outputs: map[string]fakeResult{
			"nvidia-smi -L": {err: errors.New("no GPU")},
		},
	}
	if h := flavor.Probe(e); h != (flavor.Host{}) {
		t.Fatalf("host = %+v, want zero", h)
	}
}

func TestProbeVendor(t *testing.T) {
	tests := []struct {
		name string
		line string
		want string
	}{
		{"amd", "01:00.0 VGA compatible controller [0300]: Advanced Micro Devices, Inc. [AMD] Navi", "amd"},
		{"intel", "00:02.0 VGA compatible controller [0300]: Intel Corporation TigerLake", "intel"},
		{"moore", "02:00.0 3D controller [0302]: Shanghai Moore Threads MT-1", "moore"},
		{"threads", "02:00.0 3D controller [0302]: Threads Corporation GPU", "threads"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := fakeExecer{
				available: map[string]bool{"lspci": true},
				outputs:   map[string]fakeResult{"lspci -nn": {out: tt.line}},
			}
			if h := flavor.Probe(e); h.Vendor != tt.want {
				t.Fatalf("vendor = %q, want %q", h.Vendor, tt.want)
			}
		})
	}
}

func TestProbeFiltersNonDisplayLines(t *testing.T) {
	// The Host bridge line mentions Intel but is not a display device;
	// only the AMD VGA line should count.
	out := "00:00.0 Host bridge [0600]: Intel Corporation 12th Gen Core Processor Host Bridge\n" +
		"01:00.0 VGA compatible controller [0300]: Advanced Micro Devices, Inc. [AMD] Navi\n"
	e := fakeExecer{
		available: map[string]bool{"lspci": true},
		outputs:   map[string]fakeResult{"lspci -nn": {out: out}},
	}
	if h := flavor.Probe(e); h.Vendor != "amd" {
		t.Fatalf("vendor = %q, want amd", h.Vendor)
	}
}

func TestProbeAmdBeatsIntel(t *testing.T) {
	out := "00:02.0 VGA compatible controller [0300]: Intel Corporation TigerLake\n" +
		"01:00.0 VGA compatible controller [0300]: Advanced Micro Devices, Inc. [AMD] Navi\n"
	e := fakeExecer{
		available: map[string]bool{"lspci": true},
		outputs:   map[string]fakeResult{"lspci -nn": {out: out}},
	}
	if h := flavor.Probe(e); h.Vendor != "amd" {
		t.Fatalf("vendor = %q, want amd", h.Vendor)
	}
}

func TestProbeRenderD(t *testing.T) {
	e := fakeExecer{glob: []string{"/dev/dri/renderD128"}}
	if h := flavor.Probe(e); !h.RenderD {
		t.Fatalf("host = %+v, want RenderD true", h)
	}
}

func TestProbeNothing(t *testing.T) {
	if h := flavor.Probe(fakeExecer{}); h != (flavor.Host{}) {
		t.Fatalf("host = %+v, want zero", h)
	}
}