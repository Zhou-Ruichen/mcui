package mita

import (
	"errors"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/hurried9326/mcui/pkg/proto"
)

func TestSocketPreparationOnlyBeforeLaunch(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux socket account")
	}
	d := NewManagedDriver(t.TempDir())
	if d.prepareSocket == nil {
		t.Fatal("managed driver did not enable socket preparation")
	}
	calls := 0
	missing := errors.New("cannot create mita system user")
	d.prepareSocket = func() error { calls++; return missing }
	if err := os.MkdirAll(d.dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(d.bin(), nil, 0600); err != nil {
		t.Fatal(err)
	}
	d.state = proto.CoreStopped
	if err := d.Start(t.Context()); err == nil || calls != 0 {
		t.Fatal("unconfigured start should not provision accounts")
	}
	if err := os.WriteFile(d.lkg(), []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := d.RestoreLKG(t.Context()); !errors.Is(err, missing) || calls != 1 {
		t.Fatalf("restore: %v, calls=%d", err, calls)
	}
	if got := d.Status(); got.State != proto.CoreError || got.ErrorMsg != missing.Error() {
		t.Fatalf("restore status: %+v", got)
	}
	if err := d.Start(t.Context()); !errors.Is(err, missing) || calls != 2 {
		t.Fatalf("retry: %v, calls=%d", err, calls)
	}
}

func TestStartupErrorUsesOnlyCurrentProcessAndSafeHints(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires a POSIX shell")
	}
	d := NewDriver(t.TempDir())
	if err := os.MkdirAll(d.dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(d.cfg(), []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ line, want string }{
		{"update server unix domain socket permission failed: user: unknown user mita", "missing mita system user"},
		{"update server unix domain socket permission failed: operation not permitted", "CHOWN"},
		{"unrecognized failure", "check core logs"},
	} {
		script := "#!/bin/sh\necho 'FATAL " + tc.line + " password=private' >&2\nexit 1\n"
		if err := os.WriteFile(d.bin(), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
		err := d.Start(t.Context())
		if err == nil || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "exit status 1") || strings.Contains(err.Error(), "private") {
			t.Fatalf("unexpected startup failure: %v", err)
		}
		if got := d.Status(); got.State != proto.CoreError || got.ErrorMsg != err.Error() {
			t.Fatalf("status: %+v", got)
		}
	}
}
