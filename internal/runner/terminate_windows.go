//go:build windows

package runner

import "os"

func terminate(p *os.Process) error {
	return p.Kill()
}
