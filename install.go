package main

import (
	"errors"
	"fmt"

	"netproof/internal/winsetup"
)

// setup installs for the current user, not in Program Files: NetProof must be
// able to replace its own file when it updates, without asking for permission.
var setup = winsetup.Program{Name: "NetProof", Desc: "Network speed, latency and jitter tester", PerUser: true}

// installState tells the page what to offer: "" (nothing), "portable" or "installed".
func installState() string {
	switch {
	case !winsetup.Supported:
		return ""
	case setup.Running():
		return "installed"
	}
	return "portable"
}

// install copies NetProof to the user's programs folder, adds the shortcuts
// and carries on from there.
func (a *App) install(desktop bool) error {
	a.mu.Lock()
	busy := a.test.Running
	a.mu.Unlock()
	if busy {
		return errors.New("wait until the test has finished")
	}
	if setup.Running() {
		return errors.New("NetProof is already installed")
	}
	err := setup.InstallFiles(desktop)
	var noLink *winsetup.ShortcutError
	if err != nil && !errors.As(err, &noLink) {
		return err
	}
	if err != nil {
		fmt.Println("Installed, but", err)
	}
	fmt.Println("NetProof is installed in", setup.Exe())
	go func() {
		if err := a.continueAs(setup.Exe()); err != nil {
			fmt.Println("Could not start the installed copy:", err)
		}
	}()
	return nil
}
