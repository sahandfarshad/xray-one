package main

import (
	"net"
	"strconv"
	"testing"
)

func testApp(t *testing.T) *App {
	t.Helper()
	st, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return &App{store: st}
}

func busyPort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	return l.Addr().(*net.TCPAddr).Port
}

// A pre-armed method whose saved port is taken moves to a free port when no
// middle server is on it, instead of failing every tunnel change.
func TestArmPortMovesWhenUnused(t *testing.T) {
	a := testApp(t)
	root := NewOMap()
	root.Set("inbounds", []any{})
	p := busyPort(t)
	saved := 0
	got, err := a.armPort(root, "XHTTP", tunnelMethodXHTTP, []TunnelServer{{Method: tunnelMethodKCP}}, p,
		func(n int) { saved = n }, tunnelTagXH)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == p || got == 0 || saved != got {
		t.Fatalf("port not moved: got %d saved %d busy %d", got, saved, p)
	}
}

// The same busy port is a hard error while a middle server uses the method.
func TestArmPortErrorsWhenActive(t *testing.T) {
	a := testApp(t)
	root := NewOMap()
	root.Set("inbounds", []any{})
	p := busyPort(t)
	_, err := a.armPort(root, "XHTTP", tunnelMethodXHTTP, []TunnelServer{{Method: tunnelMethodXHTTP}}, p,
		func(int) {}, tunnelTagXH)
	if err == nil {
		t.Fatal("expected an error for a busy port of a method in use")
	}
}

// A port held by our own tunnel inbound is kept.
func TestArmPortKeepsOwn(t *testing.T) {
	a := testApp(t)
	root := NewOMap()
	p := busyPort(t)
	root.Set("inbounds", []any{om("tag", tunnelTagXH, "port", strconv.Itoa(p))})
	got, err := a.armPort(root, "XHTTP", tunnelMethodXHTTP, nil, p, func(int) {}, tunnelTagXH)
	if err != nil || got != p {
		t.Fatalf("own port not kept: got %d err %v", got, err)
	}
}
