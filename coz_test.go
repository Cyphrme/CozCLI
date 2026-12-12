package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// cli is the path of the CLI binary built by TestMain.
var cli string

// TestMain builds the CLI once into a temporary directory and runs the tests.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "cozcli-test")
	if err != nil {
		panic(err)
	}
	cli = filepath.Join(dir, "cozcli")
	if out, err := exec.Command("go", "build", "-o", cli, ".").CombinedOutput(); err != nil {
		panic(string(out))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// vector is one algorithm's set of CLI inputs and expected outputs, generated
// with the Go Coz library. JSON values are strings so their bytes are exact.
type vector struct {
	Alg    string `json:"alg"`
	Key    string `json:"key"`
	PubKey string `json:"pub_key"`
	Tmb    string `json:"tmb"`
	Pay    string `json:"pay"`
	Coz    string `json:"coz"`
	Meta   string `json:"meta"`
}

// loadVectors reads the Go-generated vectors from testdata/vectors.json.
func loadVectors(t *testing.T) []vector {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "vectors.json"))
	if err != nil {
		t.Fatal(err)
	}
	var vs []vector
	if err := json.Unmarshal(b, &vs); err != nil {
		t.Fatal(err)
	}
	if len(vs) != 9 {
		t.Fatalf("expected 9 vectors, got %d", len(vs))
	}
	return vs
}

// runCLI runs the CLI with args and returns trimmed stdout, stderr, and the exit code.
func runCLI(t *testing.T, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	cmd := exec.Command(cli, args...)
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(out.String()), errb.String(), code
}

// runOK runs the CLI and fails the test unless it exits 0.
func runOK(t *testing.T, args ...string) string {
	t.Helper()
	out, errOut, code := runCLI(t, args...)
	if code != 0 {
		t.Fatalf("%v: exit %d\nstdout: %s\nstderr: %s", args[0], code, out, errOut)
	}
	return out
}

// TestSign checks that sign keeps pay bytes and produces a coz that verify accepts.
func TestSign(t *testing.T) {
	for _, v := range loadVectors(t) {
		t.Run(v.Alg, func(t *testing.T) {
			got := runOK(t, "sign", `{"pay":`+v.Pay+`}`, v.Key)
			if !strings.HasPrefix(got, `{"pay":`+v.Pay+`,"sig":"`) {
				t.Errorf("sign changed pay: %s", got)
			}
			if ok := runOK(t, "verify", got, v.PubKey); ok != "true" {
				t.Errorf("verify of signed coz = %s, want true", ok)
			}
		})
	}
}

// TestSignPay checks that signpay keeps pay bytes and produces a coz that verify accepts.
func TestSignPay(t *testing.T) {
	for _, v := range loadVectors(t) {
		t.Run(v.Alg, func(t *testing.T) {
			got := runOK(t, "signpay", v.Pay, v.Key)
			if !strings.HasPrefix(got, `{"pay":`+v.Pay+`,"sig":"`) {
				t.Errorf("signpay changed pay: %s", got)
			}
			if ok := runOK(t, "verify", got, v.PubKey); ok != "true" {
				t.Errorf("verify of signed coz = %s, want true", ok)
			}
		})
	}
}

// TestVerify checks that verify accepts the Go-signed coz and rejects a tampered one.
func TestVerify(t *testing.T) {
	for _, v := range loadVectors(t) {
		t.Run(v.Alg, func(t *testing.T) {
			if ok := runOK(t, "verify", v.Coz, v.PubKey); ok != "true" {
				t.Errorf("verify = %s, want true", ok)
			}
			tampered := strings.Replace(v.Coz, `"msg":"Hi!"`, `"msg":"Bye"`, 1)
			out, _, _ := runCLI(t, "verify", tampered, v.PubKey)
			if out != "false" && !strings.HasPrefix(out, "false\n") {
				t.Errorf("verify of tampered coz = %q, want false", out)
			}
		})
	}
}

// TestNewKey checks that newkey makes a key for each alg that can sign and verify.
func TestNewKey(t *testing.T) {
	for _, v := range loadVectors(t) {
		t.Run(v.Alg, func(t *testing.T) {
			key := runOK(t, "newkey", v.Alg)
			var k struct {
				Alg string `json:"alg"`
				Prv string `json:"prv"`
				Pub string `json:"pub"`
				Tmb string `json:"tmb"`
			}
			if err := json.Unmarshal([]byte(key), &k); err != nil {
				t.Fatal(err)
			}
			if k.Alg != v.Alg || k.Prv == "" || k.Pub == "" || k.Tmb == "" {
				t.Errorf("unexpected key: %s", key)
			}
			if tmb := runOK(t, "tmb", key); tmb != k.Tmb {
				t.Errorf("tmb = %s, key tmb = %s", tmb, k.Tmb)
			}
			cz := runOK(t, "signpay", `{"msg":"Hi!","alg":"`+v.Alg+`"}`, key)
			if ok := runOK(t, "verify", cz, key); ok != "true" {
				t.Errorf("verify = %s, want true", ok)
			}
		})
	}
	def := runOK(t, "newkey")
	if !strings.Contains(def, `"alg":"ES256"`) {
		t.Errorf("default newkey alg is not ES256: %s", def)
	}
}

// TestTmb checks that tmb matches the Go-generated thumbprint.
func TestTmb(t *testing.T) {
	for _, v := range loadVectors(t) {
		t.Run(v.Alg, func(t *testing.T) {
			if got := runOK(t, "tmb", v.PubKey); got != v.Tmb {
				t.Errorf("tmb = %s, want %s", got, v.Tmb)
			}
		})
	}
}

// TestMeta checks that meta matches the Go-generated can, cad, and czd.
func TestMeta(t *testing.T) {
	for _, v := range loadVectors(t) {
		t.Run(v.Alg, func(t *testing.T) {
			if got := runOK(t, "meta", v.Coz); got != v.Meta {
				t.Errorf("meta = %s, want %s", got, v.Meta)
			}
		})
	}
}

// TestRevoke checks that revoke returns a signed revoke coz that verifies,
// with rvk set and equal to now.
func TestRevoke(t *testing.T) {
	for _, v := range loadVectors(t) {
		t.Run(v.Alg, func(t *testing.T) {
			got := runOK(t, "revoke", v.Key)
			var r struct {
				Pay struct {
					Alg string `json:"alg"`
					Now int64  `json:"now"`
					Tmb string `json:"tmb"`
					Rvk int64  `json:"rvk"`
				} `json:"pay"`
			}
			if err := json.Unmarshal([]byte(got), &r); err != nil {
				t.Fatal(err)
			}
			if r.Pay.Alg != v.Alg || r.Pay.Tmb != v.Tmb || r.Pay.Rvk == 0 || r.Pay.Rvk != r.Pay.Now {
				t.Errorf("unexpected revoke coz: %s", got)
			}
			if ok := runOK(t, "verify", got, v.PubKey); ok != "true" {
				t.Errorf("verify of revoke coz = %s, want true", ok)
			}
		})
	}
}
