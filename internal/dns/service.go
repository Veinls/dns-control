package dns

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var (
	ErrInvalidIP     = errors.New("invalid DNS server IP address")
	ErrAlreadyExists = errors.New("DNS server already exists")
	ErrNotFound      = errors.New("DNS server not found")
)

type Service interface {
	List(ctx context.Context) ([]string, error)
	Add(ctx context.Context, server string) error
	Remove(ctx context.Context, server string) error
}

type FileService struct {
	path string
	mu   sync.Mutex
}

func NewFileService(path string) *FileService {
	return &FileService{path: path}
}

func (s *FileService) List(ctx context.Context) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	state, err := readState(s.path)
	if err != nil {
		return nil, err
	}

	servers := make([]string, 0, len(state.servers))
	for _, server := range state.servers {
		servers = append(servers, server.value)
	}

	return servers, nil
}

func (s *FileService) Add(ctx context.Context, server string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	addr, err := parseServer(server)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	state, err := readState(s.path)
	if err != nil {
		return err
	}

	for _, existing := range state.servers {
		if existing.value == addr {
			return ErrAlreadyExists
		}
	}

	state.lines = append(state.lines, resolvLine{
		raw:      "nameserver " + addr,
		server:   addr,
		isServer: true,
	})

	return writeState(s.path, state)
}

func (s *FileService) Remove(ctx context.Context, server string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	addr, err := parseServer(server)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	state, err := readState(s.path)
	if err != nil {
		return err
	}

	removed := false
	lines := make([]resolvLine, 0, len(state.lines))
	for _, line := range state.lines {
		if line.isServer && line.server == addr {
			removed = true
			continue
		}

		lines = append(lines, line)
	}

	if !removed {
		return ErrNotFound
	}

	state.lines = lines
	return writeState(s.path, state)
}

type resolvState struct {
	lines   []resolvLine
	servers []serverLine
}

type resolvLine struct {
	raw      string
	server   string
	isServer bool
}

type serverLine struct {
	value string
}

func readState(path string) (resolvState, error) {
	file, err := os.Open(path)
	if err != nil {
		return resolvState{}, fmt.Errorf("read resolv.conf: %w", err)
	}
	defer file.Close()

	var state resolvState
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		raw := scanner.Text()
		line := parseLine(raw)
		state.lines = append(state.lines, line)
		if line.isServer {
			state.servers = append(state.servers, serverLine{value: line.server})
		}
	}

	if err := scanner.Err(); err != nil {
		return resolvState{}, fmt.Errorf("scan resolv.conf: %w", err)
	}

	return state, nil
}

func parseLine(raw string) resolvLine {
	fields := strings.Fields(raw)
	if len(fields) < 2 || fields[0] != "nameserver" {
		return resolvLine{raw: raw}
	}

	addr := net.ParseIP(fields[1])
	if addr == nil {
		return resolvLine{raw: raw}
	}

	return resolvLine{
		raw:      raw,
		server:   normalizeIP(addr),
		isServer: true,
	}
}

func writeState(path string, state resolvState) error {
	content := buildContent(state.lines)
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("stat resolv.conf: %w", err)
	}

	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".resolv.conf-*")
	if err != nil {
		return fmt.Errorf("create temporary resolv.conf: %w", err)
	}
	tmpPath := tmp.Name()

	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.WriteString(content); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temporary resolv.conf: %w", err)
	}

	if err := tmp.Chmod(info.Mode().Perm()); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("set temporary resolv.conf permissions: %w", err)
	}

	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temporary resolv.conf: %w", err)
	}

	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("replace resolv.conf: %w", err)
	}

	cleanup = false
	return nil
}

func buildContent(lines []resolvLine) string {
	if len(lines) == 0 {
		return ""
	}

	var builder strings.Builder
	for _, line := range lines {
		builder.WriteString(line.raw)
		builder.WriteByte('\n')
	}

	return builder.String()
}

func parseServer(server string) (string, error) {
	addr := net.ParseIP(strings.TrimSpace(server))
	if addr == nil {
		return "", ErrInvalidIP
	}

	return normalizeIP(addr), nil
}

func normalizeIP(addr net.IP) string {
	if ipv4 := addr.To4(); ipv4 != nil {
		return ipv4.String()
	}

	return addr.String()
}
