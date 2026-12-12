package main

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"fmt"

	"github.com/cristalhq/acmd"
	"github.com/cyphrme/coz"
)

func main() {

	cmds := []acmd.Command{
		{
			Name:        "sign",
			Description: "Sign coze with given key. (coze sign <coze> <key>)",
			ExecFunc: func(ctx context.Context, args []string) error {
				cz := new(coz.Coz)
				err := json.Unmarshal([]byte(args[0]), cz)
				if err != nil {
					panic(err)
				}

				key := new(coz.Key)
				err = json.Unmarshal([]byte(args[1]), key)
				if err != nil {
					panic(err)
				}

				err = key.SignCoz(cz)
				if err != nil {
					panic(err)
				}
				fmt.Println(cz)

				return nil
			},
		},

		{
			Name:        "signpay",
			Description: "Sign pay with given key. (coze signpay <pay> <key>)",
			ExecFunc: func(ctx context.Context, args []string) error {
				key := new(coz.Key)
				err := json.Unmarshal([]byte(args[1]), key)
				if err != nil {
					panic(err)
				}

				// SignPayJSON signs the pay bytes as given, so "now":0 is kept.
				cz, err := key.SignPayJSON(jsontext.Value(args[0]))
				if err != nil {
					panic(err)
				}
				fmt.Println(cz)

				return nil
			},
		},

		{
			Name:        "verify",
			Description: "Verify coze with given key. (coze verify <coze> <key>)",
			ExecFunc: func(ctx context.Context, args []string) error {
				cz := new(coz.Coz)
				err := json.Unmarshal([]byte(args[0]), cz)
				if err != nil {
					panic(err)
				}

				key := new(coz.Key)
				err = json.Unmarshal([]byte(args[1]), key)
				if err != nil {
					panic(err)
				}

				b, err := key.VerifyCoz(cz)
				if err != nil {
					panic(err)
				}
				fmt.Println(b)

				return nil
			},
		},

		{
			Name:        "newkey",
			Description: "Generate a new key. (coze newkey [<alg>])",
			ExecFunc: func(ctx context.Context, args []string) error {
				var alg coz.SEAlg
				if len(args) == 0 {
					alg = coz.SEAlg(coz.ES256) // TODO change default to Ed25519 once JS coze supports Ed25519
				} else {
					alg = coz.SEAlg(coz.Parse(args[0]))
				}

				key, err := coz.NewKey(alg)
				if err != nil {
					panic(err)
				}
				fmt.Println(key)
				return nil
			},
		},

		{
			Name:        "tmb",
			Description: "Calculate tmb for coze key. (coze tmb <key>)",
			ExecFunc: func(ctx context.Context, args []string) error {
				key := new(coz.Key)
				err := json.Unmarshal([]byte(args[0]), key)
				if err != nil {
					panic(err)
				}

				err = key.Thumbprint()
				if err != nil {
					panic(err)
				}
				fmt.Println(key.Tmb)

				return nil
			},
		},

		{
			Name:        "meta",
			Description: "Calculate meta for coze. (coze meta <coze>)",
			ExecFunc: func(ctx context.Context, args []string) error {
				cz := new(coz.Coz)
				err := json.Unmarshal([]byte(args[0]), cz)
				if err != nil {
					panic(err)
				}

				err = cz.Meta()
				if err != nil {
					panic(err)
				}

				cz.Pay = nil
				cz.Sig = nil

				fmt.Println(cz)
				return nil
			},
		},

		{
			Name:        "revoke",
			Description: "Generate revoke coze for private key.  (coze revoke <key>)",
			ExecFunc: func(ctx context.Context, args []string) error {
				key := new(coz.Key)
				err := json.Unmarshal([]byte(args[0]), key)
				if err != nil {
					panic(err)
				}

				cz, err := key.Revoke()
				if err != nil {
					panic(err)
				}
				fmt.Println(cz)
				return nil
			},
		},
	} // End of cmds

	// all the acmd.Config fields are optional
	r := acmd.RunnerOf(cmds, acmd.Config{
		AppName:        "Coze CLI",
		AppDescription: "CLI for Coze, a cryptographic JSON messaging specification designed for human readability.",
		Version:        "v0.0.0",
		// Context - if nil `signal.Notify` will be used
		// Args - if nil `os.Args[1:]` will be used
		// Usage - if nil default print will be used
	})

	if err := r.Run(); err != nil {
		r.Exit(err)
	}

}

type flags struct {
	// key json.RawMessage

}
