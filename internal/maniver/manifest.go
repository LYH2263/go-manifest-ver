package maniver

import (
	"os"
	"path/filepath"
)

// Install writes version file and updates CURRENT pointer atomically.
func Install(dir string, version int, payload []byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	name := filepath.Join(dir, "MANIFEST-"+itoa(version))
	tmp := name + ".tmp"
	if err := os.WriteFile(tmp, payload, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, name); err != nil {
		return err
	}
	cur := filepath.Join(dir, "CURRENT")
	ctmp := cur + ".tmp"
	if err := os.WriteFile(ctmp, []byte(filepath.Base(name)+"\n"), 0o644); err != nil {
		return err
	}
	return os.Rename(ctmp, cur)
}

func Current(dir string) (string, error) {
	b, err := os.ReadFile(filepath.Join(dir, "CURRENT"))
	if err != nil {
		return "", err
	}
	return string(trimNL(b)), nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var d [16]byte
	i := len(d)
	for n > 0 {
		i--
		d[i] = byte('0' + n%10)
		n /= 10
	}
	return string(d[i:])
}

func trimNL(b []byte) []byte {
	for len(b) > 0 && (b[len(b)-1] == '\n' || b[len(b)-1] == '\r') {
		b = b[:len(b)-1]
	}
	return b
}
