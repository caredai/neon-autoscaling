package core

import (
	"strings"
	"testing"
)

func TestParseSystemMetrics(t *testing.T) {
	content := strings.Join([]string{
		"# TYPE host_load1 gauge",
		"host_load1 0.5",
		"# TYPE host_load5 gauge",
		"host_load5 0.25",
		"# TYPE host_memory_total_bytes gauge",
		"host_memory_total_bytes 4294967296",
		"# TYPE host_memory_available_bytes gauge",
		"host_memory_available_bytes 3221225472",
		"# TYPE host_memory_cached_bytes gauge",
		"host_memory_cached_bytes 1048576",
		"",
	}, "\n")

	var m SystemMetrics
	if err := ParseMetrics(strings.NewReader(content), &m); err != nil {
		t.Fatal(err)
	}
	if m.LoadAverage1Min != 0.5 || m.LoadAverage5Min != 0.25 || m.MemoryCachedBytes != 1048576 {
		t.Errorf("unexpected metrics: %+v", m)
	}
	if want := float64(1<<30 + 100<<20); m.MemoryUsageBytes != want {
		t.Errorf("MemoryUsageBytes = %v, want %v", m.MemoryUsageBytes, want)
	}
}
