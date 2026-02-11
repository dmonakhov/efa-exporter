package config

import "testing"

func TestShouldExportAll(t *testing.T) {
	cfg := New(9101, "/metrics", "", "", "", 0, false, false, false)

	// Empty include list should export all
	if !cfg.ShouldExport("tx_bytes") {
		t.Error("expected tx_bytes to be exported with empty include list")
	}
	if !cfg.ShouldExport("any_counter") {
		t.Error("expected any_counter to be exported with empty include list")
	}
}

func TestShouldExportIncludeOnly(t *testing.T) {
	cfg := New(9101, "/metrics", "", "tx_bytes,rx_bytes", "", 0, false, false, false)

	if !cfg.ShouldExport("tx_bytes") {
		t.Error("expected tx_bytes to be exported")
	}
	if !cfg.ShouldExport("rx_bytes") {
		t.Error("expected rx_bytes to be exported")
	}
	if cfg.ShouldExport("tx_pkts") {
		t.Error("expected tx_pkts NOT to be exported")
	}
}

func TestShouldExportExclude(t *testing.T) {
	cfg := New(9101, "/metrics", "", "", "lifespan", 0, false, false, false)

	if !cfg.ShouldExport("tx_bytes") {
		t.Error("expected tx_bytes to be exported")
	}
	if cfg.ShouldExport("lifespan") {
		t.Error("expected lifespan NOT to be exported")
	}
}

func TestShouldExportIncludeAndExclude(t *testing.T) {
	// Include tx_bytes,rx_bytes,lifespan but exclude lifespan
	cfg := New(9101, "/metrics", "", "tx_bytes,rx_bytes,lifespan", "lifespan", 0, false, false, false)

	if !cfg.ShouldExport("tx_bytes") {
		t.Error("expected tx_bytes to be exported")
	}
	if !cfg.ShouldExport("rx_bytes") {
		t.Error("expected rx_bytes to be exported")
	}
	// Exclude takes precedence
	if cfg.ShouldExport("lifespan") {
		t.Error("expected lifespan NOT to be exported (exclude takes precedence)")
	}
	if cfg.ShouldExport("tx_pkts") {
		t.Error("expected tx_pkts NOT to be exported (not in include list)")
	}
}

func TestIncludeWithSpaces(t *testing.T) {
	cfg := New(9101, "/metrics", "", " tx_bytes , rx_bytes ", "", 0, false, false, false)

	if len(cfg.Include) != 2 {
		t.Errorf("expected 2 items in include list, got %d", len(cfg.Include))
	}
	if !cfg.ShouldExport("tx_bytes") {
		t.Error("expected tx_bytes to be exported (trimmed)")
	}
	if !cfg.ShouldExport("rx_bytes") {
		t.Error("expected rx_bytes to be exported (trimmed)")
	}
}
