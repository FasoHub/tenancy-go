package tenancy

import "testing"

func TestInfo(t *testing.T) {
	info := Info()

	if info.Name != "tenancy-go" {
		t.Fatalf("expected package name %q, got %q", "tenancy-go", info.Name)
	}
	if info.PHPReference != "stancl/tenancy" {
		t.Fatalf("expected PHP reference %q, got %q", "stancl/tenancy", info.PHPReference)
	}
	if info.Target != "laravel-go" {
		t.Fatalf("expected target %q, got %q", "laravel-go", info.Target)
	}
	if info.Version == "" {
		t.Fatal("expected non-empty version")
	}
}
