package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

var errUnsafeInstall = errors.New("unsafe CLI installation")

type installation struct {
	home, exe string
	uid       int
	running   os.FileInfo
}

func runningInstallation() installation {
	exe, err := os.Executable()
	if err != nil || os.Getuid() != os.Geteuid() || os.Getgid() != os.Getegid() {
		return installation{}
	}
	path := exe
	if runtime.GOOS == "linux" {
		path = "/proc/self/exe"
	}
	info, _ := os.Stat(path)
	return installation{os.Getenv("HOME"), exe, os.Geteuid(), info}
}

func owned(info os.FileInfo, uid int) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == uid && info.Mode().Perm()&0022 == 0
}

func safeTarget(root *os.Root, uid int) (os.FileInfo, error) {
	info, err := root.Lstat("gateproof")
	if err != nil || !info.Mode().IsRegular() || !owned(info, uid) || info.Mode().Perm()&0300 != 0300 ||
		info.Sys().(*syscall.Stat_t).Nlink != 1 {
		return nil, errUnsafeInstall
	}
	return info, nil
}

func (i installation) replace(ctx context.Context, client *http.Client, tag string, rename func(*os.Root, string, string) error) error {
	dir := filepath.Join(i.home, ".local", "bin")
	if i.uid <= 0 || i.running == nil || !filepath.IsAbs(i.home) || i.exe != filepath.Join(dir, "gateproof") {
		return errUnsafeInstall
	}
	home, err := os.OpenRoot(i.home)
	if err != nil {
		return errUnsafeInstall
	}
	defer func() { _ = home.Close() }()
	for _, path := range []string{".", ".local", ".local/bin"} {
		info, err := home.Lstat(path)
		if err != nil || !info.IsDir() || !owned(info, i.uid) {
			return errUnsafeInstall
		}
	}
	root, err := home.OpenRoot(".local/bin")
	if err != nil {
		return errUnsafeInstall
	}
	defer func() { _ = root.Close() }()
	// Lock the directory inode so the lock survives replacement of the binary.
	parent, err := root.Open(".")
	if err != nil {
		return errUnsafeInstall
	}
	defer func() { _ = parent.Close() }()
	if unix.Flock(int(parent.Fd()), unix.LOCK_EX|unix.LOCK_NB) != nil {
		return errUnsafeInstall
	}
	folder, err := parent.Stat()
	if err != nil || !owned(folder, i.uid) || folder.Mode().Perm()&0300 != 0300 {
		return errUnsafeInstall
	}
	original, err := safeTarget(root, i.uid)
	if err != nil || !os.SameFile(original, i.running) {
		return errUnsafeInstall
	}

	asset := "gateproof_" + runtime.GOOS + "_" + runtime.GOARCH
	base := "https://github.com/" + releaseRepo + "/releases/download/" + tag + "/"
	digest, err := releaseDigest(ctx, client, base, asset)
	if err != nil {
		return err
	}
	name := ".gateproof-" + rand.Text()
	stage, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer func() { _ = root.Remove(name) }()
	err = downloadVerified(ctx, client, base+asset, digest, stage)
	closeErr := stage.Close()
	if err != nil || closeErr != nil {
		return errors.Join(err, closeErr)
	}
	now, err := safeTarget(root, i.uid)
	if err != nil || !os.SameFile(original, now) || now.Size() != original.Size() || !now.ModTime().Equal(original.ModTime()) {
		return errUnsafeInstall
	}
	currentDir, err := home.Lstat(".local/bin")
	if err != nil || !os.SameFile(folder, currentDir) || !owned(currentDir, i.uid) {
		return errUnsafeInstall
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return rename(root, name, "gateproof")
}

func releaseDigest(ctx context.Context, client *http.Client, base, asset string) (string, error) {
	resp, err := fetch(ctx, client, base+"SHA256SUMS")
	if err != nil {
		return "", err
	}
	data, err := readSmall(resp, 64<<10)
	if err != nil {
		return "", err
	}
	digest := ""
	for line := range strings.SplitSeq(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[1] != asset {
			continue
		}
		decoded, err := hex.DecodeString(fields[0])
		if len(fields) != 2 || digest != "" || err != nil || len(decoded) != sha256.Size {
			return "", errors.New("invalid checksum entry")
		}
		digest = strings.ToLower(fields[0])
	}
	if digest == "" {
		return "", errors.New("missing checksum")
	}
	return digest, nil
}

func downloadVerified(ctx context.Context, client *http.Client, url, digest string, stage *os.File) error {
	resp, err := fetch(ctx, client, url)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	const max = 128 << 20
	hash := sha256.New()
	n, err := io.Copy(io.MultiWriter(stage, hash), io.LimitReader(resp.Body, max+1))
	if err != nil {
		return err
	}
	if n == 0 || n > max || fmt.Sprintf("%x", hash.Sum(nil)) != digest {
		return errors.New("invalid release binary")
	}
	if err := stage.Sync(); err != nil {
		return err
	}
	return stage.Chmod(0755)
}
