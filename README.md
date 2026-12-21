# `coz` 
`coz` - a CLI client for Coz, a cryptographic JSON messaging specification.

See also the [Coz specification repository](https://github.com/Cyphrme/Coz).

## Installation
Installation from source requires Go.  Install executable `coz` from local copy
of the repository:

```sh
go install ./cmd/coz
```

Alternatively:

```
go install github.com/cyphrme/cozcli/cmd/coz@latest
```



# Commands
### sign
```sh
coz sign '{"pay":{"msg":"Hi!","alg":"ES256","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg"}}' '{"alg":"ES256","prv":"bNstg4_H3m3SlROufwRSEgibLrBuRq9114OvdapcpVA","now":1623132000,"tag":"Zami'\''s Majuscule Key.","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg","pub":"2nTOaFVm2QLxmUO_SjgyscVHBtvHEfo2rq65MvgNRjORojq39Haq9rXNxvXxwba_Xj0F5vZibJR3isBdOWbo5g"}'
```

Expected output is a signed coz, e.g. `{"pay":{"msg":"Hi!","alg":"ES256","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg"},"sig":"3P5svQXQ57kBvggGZUFxmKEd3GElX46nZCFNlaQEX6dRanfNd2_lHKp5yl7NL1aTXbJPLe2s-VteOOseB9lyPA"}`.


### signpay
```sh
coz signpay '{"msg":"Hi!","alg":"ES256","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg"}' '{"alg":"ES256","prv":"bNstg4_H3m3SlROufwRSEgibLrBuRq9114OvdapcpVA","now":1623132000,"tag":"Zami'\''s Majuscule Key.","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg","pub":"2nTOaFVm2QLxmUO_SjgyscVHBtvHEfo2rq65MvgNRjORojq39Haq9rXNxvXxwba_Xj0F5vZibJR3isBdOWbo5g"}'
```

Expected output is a signed coz, e.g. `{"pay":{"msg":"Hi!","alg":"ES256","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg"},"sig":"od7-tE6RonHG8luEI3MJJc3sFOspCQFB8BpSulfSndlbc48Ou9BBCy7UwQPK3FZxeXIxEVqHfY0HXk1XRWLM2g"}`.


### verify
```sh
coz verify '{"pay":{"msg":"Hi!","alg":"ES256","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg"},"sig":"3P5svQXQ57kBvggGZUFxmKEd3GElX46nZCFNlaQEX6dRanfNd2_lHKp5yl7NL1aTXbJPLe2s-VteOOseB9lyPA"}' '{"alg":"ES256","now":1623132000,"tag":"Zami'\''s Majuscule Key.","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg","pub":"2nTOaFVm2QLxmUO_SjgyscVHBtvHEfo2rq65MvgNRjORojq39Haq9rXNxvXxwba_Xj0F5vZibJR3isBdOWbo5g"}'
```

Expected output is the string `true` or `false`


### newkey
Parameter specifying key alg is optional (ES256 currently default).  Supported
signing algs are ES224, ES256, ES384, ES512, ES256k, Ed25519, Ed25519ph, Ed448,
Ed448ph, BLS12-381, and MLDSA65-Ed25519.

```sh
coz newkey
```

or

```sh
coz newkey Ed25519
```

Expected output is a new private Coz key, e.g.

```json
{"alg":"ES256","prv":"0isM614btDxdiPKJ0KPeVvdjJ4jdAGm5d1M7Ezj_wK8","now":1797038124,"tmb":"SIdbs9wFCzQH7lrTXk105J7Ben9DO--2KEc2GCYJBdw","pub":"oSfUzTS9xmpCCGnlcWjx7XPQxRC31_qzMaM0HMeAnBzYd4d8ZJ4KpivCngVU8QPrIq4ugZAZGQWwV1Ur79ljfQ"}
```

`coz newkey` will print the key.  If not wanting to print the key, pipe the
output to file.

```
coz newkey Ed25519 > zami.coz
```


### tmb
```sh
coz tmb '{"alg":"ES256","now":1623132000,"tag":"Zami'\''s Majuscule Key.","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg","pub":"2nTOaFVm2QLxmUO_SjgyscVHBtvHEfo2rq65MvgNRjORojq39Haq9rXNxvXxwba_Xj0F5vZibJR3isBdOWbo5g"}'
```

Expected output is the b64 thumbprint: `U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg`


### meta
```sh
coz meta '{"pay":{"msg":"Hi!","alg":"ES256","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg"},"sig":"3P5svQXQ57kBvggGZUFxmKEd3GElX46nZCFNlaQEX6dRanfNd2_lHKp5yl7NL1aTXbJPLe2s-VteOOseB9lyPA"}'
```

Expected output is an object with `can`, `cad`, and `czd` (e.g. `{"can":["msg","alg","tmb"],"cad":"EZo--JYLxhZc7KpqR33r537yjvK5PzWj7W7sI6iMLDw","czd":"FKIOx8PmqHM1qfCtF0qL1VbjCyXA3hkFuTSjg_wFl9I"}`)


### revoke
```sh
coz revoke '{"alg":"ES256","prv":"bNstg4_H3m3SlROufwRSEgibLrBuRq9114OvdapcpVA","now":1623132000,"tag":"Zami'\''s Majuscule Key.","tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg","pub":"2nTOaFVm2QLxmUO_SjgyscVHBtvHEfo2rq65MvgNRjORojq39Haq9rXNxvXxwba_Xj0F5vZibJR3isBdOWbo5g"}'
```

Expected output is a revoke coz e.g.

```json
{"pay":{"alg":"ES256","now":1797448644,"tmb":"U5XUZots-WmQYcQWmsO751Xk0yeVi9XUKWQ2mGz6Aqg","rvk":1797448644,"pub":"2nTOaFVm2QLxmUO_SjgyscVHBtvHEfo2rq65MvgNRjORojq39Haq9rXNxvXxwba_Xj0F5vZibJR3isBdOWbo5g"},"sig":"J7io7u-E6c0G1ovo07jO8gZqxawsZNp15jXxAWdVgoYe6JCVUqtO4J8G9jX9zCooSsECfLg8DyPNePQQbYCFNw"}
```

Revoke puts `pub` in pay when `pub` is at most 132 bytes.  For keys with a
larger `pub`, such as MLDSA65-Ed25519, `revokewithkey` puts the public key in
the coz's `key` instead, so the revoke can be verified by someone who does not
already have the key.

```sh
coz revokewithkey zami.coz
```

Expected output is a revoke coz with `key`, e.g.
`{"pay":{...},"key":{"alg":"MLDSA65-Ed25519","tmb":"...","pub":"..."},"sig":"..."}`.


### boz
[Boz](https://github.com/Cyphrme/Boz) is the binary encoding of Coz.  `coz boz`
has four commands, and `coz boz help` lists them.

```sh
coz newkey Ed25519 > zami.coz
coz boz encode zami.coz > zami.boz     # key to Boz kind 2
coz boz decode zami.boz                # Boz back to Coz JSON
```

`encode` takes a coz or a key as Coz JSON, a file path, or `-` for stdin, and
writes Boz kind 1 or kind 2.  `decode` prints a Boz message as Coz JSON.  For
content and stream messages it prints the coz without verifying it.

```sh
coz boz sign photo.jpg zami.coz > photo.boz          # kind 3, known length
coz boz sign -stream photo.jpg zami.coz > photo.boz  # kind 4, stream
cat photo.jpg | coz boz sign - zami.coz > photo.boz  # stdin is streamed
coz boz verify photo.boz zami.coz
coz boz verify -out photo.jpg photo.boz zami.coz
```

`sign` takes an optional pay JSON, for example
`'{"typ":"cyphr.me/file/sign"}'`.  It signs pay as given, so a non-zero `now`
is kept.  `verify` prints `true` or `false` and exits 1 if verification fails,
like `coz verify`.  With `-out`, content is written only if verification
succeeds.

A Boz key file works anywhere a key is accepted, such as `coz signpay`,
`coz verify`, and `coz revoke`.

`coz verify` also accepts a Boz file or `-` stdin directly, for kind 1, 3, or 4.

```sh
coz tmb zami.boz
```


# Key Argument
The key argument may be the key JSON, a file path, or `-` to read the key from
stdin.

```sh
coz sign '{"pay":{"msg":"Hi!"}}' zami.coz
coz sign '{"pay":{"msg":"Hi!"}}' - < zami.coz
```

The coz and pay arguments may also be `-` to read them from stdin.  Only one
argument can be `-`.

```sh
coz signpay - zami.coz < pay.json
coz sign '{"pay":{"msg":"Hi!"}}' zami.coz | coz verify - zami.coz
```


# Output and Exit Codes
Results are printed to stdout.  Errors are printed to stderr, prefixed with the
command, and the exit status is 1.  `coz verify` prints `false` and exits 1 if
the signature is not valid.  `coz help` and `coz version` (also `-h`,
`--help`, and `--version`) print to stdout and exit 0.


# Development and Testing 

Use `go run ./cmd/coz` in place of `coz`, for example, `go run ./cmd/coz
newkey` instead of `coz newkey`

## Go mod and go work
For local development, use the `replace` directive in `go.mod`.  However, don't
commit with `replace` as it will break `go install`.

```
replace github.com/cyphrme/coz => ../coz
```
