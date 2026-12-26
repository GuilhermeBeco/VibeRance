package main

import (
	"log"
	"os"
	"os/exec"
)

func RunScript(path string) {
	if path == "" {
		return
	}
	cmd := exec.Command(path)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		// fallback: run via /bin/sh
		cmd2 := exec.Command("/bin/sh", path)
		cmd2.Stdout = os.Stdout
		cmd2.Stderr = os.Stderr
		if err2 := cmd2.Run(); err2 != nil {
			log.Printf("script %s failed: %v (fallback: %v)", path, err, err2)
		}
	}
}
