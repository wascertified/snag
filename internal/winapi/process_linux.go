//go:build linux

package winapi

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type Proc struct {
	PID  int
	PPID int
	Name string
}

func Processes() []Proc {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	var out []Proc
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
		if err != nil {
			continue
		}
		s := string(b)
		lp := strings.IndexByte(s, '(')
		rp := strings.LastIndexByte(s, ')')
		if lp < 0 || rp <= lp || rp+2 >= len(s) {
			continue
		}
		name := s[lp+1 : rp]
		fields := strings.Fields(s[rp+2:])
		ppid := 0
		if len(fields) >= 2 {
			ppid, _ = strconv.Atoi(fields[1])
		}
		out = append(out, Proc{PID: pid, PPID: ppid, Name: name})
	}
	return out
}

func RootProcess(names ...string) int {
	want := map[string]bool{}
	for _, n := range names {
		lower := strings.ToLower(n)
		want[lower] = true
		want[strings.TrimSuffix(lower, ".exe")] = true
	}
	procs := Processes()
	byPID := make(map[int]Proc, len(procs))
	for _, p := range procs {
		byPID[p.PID] = p
	}
	for _, p := range procs {
		if !want[strings.ToLower(p.Name)] {
			continue
		}
		parent, ok := byPID[p.PPID]
		if !ok || !want[strings.ToLower(parent.Name)] {
			return p.PID
		}
	}
	return 0
}

func machineKey() []byte {
	id, err := os.ReadFile("/etc/machine-id")
	if err != nil || len(strings.TrimSpace(string(id))) == 0 {
		host, _ := os.Hostname()
		id = []byte("snag-fallback-" + host)
	}
	sum := sha256.Sum256(append([]byte("snag-key:"), id...))
	return sum[:]
}

func Protect(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	block, err := aes.NewCipher(machineKey())
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return "v1:" + base64.StdEncoding.EncodeToString(sealed), nil
}

func Unprotect(stored string) (string, error) {
	if stored == "" {
		return "", nil
	}
	raw, ok := strings.CutPrefix(stored, "v1:")
	if !ok {
		return "", errors.New("unsupported key format")
	}
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(machineKey())
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	ns := gcm.NonceSize()
	if len(data) < ns {
		return "", errors.New("corrupt protected value")
	}
	plain, err := gcm.Open(nil, data[:ns], data[ns:], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}
