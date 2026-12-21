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
	if code != 0 {
		t.Fatal("newkey")
	}
	keyJSON = bytes.TrimSpace(keyJSON)
	keyPath := write(t, dir, "k.json", keyJSON)

	// encode and decode a key and a coz.
	keyBoz, _, _ := run(t, nil, "boz", "encode", keyPath)
	if kind(keyBoz) != 2 {
		t.Fatalf("key kind %d", kind(keyBoz))
	}
	keyBozPath := write(t, dir, "k.boz", keyBoz)
	if got, _, _ := run(t, nil, "boz", "decode", keyBozPath); !bytes.Equal(bytes.TrimSpace(got), keyJSON) {
		t.Fatalf("decode key: %s", got)
	}
	czJSON, _, _ := run(t, nil, "signpay", `{"msg":"Hi!"}`, keyPath)
	czJSON = bytes.TrimSpace(czJSON)
	czBoz, _, _ := run(t, czJSON, "boz", "encode", "-")
	if kind(czBoz) != 1 {
		t.Fatalf("coz kind %d", kind(czBoz))
	}
	czBozPath := write(t, dir, "c.boz", czBoz)
	if got, _, _ := run(t, nil, "boz", "decode", czBozPath); !bytes.Equal(bytes.TrimSpace(got), czJSON) {
		t.Fatalf("decode coz: %s", got)
	}
	if got, _, code := run(t, nil, "boz", "verify", czBozPath, keyBozPath); code != 0 || string(got) != "true\n" {
		t.Fatalf("verify kind 1: %s %d", got, code)
	}

	// A Boz key file works with existing commands.
	a, _, _ := run(t, nil, "tmb", keyPath)
	if b, _, code := run(t, keyBoz, "tmb", "-"); code != 0 || !bytes.Equal(a, b) {
		t.Fatalf("tmb with Boz key: %s", b)
	}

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
		if code != 0 || kind(msg) != tc.kind {
			t.Fatalf("%s sign: kind %d, %s", tc.name, kind(msg), errs)
		}
		msgPath := write(t, dir, tc.name+".boz", msg)
		outPath := filepath.Join(dir, tc.name+".out")
		if got, _, code := run(t, nil, "boz", "verify", "-out", outPath, msgPath, keyBozPath); code != 0 || string(got) != "true\n" {
			t.Fatalf("%s verify: %s %d", tc.name, got, code)
		}
		if got, _ := os.ReadFile(outPath); !bytes.Equal(got, content) {
			t.Fatalf("%s out: %q", tc.name, got)
		}

		// Tampered content fails and leaves no -out file.
		bad := bytes.Clone(msg)
		bad[bytes.Index(bad, content)] ^= 0xff
		badPath := write(t, dir, tc.name+".bad", bad)
		badOut := filepath.Join(dir, tc.name+".badout")
		if got, _, code := run(t, nil, "boz", "verify", "-out", badOut, badPath, keyPath); code != 1 || string(got) != "false\n" {
			t.Fatalf("%s tampered: %s %d", tc.name, got, code)
		}
		if _, err := os.Stat(badOut); err == nil {
			t.Fatalf("%s wrote -out on failure", tc.name)
		}
	}

	// A Boz key is not verifiable, and decode of a stream prints its coz.
	if _, errs, code := run(t, nil, "boz", "verify", keyBozPath, keyPath); code != 1 || errs == "" {
		t.Fatalf("verify key: %d", code)
	}
	stream, _, _ := run(t, content, "boz", "sign", "-", keyPath)
	if kind(stream) != 4 {
		t.Fatalf("stdin sign kind %d", kind(stream))
	}
	got, _, _ := run(t, stream, "boz", "decode", "-")
	var cz coz.Coz
	if err := json.Unmarshal(got, &cz); err != nil || len(cz.Sig) == 0 {
		t.Fatalf("decode stream: %s", got)
	}

	// coz verify accepts Boz files and Boz stdin directly.
	for _, p := range []string{czBozPath, filepath.Join(dir, "content.boz"), filepath.Join(dir, "stream.boz")} {
		if got, _, code := run(t, nil, "verify", p, keyBozPath); code != 0 || string(got) != "true\n" {
			t.Fatalf("verify %s: %s %d", p, got, code)
		}
	}
	b, err := os.ReadFile(filepath.Join(dir, "stream.boz"))
	if err != nil {
		t.Fatal(err)
	}
	if got, _, code := run(t, b, "verify", "-", keyBozPath); code != 0 || string(got) != "true\n" {
		t.Fatalf("verify Boz stdin: %s %d", got, code)
	}
}
