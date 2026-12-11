// Package flavor picks the llama.cpp server image tag suffix that best
// suits the host GPU.
package flavor

import (
	"strconv"
	"strings"
)

// Host describes what was observed about the host's GPU.
type Host struct {
	// Nvidia is true when nvidia-smi -L succeeded.
	Nvidia bool
	// NvidiaDriver is the first line of the driver-version query; "" when
	// the query failed even though a GPU is present.
	NvidiaDriver string
	// Vendor is "amd", "intel", "moore", "threads", or "".
	Vendor string
	// RenderD is true when /dev/dri/renderD* exists.
	RenderD bool
}

// Execer runs host commands; Probe uses it so tests can inject fake output.
type Execer interface {
	LookPath(file string) (string, error)
	Output(name string, args ...string) (string, error)
	Glob(pattern string) ([]string, error)
}

// Probe observes the host GPU, mirroring the bash script's order:
// nvidia-smi, then lspci, then /dev/dri/renderD*. Failures degrade to
// the zero value — Probe never errors.
func Probe(e Execer) Host {
	var h Host
	if _, err := e.LookPath("nvidia-smi"); err == nil {
		if _, err := e.Output("nvidia-smi", "-L"); err == nil {
			h.Nvidia = true
			if out, err := e.Output("nvidia-smi", "--query-gpu=driver_version", "--format=csv,noheader"); err == nil {
				h.NvidiaDriver = firstLine(out)
			}
		}
	}
	if h.Nvidia {
		return h
	}
	if _, err := e.LookPath("lspci"); err == nil {
		if out, err := e.Output("lspci", "-nn"); err == nil {
			h.Vendor = vendorOf(out)
		}
	}
	if h.Vendor == "" {
		if matches, err := e.Glob("/dev/dri/renderD*"); err == nil && len(matches) > 0 {
			h.RenderD = true
		}
	}
	return h
}

// vendorOf picks the display vendor from lspci output. Only lines that
// look like display devices (vga/3d/display) count. Precedence:
// AMD > Intel > Moore > Threads (bash checked AMD first; its threads
// pattern was anchored to line start and effectively dead — matching
// anywhere is accepted).
func vendorOf(out string) string {
	var blob strings.Builder
	for _, line := range strings.Split(out, "\n") {
		l := strings.ToLower(line)
		if strings.Contains(l, "vga") || strings.Contains(l, "3d") || strings.Contains(l, "display") {
			blob.WriteString(line)
			blob.WriteString("\n")
		}
	}
	text := strings.ToLower(blob.String())
	switch {
	case strings.Contains(text, "amd"):
		return "amd"
	case strings.Contains(text, "intel"):
		return "intel"
	case strings.Contains(text, "moore"):
		return "moore"
	case strings.Contains(text, "threads"):
		return "threads"
	}
	return ""
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// Suffix returns the llama.cpp image tag suffix for the chosen backend:
// "-cuda13", "-cuda", "-vulkan", "-intel", "-musa", or "" (CPU). Priority:
// forced backend > NVIDIA > vendor > renderD, matching the bash script.
func Suffix(backend string, host Host) string {
	if backend != "" {
		if backend == "cpu" {
			return ""
		}
		return "-" + backend
	}
	if host.Nvidia {
		major := host.NvidiaDriver
		if i := strings.Index(major, "."); i >= 0 {
			major = major[:i]
		}
		if n, err := strconv.Atoi(major); err == nil && n >= 580 {
			return "-cuda13"
		}
		return "-cuda"
	}
	switch host.Vendor {
	case "amd":
		return "-vulkan"
	case "intel":
		return "-intel"
	case "moore", "threads":
		return "-musa"
	}
	if host.RenderD {
		return "-vulkan"
	}
	return ""
}