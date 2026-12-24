package daemon

import (
	"os/exec"
	"runtime"

	"github.com/charmbracelet/log"
)

func ConfigureProcess(processCmd *exec.Cmd) {
	log.Debug("Configuring daemon process", "platform", runtime.GOOS)
	configureProcess(processCmd)
}
