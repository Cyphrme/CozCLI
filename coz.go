package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cristalhq/acmd"
	"github.com/cyphrme/coz"
)

func main() {

	cmds := []acmd.Command{
		{
			Name:        "sign",
			Description: "Sign coz with given key. (cozcli sign <coz> <key>)",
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
			Description: "Sign pay with given key. (cozcli signpay <pay> <key>)",
			ExecFunc: func(ctx context.Context, args []string) error {
				pay := new(coz.Pay)
				err := json.Unmarshal([]byte(args[0]), pay)
				if err != nil {
					panic(err)
				}

				key := new(coz.Key)
				err = json.Unmarshal([]byte(args[1]), key)
				if err != nil {
					panic(err)
				}

				cz, err := key.SignPay(pay)
				if err != nil {
					panic(err)
				}
				fmt.Println(cz)

				return nil
			},
		},

		{
			Name:        "verify",
			Description: "Verify coz with given key. (cozcli verify <coz> <key>)",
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
			Description: "Generate a new key. (cozcli newkey [<alg>])",
			ExecFunc: func(ctx context.Context, args []string) error {
				var alg coz.SEAlg
				if len(args) == 0 {
					alg = coz.SEAlg(coz.ES256) // TODO change default to Ed25519 once JS Coz supports Ed25519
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
			Description: "Calculate tmb for Coz key. (cozcli tmb <key>)",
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
			Description: "Calculate meta for coz. (cozcli meta <coz>)",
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
			Description: "Generate revoke coz for private key.  (cozcli revoke <key>)",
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
		AppName:        "Coz CLI",
		AppDescription: "CLI for Coz, a cryptographic JSON messaging specification designed for human readability.",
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
