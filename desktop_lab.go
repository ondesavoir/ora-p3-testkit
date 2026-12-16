package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const desktopBundle = "ora-space.codeagent-v0.7.2-p3.2.orax"
const packageHash = "30c5ef9bcf736dafa4acd15919e23167e5a4dd64a84a786e1d3b907d706b0536"

func desktopProfile(root string) ([]string, error) {
	home := filepath.Join(root, "home")
	data := filepath.Join(root, "desktop")
	config := filepath.Join(home, ".cac")
	for _, dir := range []string{root, home, config, data, filepath.Join(root, "workspace")} {
		if e := os.MkdirAll(dir, 0700); e != nil {
			return nil, e
		}
		fi, e := os.Lstat(dir)
		if e != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("profile")
		}
	}
	name := filepath.Join(config, "settings.json")
	const expected = `{"enterprise":{"apiKey":"fixture-only"}}`
	f, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err == nil {
		_, err = f.WriteString(expected)
		closeErr := f.Close()
		if err != nil || closeErr != nil {
			return nil, fmt.Errorf("write")
		}
	} else if !os.IsExist(err) {
		return nil, err
	}
	b, err := os.ReadFile(name)
	if err != nil || string(b) != expected {
		return nil, fmt.Errorf("profile changed")
	}
	if _, err := os.Lstat(filepath.Join(config, ".credentials.json")); !os.IsNotExist(err) {
		return nil, fmt.Errorf("unexpected login")
	}
	env := []string{"HOME=" + home, "USERPROFILE=" + home, "ORA_DATA_DIR=" + data, "ORA_CODEAGENT_POLICY_URL=" + labOrigin, "WEBVIEW2_USER_DATA_FOLDER=" + filepath.Join(root, "webview"), "NO_PROXY=localhost,127.0.0.1,::1", "HTTP_PROXY=http://127.0.0.1:1", "HTTPS_PROXY=http://127.0.0.1:1"}
	for _, k := range []string{"PATH", "SystemRoot", "WINDIR", "ComSpec", "PATHEXT", "TEMP", "TMP", "OS", "PROCESSOR_ARCHITECTURE", "NUMBER_OF_PROCESSORS", "ProgramFiles", "ProgramFiles(x86)", "ProgramData", "CommonProgramFiles", "SystemDrive", "PUBLIC", "USERNAME", "USERDOMAIN"} {
		if v := os.Getenv(k); v != "" {
			env = append(env, k+"="+v)
		}
	}
	for _, k := range []string{"APPDATA", "LOCALAPPDATA"} {
		dir := filepath.Join(root, k)
		if e := os.MkdirAll(dir, 0700); e != nil {
			return nil, e
		}
		env = append(env, k+"="+dir)
	}
	return env, nil
}

func desktopLab(exe string) bool {
	if exe == "" {
		exe = load().Desktop
	}
	if !filepath.IsAbs(exe) || !strings.EqualFold(filepath.Ext(exe), ".exe") || !isFile(exe) {
		fmt.Println("DESKTOP FAIL EXE_PATH")
		return false
	}
	b, e := os.ReadFile(desktopBundle)
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != packageHash {
		fmt.Println("DESKTOP FAIL PACKAGE")
		return false
	}
	if !labPolicy() {
		return false
	}
	cache, e := os.UserCacheDir()
	if e != nil || !filepath.IsAbs(cache) {
		return false
	}
	root := filepath.Join(cache, "ora-p3-testkit", "desktop-p32")
	env, e := desktopProfile(root)
	if e != nil {
		fmt.Println("DESKTOP FAIL PROFILE")
		return false
	}
	cmd := exec.Command(exe)
	cmd.Env = env
	cmd.Dir = filepath.Join(root, "workspace")
	fmt.Println("DESKTOP START mock=1 profile=desktop-p32")
	if cmd.Run() != nil {
		fmt.Println("DESKTOP FAIL PROCESS")
		return false
	}
	fmt.Println("DESKTOP EXIT")
	return true
}
