package main

import (
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const mpvHash = "0cdea144d82472c0fa7b74e6184d30cbea123d2bcad9f4f8dec9bded4fccb62a"
const dllName = "libmpv-2.dll"

//go:embed bundle/libmpv-0cdea144d82472c0fa7b74e6184d30cbea123d2bcad9f4f8dec9bded4fccb62a.gz LICENSE LICENSE-MARGIN NOTICE licenses/mpv/*
var bundle embed.FS

func verifiedDLL(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	h := sha256.New()
	_, err = io.Copy(h, f)
	return err == nil && fmt.Sprintf("%x", h.Sum(nil)) == mpvHash
}

// Windows loads DLLs from disk. Keep the verified copy inside the portable
// directory, and never overwrite a user-supplied DLL next to the executable.
func ensureMPV(data string) (string, error) {
	adjacent := filepath.Join(filepath.Dir(data), dllName)
	if verifiedDLL(adjacent) {
		return adjacent, nil
	}
	dir := filepath.Join(data, "runtime", mpvHash[:12])
	dst := filepath.Join(dir, dllName)
	if verifiedDLL(dst) {
		return dst, nil
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	for _, name := range []string{"NOTICE", "LICENSE", "LICENSE-MARGIN", "licenses/mpv/Copyright", "licenses/mpv/LICENSE.GPL", "licenses/mpv/LICENSE.LGPL"} {
		raw, err := bundle.ReadFile(name)
		if err != nil {
			return "", err
		}
		dest := filepath.Join(dir, strings.Replace(name, "licenses/mpv/", "mpv-", 1))
		if _, err := os.Stat(dest); os.IsNotExist(err) {
			if err = os.WriteFile(dest, raw, 0600); err != nil {
				return "", err
			}
		}
	}
	src, err := bundle.Open("bundle/libmpv-" + mpvHash + ".gz")
	if err != nil {
		return "", err
	}
	defer src.Close()
	r, err := gzip.NewReader(src)
	if err != nil {
		return "", err
	}
	defer r.Close()
	tmp, err := os.CreateTemp(dir, "libmpv-*.tmp")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(tmp, h), r)
	closed := tmp.Close()
	if err != nil {
		return "", err
	}
	if closed != nil {
		return "", closed
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != mpvHash {
		return "", fmt.Errorf("内置 libmpv 校验失败")
	}
	if err = os.Rename(tmp.Name(), dst); err != nil && !verifiedDLL(dst) {
		return "", err
	}
	return dst, nil
}
