package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/cyphrme/boz"
	"github.com/cyphrme/coz"
)

var cozBin string

// TestMain builds coz once so the smoke tests can run it as a command.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "coz-test")
	if err != nil {
		panic(err)
	}
	cozBin = filepath.Join(dir, "coz")
	if out, err := exec.Command("go", "build", "-o", cozBin, ".").CombinedOutput(); err != nil {
		panic(string(out))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// run runs coz with args and stdin, returning stdout, stderr, and the exit code.
func run(t *testing.T, stdin []byte, args ...string) ([]byte, string, int) {
	t.Helper()
	cmd := exec.Command(cozBin, args...)
	cmd.Stdin = bytes.NewReader(stdin)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return out.Bytes(), errb.String(), code
}

// check fails the test with the formatted message unless ok is true.
func check(t *testing.T, ok bool, format string, args ...any) {
	t.Helper()
	if !ok {
		t.Fatalf(format, args...)
	}
}

// kind returns the Boz kind byte of b.
func kind(b []byte) byte {
	if len(b) < boz.HeaderSize {
		return 0
	}
	return b[5]
}

// write writes b to name in dir and returns the path.
func write(t *testing.T, dir, name string, b []byte) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestBoz smoke tests coz boz encode, decode, sign, verify, and Boz key files.
func TestBoz(t *testing.T) {
	dir := t.TempDir()
	keyJSON, _, code := run(t, nil, "newkey", "Ed25519")
	check(t, code == 0, "newkey")
	keyPath := write(t, dir, "k.json", keyJSON)

	// encode and decode a key and a coz, from a file and from stdin.
	keyBoz, _, _ := run(t, nil, "boz", "encode", keyPath)
	czJSON, _, _ := run(t, nil, "signpay", `{"msg":"Hi!"}`, keyPath)
	czBoz, _, _ := run(t, czJSON, "boz", "encode", "-")
	keyBozPath := write(t, dir, "k.boz", keyBoz)
	czBozPath := write(t, dir, "c.boz", czBoz)
	for _, tc := range []struct {
		path string
		msg  []byte
		want []byte
		kind byte
	}{
		{keyBozPath, keyBoz, keyJSON, 2},
		{czBozPath, czBoz, czJSON, 1},
	} {
		got, _, _ := run(t, nil, "boz", "decode", tc.path)
		same := bytes.Equal(bytes.TrimSpace(got), bytes.TrimSpace(tc.want))
		check(t, kind(tc.msg) == tc.kind && same, "encode/decode %s: kind %d, %s", tc.path, kind(tc.msg), got)
	}
	got, _, code := run(t, nil, "boz", "verify", czBozPath, keyBozPath)
	check(t, code == 0 && string(got) == "true\n", "verify kind 1: %s %d", got, code)

	// A Boz key file works with existing commands.
	a, _, _ := run(t, nil, "tmb", keyPath)
	b, _, code := run(t, keyBoz, "tmb", "-")
	check(t, code == 0 && bytes.Equal(a, b), "tmb with Boz key: %s", b)

	// sign and verify content and stream messages, with -out.
	content := []byte("hello boz content")
	contentPath := write(t, dir, "f.txt", content)
	for _, tc := range []struct {
		name string
		args []string
		kind byte
	}{
		{"content", []string{"boz", "sign", contentPath, keyPath}, 3},
		{"stream", []string{"boz", "sign", "-stream", contentPath, keyBozPath}, 4},
	} {
		msg, errs, code := run(t, nil, tc.args...)
		check(t, code == 0 && kind(msg) == tc.kind, "%s sign: kind %d, %s", tc.name, kind(msg), errs)
		msgPath := write(t, dir, tc.name+".boz", msg)
		outPath := filepath.Join(dir, tc.name+".out")
		got, _, code := run(t, nil, "boz", "verify", "-out", outPath, msgPath, keyBozPath)
		out, _ := os.ReadFile(outPath)
		check(t, code == 0 && string(got) == "true\n" && bytes.Equal(out, content), "%s verify: %s %d, out %q", tc.name, got, code, out)

		// Tampered content fails and leaves no -out file.
		bad := bytes.Clone(msg)
		bad[bytes.Index(bad, content)] ^= 0xff
		badOut := filepath.Join(dir, tc.name+".badout")
		got, _, code = run(t, nil, "boz", "verify", "-out", badOut, write(t, dir, tc.name+".bad", bad), keyPath)
		_, err := os.Stat(badOut)
		check(t, code == 1 && string(got) == "false\n" && err != nil, "%s tampered: %s %d", tc.name, got, code)
	}

	// A Boz key is not verifiable, and decode of a stdin stream prints its coz.
	_, errs, code := run(t, nil, "boz", "verify", keyBozPath, keyPath)
	check(t, code == 1 && errs != "", "verify key: %d", code)
	stream, _, _ := run(t, content, "boz", "sign", "-", keyPath)
	got, _, _ = run(t, stream, "boz", "decode", "-")
	var cz coz.Coz
	check(t, kind(stream) == 4 && json.Unmarshal(got, &cz) == nil && len(cz.Sig) > 0, "stdin stream: kind %d, decode %s", kind(stream), got)

	// coz verify accepts Boz files and Boz stdin directly.
	for _, in := range []struct {
		stdin []byte
		arg   string
	}{
		{nil, czBozPath},
		{nil, filepath.Join(dir, "content.boz")},
		{nil, filepath.Join(dir, "stream.boz")},
		{stream, "-"},
	} {
		got, _, code := run(t, in.stdin, "verify", in.arg, keyBozPath)
		check(t, code == 0 && string(got) == "true\n", "verify %s: %s %d", in.arg, got, code)
	}
}
