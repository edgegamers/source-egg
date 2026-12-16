package egg

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

func (e *Egg) command(p Prepared) (*exec.Cmd, error) {
	args := p.Args
	if len(args) == 0 {
		return nil, errors.New("empty launch command")
	}
	_, binary, err := p.Profile.Engine(e.Config.Arch)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(e.Config.Dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	if e.Config.GDBDebugPort == 0 && strings.TrimSpace(e.Config.CustomParams) == "" {
		if err = e.engineTarget(root, strings.TrimPrefix(args[0], "./")); err != nil {
			return nil, err
		}
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = e.Config.Dir
		return cmd, nil
	}
	if port := e.Config.GDBDebugPort; port < 0 || port > 65535 || port == e.Config.Port {
		return nil, errors.New("invalid debug port")
	}
	debugger := ""
	if e.Config.GDBDebugPort != 0 {
		debugger, err = exec.LookPath("gdbserver")
		if err != nil {
			return nil, errors.New("GDB_DEBUG_PORT requires gdbserver in the runtime image")
		}
	}
	// Never fall back to the other architecture: 32-bit add-ons cannot load
	// into srcds_linux64, and the reverse.
	if err = e.engineTarget(root, binary); err != nil {
		return nil, err
	}
	binary = "./" + binary
	cmd := exec.Command(binary, args[1:]...)
	if debugger != "" {
		debugArgs := []string{"--once", "0.0.0.0:" + strconv.Itoa(e.Config.GDBDebugPort), binary}
		cmd = exec.Command(debugger, append(debugArgs, args[1:]...)...)
	}
	cmd.Dir = e.Config.Dir
	// Direct execution preserves quoted custom argv across Valve wrappers and
	// gives gdbserver an ELF inferior. Supply the wrapper's library search paths.
	libs := []string{e.Config.Dir}
	if strings.HasSuffix(binary, "64") {
		libs = append(libs, filepath.Join(e.Config.Dir, "bin/linux64"), filepath.Join(e.Config.Dir, p.Profile.Dir, "bin/linux64"))
	}
	libs = append(libs, filepath.Join(e.Config.Dir, "bin"), filepath.Join(e.Config.Dir, p.Profile.Dir, "bin"))
	if previous := os.Getenv("LD_LIBRARY_PATH"); previous != "" {
		libs = append(libs, previous)
	}
	cmd.Env = append(os.Environ(), "LD_LIBRARY_PATH="+strings.Join(libs, ":"))
	return cmd, nil
}

func (e *Egg) engineTarget(root *os.Root, name string) error {
	arch := e.Config.Arch
	if arch == "" {
		arch = "auto"
	}
	st, err := root.Stat(name)
	if os.IsNotExist(err) {
		return fmt.Errorf("engine target %s is missing for SOURCE_ARCH=%s", name, arch)
	}
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() || st.Mode().Perm()&0111 == 0 {
		return fmt.Errorf("engine target %s is not executable", name)
	}
	return nil
}
