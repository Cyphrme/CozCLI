# `cozcli` 
`cozcli` - a CLI client for Coz, a cryptographic JSON messaging specification.

See also the [main Coz specification repository](https://github.com/Cyphrme/Coz)
and the [Coz CLI repository](https://github.com/Cyphrme/CozCLI).

## Installation
Installation from source requires Go.  Install executable `cozcli` from local copy
of the repository:

```sh
go install .
```

Alternatively:

```
go install github.com/cyphrme/cozcli@latest
```
Note that `$GOPATH` and/or `$GOBIN` needs to be in `$PATH`. Otherwise Go usually
installs to `/usr/local/bin`.



# Commands
### sign
```sh
cozcli sign '{"pay":{"msg":"Hi!","alg":"ES256","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg"}}' '{"alg":"ES256","prv":"bNstg4_H3m3SlROufwRSEgibLrBuRq9114OvdapcpVA","now":1623132000,"tag":"Zami'\''s Majuscule Key.","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg","pub":"2nTOaFVm2QLxmUO_SjgyscVHBtvHEfo2rq65MvgNRjORojq39Haq9rXNxvXxwba_Xj0F5vZibJR3isBdOWbo5g"}'
```

Expected output is a signed coz, e.g. `{"pay":{"msg":"Hi!","alg":"ES256","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg"},"sig":"3P5svQXQ57kBvggGZUFxmKEd3GElX46nZCFNlaQEX6dRanfNd2_lHKp5yl7NL1aTXbJPLe2s-VteOOseB9lyPA"}`.


### signpay
```sh
cozcli signpay '{"msg":"Hi!","alg":"ES256","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg"}' '{"alg":"ES256","prv":"bNstg4_H3m3SlROufwRSEgibLrBuRq9114OvdapcpVA","now":1623132000,"tag":"Zami'\''s Majuscule Key.","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg","pub":"2nTOaFVm2QLxmUO_SjgyscVHBtvHEfo2rq65MvgNRjORojq39Haq9rXNxvXxwba_Xj0F5vZibJR3isBdOWbo5g"}'
```

Expected output is a signed coz, e.g. `{"pay":{"msg":"Hi!","alg":"ES256","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg"},"sig":"od7-tE6RonHG8luEI3MJJc3sFOspCQFB8BpSulfSndlbc48Ou9BBCy7UwQPK3FZxeXIxEVqHfY0HXk1XRWLM2g"}`.


### verify
```sh
cozcli verify '{"pay":{"msg":"Hi!","alg":"ES256","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg"},"sig":"3P5svQXQ57kBvggGZUFxmKEd3GElX46nZCFNlaQEX6dRanfNd2_lHKp5yl7NL1aTXbJPLe2s-VteOOseB9lyPA"}' '{"alg":"ES256","now":1623132000,"tag":"Zami'\''s Majuscule Key.","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg","pub":"2nTOaFVm2QLxmUO_SjgyscVHBtvHEfo2rq65MvgNRjORojq39Haq9rXNxvXxwba_Xj0F5vZibJR3isBdOWbo5g"}'
```

Expected output is the string `true` or `false`


### newkey
Parameter specifying key alg is optional (ES256 currently default).  Supported
signing algs are ES224, ES256, ES384, ES512, ES256k, Ed25519, Ed25519ph, Ed448,
and Ed448ph.

```sh
cozcli newkey
```

or

```sh
cozcli newkey Ed25519
```

Expected output is a new private Coz key, e.g.

```json
{"alg":"ES256","prv":"0isM614btDxdiPKJ0KPeVvdjJ4jdAGm5d1M7Ezj_wK8","now":1797038124,"tmb":"SIdbs9wFCzQH7lrTXk105J7Ben9DO--2KEc2GCYJBdw","pub":"oSfUzTS9xmpCCGnlcWjx7XPQxRC31_qzMaM0HMeAnBzYd4d8ZJ4KpivCngVU8QPrIq4ugZAZGQWwV1Ur79ljfQ"}
```

`cozcli newkey` will print the key.  If not wanting to print the key, pipe the
output to file.

```
cozcli newkey Ed25519 > zami.czk
```


### tmb
```sh
cozcli tmb '{"alg":"ES256","now":1623132000,"tag":"Zami'\''s Majuscule Key.","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg","pub":"2nTOaFVm2QLxmUO_SjgyscVHBtvHEfo2rq65MvgNRjORojq39Haq9rXNxvXxwba_Xj0F5vZibJR3isBdOWbo5g"}'
```

Expected output is the b64 thumbprint: `U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg`


### meta
```sh
cozcli meta '{"pay":{"msg":"Hi!","alg":"ES256","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg"},"sig":"3P5svQXQ57kBvggGZUFxmKEd3GElX46nZCFNlaQEX6dRanfNd2_lHKp5yl7NL1aTXbJPLe2s-VteOOseB9lyPA"}'
```

Expected output is an object with `can`, `cad`, and `czd` (e.g. `{"can":["msg","alg","tmb"],"cad":"EZo--JYLxhZc7KpqR33r537yjvK5PzWj7W7sI6iMLDw","czd":"FKIOx8PmqHM1qfCtF0qL1VbjCyXA3hkFuTSjg_wFl9I"}`)


### revoke
```sh
cozcli revoke '{"alg":"ES256","prv":"bNstg4_H3m3SlROufwRSEgibLrBuRq9114OvdapcpVA","now":1623132000,"tag":"Zami'\''s Majuscule Key.","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg","pub":"2nTOaFVm2QLxmUO_SjgyscVHBtvHEfo2rq65MvgNRjORojq39Haq9rXNxvXxwba_Xj0F5vZibJR3isBdOWbo5g"}'
```

Expected output is a revoke coz e.g.

```json
{"pay":{"alg":"ES256","now":1797038124,"tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg","rvk":1797038124},"sig":"KBQjJBwzT6Ds6i4xfuOzjRIFTRQFQ7oSNFOXsz0fNakdxv08WlPV5l0fAY4O0Jw6dg0ZUhBrNwHPt89ti1m4bA"}
```


# Flags
This section is TODO

Coz CLI uses [cristalhq/acmd](https://github.com/cristalhq/acmd), which uses
the standard [flag package](https://pkg.go.dev/flag#hdr-Command_line_flag_syntax).

The syntax for flags is

```
-key fileOrJSON
--key fileOrJSON
-key=fileOrJSON
--key=fileOrJSON
```

A file path or JSON may be specified for key.  If value starts with `{`, it is
assumed to be JSON.  Otherwise, value is assumed to be a file path.  

For `sign`, `signpay`, `verify`, `tmb`, and `revoke`, the key flag is input.  
For `newkey` key flag is destination file path and a JSON key flag is invalid.  



# Development and Testing 

Use `go run coz.go` in place of `cozcli`, for example, `go run coz.go
newkey` instead of `cozcli newkey`

## Go mod and go work
For local development, use the `replace` directive in `go.mod`.  However, don't
commit with `replace` as it will break `go install`.

```
replace github.com/cyphrme/coz => ../coz
```



# TODO
Coz CLI todo
- Specify key files with flags and/or pipe key in. 

Flags Ideas:
-alg for "include alg"
-tmb for "include thumbprint"
-now for "include now"
-typ <type> for "include typ with this value".

Or perhaps the opposite.  --noalg --notmb --nonow --notyp or --no for not including any no explicitly specified fields.  
