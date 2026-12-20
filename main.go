package main

import (
	"douyin/internal/app"
	"douyin/internal/mpv"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
)

//go:embed resources/icon.png
var icon []byte

func main() {
	debug.SetGCPercent(60)
	debug.SetMemoryLimit(256 << 20)
	exe, err := os.Executable()
	if err == nil {
		dir := filepath.Join(filepath.Dir(exe), "data")
		if len(os.Args) == 2 && os.Args[1] == "--check-libmpv" {
			path, e := ensureMPV(dir)
			if e == nil {
				e = mpv.Check(path)
			}
			if e != nil {
				fmt.Fprintln(os.Stderr, e)
				os.Exit(1)
			}
			fmt.Println(path)
			return
		}
		err = app.Run(dir, icon, strings.Join(os.Args[1:], " "), ensureMPV)
	}
	if err != nil {
		showStartupError(err.Error())
		os.Exit(1)
	}
}
