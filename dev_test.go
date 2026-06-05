package main

import "testing"

func TestPortBindingsPublish(t *testing.T) {
	raw := `{"5432/tcp":[{"HostIp":"127.0.0.1","HostPort":"5432"}]}`
	published, err := portBindingsPublish(raw, "5432/tcp", "5432")
	if err != nil {
		t.Fatal(err)
	}
	if !published {
		t.Fatal("expected PostgreSQL port to be published")
	}
}

func TestPortBindingsPublishRejectsDifferentHostPort(t *testing.T) {
	raw := `{"5432/tcp":[{"HostIp":"127.0.0.1","HostPort":"15432"}]}`
	published, err := portBindingsPublish(raw, "5432/tcp", "5432")
	if err != nil {
		t.Fatal(err)
	}
	if published {
		t.Fatal("did not expect PostgreSQL port to be published on 5432")
	}
}

func TestAcruxRuntimePortsDeduplicatesConfiguredPorts(t *testing.T) {
	ports := acruxRuntimePorts(map[string]string{
		"API_PORT":        "8080",
		"BACKEND_PORT":    "8081",
		"FRONTEND_PORT":   "4173",
		"FACIAL_API_PORT": "8090",
	})
	expected := []string{"8080", "5173", "8090", "8081", "4173"}
	if len(ports) != len(expected) {
		t.Fatalf("expected %d ports, got %d: %v", len(expected), len(ports), ports)
	}
	for i := range expected {
		if ports[i] != expected[i] {
			t.Fatalf("expected ports %v, got %v", expected, ports)
		}
	}
}
