package config

import "testing"

func TestRejectsInvalidMode(t *testing.T) {
	t.Setenv("SAAS_MODE", "mixed")
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("JWT_SECRET", "12345678901234567890123456789012")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid mode error")
	}
}

func TestLoadsIndividualMode(t *testing.T) {
	t.Setenv("SAAS_MODE", "individual")
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("JWT_SECRET", "12345678901234567890123456789012")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Mode != "individual" {
		t.Fatalf("unexpected mode: %s", cfg.Mode)
	}
}
