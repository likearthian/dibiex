package app

import (
	"path/filepath"
	"strings"
	"testing"

	"dibiex/internal/database"
)

func TestOptionalBigQueryBillingCap(t *testing.T) {
	a := &App{}
	cfg := database.Config{Engine: database.BigQuery, Project: "billing", MaxBytesBilled: 1 << 30}
	a.editConnection("Warehouse", cfg)
	a.connectionForm.maxBytes = " "
	updated, err := a.formConfig()
	if err != nil || updated.MaxBytesBilled != 0 {
		t.Fatalf("blank cap should clear the saved limit: %d, %v", updated.MaxBytesBilled, err)
	}
	path := filepath.Join(t.TempDir(), "connections.json")
	if err := writeConnections(path, []savedConnection{{Name: "Warehouse", Config: updated}}); err != nil {
		t.Fatal(err)
	}
	saved, err := readConnections(path)
	if err != nil || len(saved) != 1 {
		t.Fatalf("reload connection: %v, %v", saved, err)
	}
	a.editConnection(saved[0].Name, saved[0].Config)
	reopened, err := a.formConfig()
	if err != nil || reopened.MaxBytesBilled != 0 {
		t.Fatalf("reopening settings restored a cap: %d, %v", reopened.MaxBytesBilled, err)
	}
	a.connectionForm.maxBytes = "-1"
	if _, err := a.formConfig(); err == nil {
		t.Fatal("negative billing cap should be rejected")
	}
}

func TestSavedBigQueryBrowserConnectionFailsValidation(t *testing.T) {
	cfg := database.Config{Engine: database.BigQuery, Project: "billing", MaxBytesBilled: 1 << 30, BigQueryAuth: "Browser sign-in"}
	saved := savedConnection{Name: "Warehouse", Config: cfg}
	a := &App{connections: []savedConnection{saved}}
	a.requestConnection(saved, false)
	if a.showConnection || a.busy || !strings.Contains(a.status, "unsupported BigQuery authentication method") {
		t.Fatalf("unsupported connection was not rejected: %q", a.status)
	}
}
