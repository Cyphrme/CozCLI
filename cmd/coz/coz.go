package main

import (
	"bufio"
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/cristalhq/acmd"
	"github.com/cyphrme/boz"
	"github.com/cyphrme/coz"
)

// checkArgs returns an error unless args has exactly n arguments.
func checkArgs(name string, args []string, n int) error {
	if len(args) != n {
		return fmt.Errorf("%s: expected %d argument(s), given %d", name, n, len(args))
	}
	return nil
}

// readArg returns the argument s, or all of stdin if s is "-".
func readArg(s string) (string, error) {
	if s != "-" {
		return s, nil
	}
	b, err := io.ReadAll(os.Stdin)
	return strings.TrimSpace(string(b)), err // So a trailing newline isn't signed.
}

// readKey returns the key JSON from s: s itself if it is JSON, stdin if s is "-", otherwise the file at path s.
func readKey(s string) (string, error) {
	if strings.HasPrefix(strings.TrimSpace(s), "{") {
		return s, nil
	}
	var (
		b   []byte
		err error
	)
	if s == "-" {
		b, err = io.ReadAll(os.Stdin)
	} else {
		b, err = os.ReadFile(s)
	}
	if isBoz(b) {
		// A Boz key file is decoded to Coz JSON so every command accepts it.
		key, err := boz.UnmarshalKey(b)
		if err != nil {
			return "", err
		}
		return key.String(), nil
	}
	return string(b), err
}

// readVerifyInput reads the coz argument of coz verify: the JSON itself, stdin
// if s is "-", or a file path. It returns the JSON, or a reader of a Boz
// message when the input starts with the Boz header "boze", with a close
// function.
func readVerifyInput(s string) (string, *bufio.Reader, func(), error) {
	noop := func() {}
	if s != "-" && strings.HasPrefix(strings.TrimSpace(s), "{") {
		return s, nil, noop, nil
	}
	var r *bufio.Reader
	closeInput := noop
	if s == "-" {
		r = bufio.NewReader(os.Stdin)
	} else if f, err := os.Open(s); err == nil {
		r = bufio.NewReader(f)
		closeInput = func() { f.Close() }
	} else {
		return s, nil, noop, nil // Not a file, so parse it as JSON and report that error.
	}
	if h, _ := r.Peek(4); isBoz(h) {
		return "", r, closeInput, nil
	}
	b, err := io.ReadAll(r)
	return strings.TrimSpace(string(b)), nil, closeInput, err // So a trailing newline isn't parsed.
}

// loadKey returns the key from the key argument s, which may be a Boz key file.
func loadKey(name, s string) (*coz.Key, error) {
	keyJSON, err := readKey(s)
	if err != nil {
		return nil, fmt.Errorf("%s: key: %w", name, err)
	}
	key := new(coz.Key)
	if err := json.Unmarshal([]byte(keyJSON), key); err != nil {
		return nil, fmt.Errorf("%s: key: %w", name, err)
	}
	return key, nil
}

// helpArgs maps -h, --help, and --version to the commands help and version.
// It returns where they print: stdout, so they pipe, since errors use stderr.
func helpArgs(args []string) ([]string, io.Writer) {
	switch {
	case len(args) != 2:
	case args[1] == "help" || acmd.HasHelpFlag(args[1:]):
		return []string{args[0], "help"}, os.Stdout
	case args[1] == "version" || args[1] == "--version":
		return []string{args[0], "version"}, os.Stdout
	}
	return args, os.Stderr
}

func main() {

	cmds := []acmd.Command{
		{
			Name:        "sign",
			Description: "Sign coz with given key. (coz sign <coz> <key>)",
			ExecFunc: func(ctx context.Context, args []string) error {
				if err := checkArgs("sign", args, 2); err != nil {
					return err
				}
				cz := new(coz.Coz)
				cozJSON, err := readArg(args[0])
				if err != nil {
					return fmt.Errorf("sign: coz: %w", err)
				}
				err = json.Unmarshal([]byte(cozJSON), cz)
				if err != nil {
					return fmt.Errorf("sign: coz: %w", err)
				}

				key := new(coz.Key)
				keyJSON, err := readKey(args[1])
				if err != nil {
					return fmt.Errorf("sign: key: %w", err)
				}
				err = json.Unmarshal([]byte(keyJSON), key)
				if err != nil {
					return fmt.Errorf("sign: key: %w", err)
				}

				err = key.SignCoz(cz)
				if err != nil {
					return err
				}
				fmt.Println(cz)

				return nil
			},
		},

		{
			Name:        "signpay",
			Description: "Sign pay with given key. (coz signpay <pay> <key>)",
			ExecFunc: func(ctx context.Context, args []string) error {
				if err := checkArgs("signpay", args, 2); err != nil {
					return err
				}
				key := new(coz.Key)
				keyJSON, err := readKey(args[1])
				if err != nil {
					return fmt.Errorf("signpay: key: %w", err)
				}
				err = json.Unmarshal([]byte(keyJSON), key)
				if err != nil {
					return fmt.Errorf("signpay: key: %w", err)
				}

				pay, err := readArg(args[0])
				if err != nil {
					return fmt.Errorf("signpay: pay: %w", err)
				}

				// SignPayJSON signs the pay bytes as given, so "now":0 is kept.
				cz, err := key.SignPayJSON(jsontext.Value(pay))
				if err != nil {
					return err
				}
				fmt.Println(cz)

				return nil
			},
		},

		{
			Name:        "verify",
			Description: "Verify coz with given key. (coz verify <coz> <key>)",
			ExecFunc: func(ctx context.Context, args []string) error {
				if err := checkArgs("verify", args, 2); err != nil {
					return err
				}
				if err := checkStdin("verify", args); err != nil {
					return err
				}
				cz := new(coz.Coz)
				cozJSON, bozInput, closeInput, err := readVerifyInput(args[0])
				defer closeInput()
				if err != nil {
					return fmt.Errorf("verify: coz: %w", err)
				}
				if bozInput != nil {
					key, err := loadKey("verify", args[1])
					if err != nil {
						return err
					}
					return verifyBoz("verify", bozInput, key, "")
				}
				err = json.Unmarshal([]byte(cozJSON), cz)
				if err != nil {
					return fmt.Errorf("verify: coz: %w", err)
				}

				key := new(coz.Key)
				keyJSON, err := readKey(args[1])
				if err != nil {
					return fmt.Errorf("verify: key: %w", err)
				}
				err = json.Unmarshal([]byte(keyJSON), key)
				if err != nil {
					return fmt.Errorf("verify: key: %w", err)
				}

				b, err := key.VerifyCoz(cz)
				if err != nil {
					return err
				}
				fmt.Println(b)
				if !b {
					// Exit nonzero so scripts can tell a failed verification from a valid one.
					return errors.New("verify: signature is not valid")
				}

				return nil
			},
		},

		{
			Name:        "newkey",
			Description: "Generate a new key. (coz newkey [<alg>])",
			ExecFunc: func(ctx context.Context, args []string) error {
				if len(args) > 1 {
					return fmt.Errorf("newkey: expected at most 1 argument, given %d", len(args))
				}
				var alg coz.SEAlg
				if len(args) == 0 {
					alg = coz.SEAlg(coz.ES256) // TODO change default to Ed25519 once JS Coz supports Ed25519
				} else {
					alg = coz.SEAlg(coz.Parse(args[0]))
				}

				key, err := coz.NewKey(alg)
				if err != nil {
					return err
				}
				fmt.Println(key)
				return nil
			},
		},

		{
			Name:        "tmb",
			Description: "Calculate tmb for Coz key. (coz tmb <key>)",
			ExecFunc: func(ctx context.Context, args []string) error {
				if err := checkArgs("tmb", args, 1); err != nil {
					return err
				}
				key := new(coz.Key)
				keyJSON, err := readKey(args[0])
				if err != nil {
					return fmt.Errorf("tmb: key: %w", err)
				}
				err = json.Unmarshal([]byte(keyJSON), key)
				if err != nil {
					return fmt.Errorf("tmb: key: %w", err)
				}

				err = key.Thumbprint()
				if err != nil {
					return err
				}
				fmt.Println(key.Tmb)

				return nil
			},
		},

		{
			Name:        "meta",
			Description: "Calculate meta for coz. (coz meta <coz>)",
			ExecFunc: func(ctx context.Context, args []string) error {
				if err := checkArgs("meta", args, 1); err != nil {
					return err
				}
				cz := new(coz.Coz)
				cozJSON, err := readArg(args[0])
				if err != nil {
					return fmt.Errorf("meta: coz: %w", err)
				}
				err = json.Unmarshal([]byte(cozJSON), cz)
				if err != nil {
					return fmt.Errorf("meta: coz: %w", err)
				}

				err = cz.Meta()
				if err != nil {
					return err
				}

				cz.Pay = nil
				cz.Sig = nil

				fmt.Println(cz)
				return nil
			},
		},

		{
			Name:        "revoke",
			Description: "Generate a revoke coz for a key. (coz revoke <key>)",
			ExecFunc: func(ctx context.Context, args []string) error {
				if err := checkArgs("revoke", args, 1); err != nil {
					return err
				}
				key := new(coz.Key)
				keyJSON, err := readKey(args[0])
				if err != nil {
					return fmt.Errorf("revoke: key: %w", err)
				}
				err = json.Unmarshal([]byte(keyJSON), key)
				if err != nil {
					return fmt.Errorf("revoke: key: %w", err)
				}

				cz, err := key.Revoke()
				if err != nil {
					return err
				}
				fmt.Println(cz)
				return nil
			},
		},

		{
			Name:        "revokewithkey",
			Description: "Revoke coz with key. (coz revokewithkey <key>)",
			ExecFunc: func(ctx context.Context, args []string) error {
				if err := checkArgs("revokewithkey", args, 1); err != nil {
					return err
				}
				key := new(coz.Key)
				keyJSON, err := readKey(args[0])
				if err != nil {
					return fmt.Errorf("revokewithkey: key: %w", err)
				}
				err = json.Unmarshal([]byte(keyJSON), key)
				if err != nil {
					return fmt.Errorf("revokewithkey: key: %w", err)
				}

				cz, err := key.RevokeWithKey()
				if err != nil {
					return err
				}
				fmt.Println(cz)
				return nil
			},
		},
		{
			Name:        "boz",
			Description: "Boz binary encoding commands. (coz boz help)",
			ExecFunc: func(ctx context.Context, args []string) error {
				return bozCmd(args)
			},
		},
	} // End of cmds

	// all the acmd.Config fields are optional
	args, out := helpArgs(os.Args)
	r := acmd.RunnerOf(cmds, acmd.Config{
		AppName:        "Coz CLI",
		AppDescription: "CLI for Coz, a cryptographic JSON messaging specification for human readability.",
		Version:        "v1.0.0",
		Output:         out,
		Args:           args,
		// Context - if nil `signal.Notify` will be used
		// Args - if nil `os.Args[1:]` will be used
		// Usage - if nil default print will be used
	})

	if err := r.Run(); err != nil {
		r.Exit(err)
	}

}
