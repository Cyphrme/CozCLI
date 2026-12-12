package main

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/cristalhq/acmd"
	"github.com/cyphrme/coz"
)

// checkArgs returns an error unless args has exactly n arguments.
func checkArgs(name string, args []string, n int) error {
	if len(args) != n {
		return fmt.Errorf("%s: expected %d argument(s), given %d", name, n, len(args))
	}
	return nil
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
	return string(b), err
}

func main() {

	cmds := []acmd.Command{
		{
			Name:        "sign",
			Description: "Sign coz with given key. (cozcli sign <coz> <key>)",
			ExecFunc: func(ctx context.Context, args []string) error {
				if err := checkArgs("sign", args, 2); err != nil {
					return err
				}
				cz := new(coz.Coz)
				err := json.Unmarshal([]byte(args[0]), cz)
				if err != nil {
					return err
				}

				key := new(coz.Key)
				keyJSON, err := readKey(args[1])
				if err != nil {
					return err
				}
				err = json.Unmarshal([]byte(keyJSON), key)
				if err != nil {
					return err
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
			Description: "Sign pay with given key. (cozcli signpay <pay> <key>)",
			ExecFunc: func(ctx context.Context, args []string) error {
				if err := checkArgs("signpay", args, 2); err != nil {
					return err
				}
				key := new(coz.Key)
				keyJSON, err := readKey(args[1])
				if err != nil {
					return err
				}
				err = json.Unmarshal([]byte(keyJSON), key)
				if err != nil {
					return err
				}

				// SignPayJSON signs the pay bytes as given, so "now":0 is kept.
				cz, err := key.SignPayJSON(jsontext.Value(args[0]))
				if err != nil {
					return err
				}
				fmt.Println(cz)

				return nil
			},
		},

		{
			Name:        "verify",
			Description: "Verify coz with given key. (cozcli verify <coz> <key>)",
			ExecFunc: func(ctx context.Context, args []string) error {
				if err := checkArgs("verify", args, 2); err != nil {
					return err
				}
				cz := new(coz.Coz)
				err := json.Unmarshal([]byte(args[0]), cz)
				if err != nil {
					return err
				}

				key := new(coz.Key)
				keyJSON, err := readKey(args[1])
				if err != nil {
					return err
				}
				err = json.Unmarshal([]byte(keyJSON), key)
				if err != nil {
					return err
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
			Description: "Generate a new key. (cozcli newkey [<alg>])",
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
			Description: "Calculate tmb for Coz key. (cozcli tmb <key>)",
			ExecFunc: func(ctx context.Context, args []string) error {
				if err := checkArgs("tmb", args, 1); err != nil {
					return err
				}
				key := new(coz.Key)
				keyJSON, err := readKey(args[0])
				if err != nil {
					return err
				}
				err = json.Unmarshal([]byte(keyJSON), key)
				if err != nil {
					return err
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
			Description: "Calculate meta for coz. (cozcli meta <coz>)",
			ExecFunc: func(ctx context.Context, args []string) error {
				if err := checkArgs("meta", args, 1); err != nil {
					return err
				}
				cz := new(coz.Coz)
				err := json.Unmarshal([]byte(args[0]), cz)
				if err != nil {
					return err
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
			Description: "Generate revoke coz for private key.  (cozcli revoke <key>)",
			ExecFunc: func(ctx context.Context, args []string) error {
				if err := checkArgs("revoke", args, 1); err != nil {
					return err
				}
				key := new(coz.Key)
				keyJSON, err := readKey(args[0])
				if err != nil {
					return err
				}
				err = json.Unmarshal([]byte(keyJSON), key)
				if err != nil {
					return err
				}

				cz, err := key.Revoke()
				if err != nil {
					return err
				}
				fmt.Println(cz)
				return nil
			},
		},
	} // End of cmds

	// all the acmd.Config fields are optional
	args := os.Args
	if len(args) == 2 && acmd.HasHelpFlag(args[1:]) {
		args = []string{args[0], "help"}
	}
	r := acmd.RunnerOf(cmds, acmd.Config{
		AppName:        "Coz CLI",
		AppDescription: "CLI for Coz, a cryptographic JSON messaging specification designed for human readability.",
		Version:        "v0.0.3",
		Output:         os.Stderr,
		Args:           args,
		// Context - if nil `signal.Notify` will be used
		// Args - if nil `os.Args[1:]` will be used
		// Usage - if nil default print will be used
	})

	if err := r.Run(); err != nil {
		r.Exit(err)
	}

}
