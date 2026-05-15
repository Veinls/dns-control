package dns

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestFileServiceAddValidDNS(t *testing.T) {
	path := writeTempResolv(t, "# generated\noptions timeout:2\n")
	service := NewFileService(path)

	if err := service.Add(context.Background(), "8.8.8.8"); err != nil {
		t.Fatalf("add DNS: %v", err)
	}

	servers, err := service.List(context.Background())
	if err != nil {
		t.Fatalf("list DNS: %v", err)
	}

	assertServers(t, servers, []string{"8.8.8.8"})
	assertFileContent(t, path, "# generated\noptions timeout:2\nnameserver 8.8.8.8\n")
}

func TestFileServiceAddInvalidDNS(t *testing.T) {
	path := writeTempResolv(t, "")
	service := NewFileService(path)

	err := service.Add(context.Background(), "not-an-ip")
	if !errors.Is(err, ErrInvalidIP) {
		t.Fatalf("expected ErrInvalidIP, got %v", err)
	}
}

func TestFileServiceAddDuplicateDNS(t *testing.T) {
	path := writeTempResolv(t, "nameserver 1.1.1.1\n")
	service := NewFileService(path)

	err := service.Add(context.Background(), "1.1.1.1")
	if !errors.Is(err, ErrAlreadyExists) {
		t.Fatalf("expected ErrAlreadyExists, got %v", err)
	}
}

func TestFileServiceRemoveDNS(t *testing.T) {
	path := writeTempResolv(t, "# keep me\nnameserver 8.8.8.8\nsearch local\nnameserver 1.1.1.1\n")
	service := NewFileService(path)

	if err := service.Remove(context.Background(), "8.8.8.8"); err != nil {
		t.Fatalf("remove DNS: %v", err)
	}

	servers, err := service.List(context.Background())
	if err != nil {
		t.Fatalf("list DNS: %v", err)
	}

	assertServers(t, servers, []string{"1.1.1.1"})
	assertFileContent(t, path, "# keep me\nsearch local\nnameserver 1.1.1.1\n")
}

func TestFileServiceRemoveMissingDNS(t *testing.T) {
	path := writeTempResolv(t, "nameserver 1.1.1.1\n")
	service := NewFileService(path)

	err := service.Remove(context.Background(), "8.8.8.8")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestFileServiceListDNS(t *testing.T) {
	path := writeTempResolv(t, "# comment\nnameserver 8.8.8.8\nnameserver 2001:4860:4860::8888\noptions edns0\n")
	service := NewFileService(path)

	servers, err := service.List(context.Background())
	if err != nil {
		t.Fatalf("list DNS: %v", err)
	}

	assertServers(t, servers, []string{"8.8.8.8", "2001:4860:4860::8888"})
}

func writeTempResolv(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "resolv.conf")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp resolv.conf: %v", err)
	}

	return path
}

func assertServers(t *testing.T, got, want []string) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("servers length mismatch: got %v, want %v", got, want)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("servers mismatch: got %v, want %v", got, want)
		}
	}
}

func assertFileContent(t *testing.T, path, want string) {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read resolv.conf: %v", err)
	}

	if string(data) != want {
		t.Fatalf("file content mismatch:\ngot:\n%s\nwant:\n%s", string(data), want)
	}
}
