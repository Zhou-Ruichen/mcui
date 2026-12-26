package mita

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"runtime"
	"time"
)

// NewManagedDriver opts the node Agent into provisioning the local socket
// account. Merely constructing a driver (including in tests) must not do so.
func NewManagedDriver(dataDir string) *Driver {
	d := NewDriver(dataDir)
	if runtime.GOOS == "linux" {
		d.prepareSocket = ensureSocketAccount
	}
	return d
}

// Mita's tarball omits the package post-install script. The daemon looks up
// the UID and primary GID of "mita" before it will serve RPCs. Never change
// an existing account, or delete it on uninstall: it may be shared.
func ensureSocketAccount() error {
	_, err := user.Lookup("mita")
	if err == nil {
		return nil
	}
	if !errors.As(err, new(user.UnknownUserError)) {
		return fmt.Errorf("look up mita socket account: %w", err)
	}
	if os.Geteuid() != 0 {
		return errors.New("missing mita socket account: create the mita system user as root")
	}
	_, err = user.LookupGroup("mita")
	if err != nil && !errors.As(err, new(user.UnknownGroupError)) {
		return fmt.Errorf("look up mita group: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err != nil {
		if err := runAccountTool(ctx, "groupadd", []string{"--system", "mita"}, "addgroup", []string{"-S", "mita"}); err != nil {
			// Another Agent on this host may have just created it.
			if _, lookupErr := user.LookupGroup("mita"); lookupErr != nil {
				return fmt.Errorf("create mita system group: %w", err)
			}
		}
	}
	err = runAccountTool(ctx, "useradd", []string{"--system", "--gid", "mita", "--no-create-home", "--home-dir", "/nonexistent", "--shell", "/usr/sbin/nologin", "mita"},
		"adduser", []string{"-S", "-D", "-H", "-G", "mita", "-h", "/nonexistent", "-s", "/sbin/nologin", "mita"})
	if _, lookupErr := user.Lookup("mita"); lookupErr != nil {
		return fmt.Errorf("create mita socket account (or provision the mita system user manually): %w", errors.Join(err, lookupErr))
	}
	return nil
}

// Only use system tools from trusted paths. Alpine ships BusyBox applets.
func runAccountTool(ctx context.Context, name string, args []string, busybox string, altArgs []string) error {
	path := "/usr/sbin/" + name
	if _, err := os.Stat(path); os.IsNotExist(err) {
		path, args = "/usr/sbin/"+busybox, altArgs
	}
	if err := exec.CommandContext(ctx, path, args...).Run(); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}
