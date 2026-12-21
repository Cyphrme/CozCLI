package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/cyphrme/boz"
	"github.com/cyphrme/coz"
)

// bozUsage is the help printed by coz boz help and coz boz -h.
const bozUsage = `Boz commands for coz, Boz being the binary encoding of Coz.

Usage:

    coz boz <command> [arguments...]

The commands are:

    encode    Encode Coz JSON as Boz. (coz boz encode <coz|key|->)
    decode    Decode Boz as Coz JSON. (coz boz decode <file|->)
    sign      Sign content as Boz. (coz boz sign [-stream] <file|-> <key> [pay])
    verify    Verify Boz with key. (coz boz verify [-out <path>] <file|-> <key>)

Boz output is binary, so redirect it to a file. A key argument, and the
encode argument, may be Coz JSON, a file path, or - for stdin. A Boz key file
works anywhere a key is accepted.
`

// isBoz reports whether b starts with the Boz magic header "boze".
func isBoz(b []byte) bool {
	return bytes.HasPrefix(b, []byte("boze"))
}

// readJSON returns the JSON from s: s itself if it is JSON, stdin if s is "-",
// otherwise the file at path s. Unlike coz and pay arguments, this accepts a
// file path, since Boz arguments are files.
func readJSON(s string) ([]byte, error) {
	if strings.HasPrefix(strings.TrimSpace(s), "{") {
		return []byte(s), nil
	}
	if s == "-" {
		return io.ReadAll(os.Stdin)
	}
	return os.ReadFile(s)
}

// peekKind returns the Boz kind in the header at the start of r without
// consuming it, prefixing errors with name.
func peekKind(name string, r *bufio.Reader) (boz.Kind, error) {
	h, err := r.Peek(boz.HeaderSize)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, boz.ErrTruncated)
	}
	kind, err := boz.ReadHeader(bytes.NewReader(h))
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return kind, nil
}

// openInput returns a reader of s: stdin if s is "-", otherwise the file at
// path s, with a close function.
func openInput(s string) (*bufio.Reader, func(), error) {
	if s == "-" {
		return bufio.NewReader(os.Stdin), func() {}, nil
	}
	f, err := os.Open(s)
	if err != nil {
		return nil, nil, err
	}
	return bufio.NewReader(f), func() { f.Close() }, nil
}

// checkStdin returns an error if more than one argument is "-", since stdin
// can only be read once.
func checkStdin(name string, args []string) error {
	n := 0
	for _, a := range args {
		if a == "-" {
			n++
		}
	}
	if n > 1 {
		return fmt.Errorf("%s: only one argument can be -", name)
	}
	return nil
}

// bozCmd runs coz boz <command> [arguments...].
func bozCmd(args []string) error {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, bozUsage)
		return errors.New("boz: expected a command")
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Print(bozUsage)
		return nil
	case "encode":
		return bozEncode(args[1:])
	case "decode":
		return bozDecode(args[1:])
	case "sign":
		return bozSign(args[1:])
	case "verify":
		return bozVerify(args[1:])
	}
	return fmt.Errorf("boz: unknown command %q", args[0])
}

// bozEncode encodes a coz or key given as Coz JSON as a Boz message on stdout.
func bozEncode(args []string) error {
	if err := checkArgs("boz encode", args, 1); err != nil {
		return err
	}
	b, err := readJSON(args[0])
	if err != nil {
		return fmt.Errorf("boz encode: %w", err)
	}
	var fields map[string]jsontext.Value
	if err := json.Unmarshal(b, &fields); err != nil {
		return fmt.Errorf("boz encode: %w", err)
	}
	var out []byte
	if _, ok := fields["pay"]; ok {
		cz := new(coz.Coz)
		if err := json.Unmarshal(b, cz); err != nil {
			return fmt.Errorf("boz encode: coz: %w", err)
		}
		out, err = boz.MarshalCoz(cz)
	} else {
		key := new(coz.Key)
		if err := json.Unmarshal(b, key); err != nil {
			return fmt.Errorf("boz encode: key: %w", err)
		}
		out, err = boz.MarshalKey(key)
	}
	if err != nil {
		return fmt.Errorf("boz encode: %w", err)
	}
	_, err = os.Stdout.Write(out)
	return err
}

// bozDecode decodes a Boz message and prints its coz or key as Coz JSON.
// For content and stream messages it prints the coz, which is not verified.
func bozDecode(args []string) error {
	if err := checkArgs("boz decode", args, 1); err != nil {
		return err
	}
	r, closeInput, err := openInput(args[0])
	if err != nil {
		return fmt.Errorf("boz decode: %w", err)
	}
	defer closeInput()
	kind, err := peekKind("boz decode", r)
	if err != nil {
		return err
	}
	var cz *coz.Coz
	if kind == boz.KindStream {
		sr, err := boz.NewStreamReader(r)
		if err != nil {
			return fmt.Errorf("boz decode: %w", err)
		}
		if _, err := io.Copy(io.Discard, sr); err != nil {
			return fmt.Errorf("boz decode: %w", err)
		}
		cz = sr.Coz()
		if cz == nil {
			return fmt.Errorf("boz decode: %w", boz.ErrTruncated)
		}
	} else {
		b, err := io.ReadAll(r)
		if err != nil {
			return fmt.Errorf("boz decode: %w", err)
		}
		switch kind {
		case boz.KindCoz:
			cz, err = boz.UnmarshalCoz(b)
		case boz.KindKey:
			var key *coz.Key
			key, err = boz.UnmarshalKey(b)
			if err == nil {
				fmt.Println(key)
			}
		case boz.KindContent:
			cz, _, err = boz.UnmarshalContent(b)
		}
		if err != nil {
			return fmt.Errorf("boz decode: %w", err)
		}
		if kind == boz.KindKey {
			return nil
		}
	}
	fmt.Println(cz)
	return nil
}

// bozSign signs content as a Boz message on stdout: kind 3 for a file, or
// kind 4 when -stream is set or the content is read from stdin.
func bozSign(args []string) error {
	stream := false
	var rest []string
	for _, a := range args {
		switch {
		case a == "-stream" || a == "--stream":
			stream = true
		case a != "-" && strings.HasPrefix(a, "-"):
			return fmt.Errorf("boz sign: unknown flag %q", a)
		default:
			rest = append(rest, a)
		}
	}
	if len(rest) < 2 || len(rest) > 3 {
		return fmt.Errorf("boz sign: expected 2 or 3 argument(s), given %d", len(rest))
	}
	if err := checkStdin("boz sign", rest); err != nil {
		return err
	}
	pay := new(coz.Pay)
	if len(rest) == 3 {
		payJSON, err := readArg(rest[2])
		if err != nil {
			return fmt.Errorf("boz sign: pay: %w", err)
		}
		if err := json.Unmarshal([]byte(payJSON), pay); err != nil {
			return fmt.Errorf("boz sign: pay: %w", err)
		}
	}
	key, err := loadKey("boz sign", rest[1])
	if err != nil {
		return err
	}

	if stream || rest[0] == "-" {
		r, closeInput, err := openInput(rest[0])
		if err != nil {
			return fmt.Errorf("boz sign: %w", err)
		}
		defer closeInput()
		sw, err := boz.NewStreamWriter(os.Stdout, key)
		if err != nil {
			return fmt.Errorf("boz sign: %w", err)
		}
		if _, err := io.Copy(sw, r); err != nil {
			return fmt.Errorf("boz sign: %w", err)
		}
		if _, err := sw.Close(key, pay); err != nil {
			return fmt.Errorf("boz sign: %w", err)
		}
		return nil
	}
	content, err := os.ReadFile(rest[0])
	if err != nil {
		return fmt.Errorf("boz sign: %w", err)
	}
	out, _, err := boz.SignContent(key, pay, content)
	if err != nil {
		return fmt.Errorf("boz sign: %w", err)
	}
	_, err = os.Stdout.Write(out)
	return err
}

// bozVerify verifies a Boz message of kind 1, 3, or 4, printing true or false
// like coz verify. With -out, verified content is written to the given path.
func bozVerify(args []string) error {
	out := ""
	var rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-out" || a == "--out":
			if i+1 >= len(args) {
				return errors.New("boz verify: -out needs a path")
			}
			i++
			out = args[i]
		case strings.HasPrefix(a, "-out="):
			out = strings.TrimPrefix(a, "-out=")
		case strings.HasPrefix(a, "--out="):
			out = strings.TrimPrefix(a, "--out=")
		case a != "-" && strings.HasPrefix(a, "-"):
			return fmt.Errorf("boz verify: unknown flag %q", a)
		default:
			rest = append(rest, a)
		}
	}
	if err := checkArgs("boz verify", rest, 2); err != nil {
		return err
	}
	if err := checkStdin("boz verify", rest); err != nil {
		return err
	}
	key, err := loadKey("boz verify", rest[1])
	if err != nil {
		return err
	}
	r, closeInput, err := openInput(rest[0])
	if err != nil {
		return fmt.Errorf("boz verify: %w", err)
	}
	defer closeInput()
	return verifyBoz("boz verify", r, key, out)
}

// verifyBoz verifies the Boz message read from r with key, printing true or
// false, and writes verified content to out when out is set. name prefixes
// errors, so coz verify and coz boz verify share this code.
func verifyBoz(name string, r *bufio.Reader, key *coz.Key, out string) error {
	kind, err := peekKind(name, r)
	if err != nil {
		return err
	}

	ok := false
	switch kind {
	case boz.KindKey:
		return fmt.Errorf("%s: cannot verify a Boz key", name)
	case boz.KindCoz:
		if out != "" {
			return fmt.Errorf("%s: -out needs a content or stream message", name)
		}
		b, err := io.ReadAll(r)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		cz, err := boz.UnmarshalCoz(b)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if ok, err = key.VerifyCoz(cz); err != nil {
			return err
		}
	case boz.KindContent:
		b, err := io.ReadAll(r)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		cz, content, err := boz.UnmarshalContent(b)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		err = boz.VerifyContent(key, cz, content)
		if ok, err = verifyResult(err); err != nil {
			return err
		}
		if ok && out != "" {
			if err := os.WriteFile(out, content, 0o644); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
	case boz.KindStream:
		ok, err = verifyStream(name, r, key, out)
		if err != nil {
			return err
		}
	}

	fmt.Println(ok)
	if !ok {
		// Exit nonzero so scripts can tell a failed verification from a valid one.
		return fmt.Errorf("%s: signature is not valid", name)
	}
	return nil
}

// verifyResult turns a Boz verification error into false when the signature or
// content digest does not match, keeping other errors as errors.
func verifyResult(err error) (bool, error) {
	switch {
	case err == nil:
		return true, nil
	// Switch to errors.Is once boz exports a sentinel signature error.
	case errors.Is(err, boz.ErrDigest), err.Error() == "boz: signature verification failed":
		return false, nil
	}
	return false, err
}

// verifyStream verifies a kind 4 stream from r. If out is set, content is
// written to a temp file beside out and renamed to out only after verification
// succeeds, so unverified content is never left at out.
func verifyStream(name string, r io.Reader, key *coz.Key, out string) (bool, error) {
	sr, err := boz.NewStreamReader(r)
	if err != nil {
		return false, fmt.Errorf("%s: %w", name, err)
	}
	var dst io.Writer = io.Discard
	var tmp *os.File
	if out != "" {
		tmp, err = os.CreateTemp(filepath.Dir(out), ".coz-boz-*")
		if err != nil {
			return false, fmt.Errorf("%s: %w", name, err)
		}
		defer os.Remove(tmp.Name()) // No-op after a successful rename.
		dst = tmp
	}
	_, copyErr := io.Copy(dst, sr)
	_, err = sr.Verify(key)
	if tmp != nil {
		if cerr := tmp.Close(); copyErr == nil {
			copyErr = cerr
		}
	}
	if copyErr != nil {
		return false, fmt.Errorf("%s: %w", name, copyErr)
	}
	ok, err := verifyResult(err)
	if err != nil {
		return false, err
	}
	if ok && tmp != nil {
		if err := os.Rename(tmp.Name(), out); err != nil {
			return false, fmt.Errorf("%s: %w", name, err)
		}
	}
	return ok, nil
}
