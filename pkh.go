package main

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"errors"
	"os"
	"strconv"
	"strings"
)

// The HOME container (PKH), as documented by PKHeX's PKHeX.Core/PKM/HOME/HomeCrypto.cs (facts only,
// no code copied): a 16-byte clear header (u16 version 1..4, u64 seed, u32 checksum, u16 body size)
// and an AES-128-CBC body whose key and IV derive from the seed. Not verified against a real HOME
// file (none in the dump set): TODO(capture) confirm the masks and padding on a captured PKH.

const pkhHeader = 0x10

func loadPKHMasks() ([4]uint64, error) {
	var out [4]uint64
	raw := strings.TrimSpace(os.Getenv("POKEMON_HOME_PKH_MASKS"))
	if raw == "" {
		path := strings.TrimSpace(os.Getenv("POKEMON_HOME_PKH_MASKS_FILE"))
		if path == "" {
			path = "/etc/openpak/pokemon-home-pkh-masks.env"
		}
		if b, err := os.ReadFile(path); err == nil {
			for _, ln := range strings.Split(string(b), "\n") {
				ln = strings.TrimSpace(ln)
				if strings.HasPrefix(ln, "POKEMON_HOME_PKH_MASKS=") {
					raw = strings.TrimSpace(strings.TrimPrefix(ln, "POKEMON_HOME_PKH_MASKS="))
					break
				}
			}
		}
	}
	if raw == "" {
		return out, errors.New("POKEMON_HOME_PKH_MASKS not configured")
	}
	parts := strings.Split(raw, ",")
	if len(parts) != 4 {
		return out, errors.New("POKEMON_HOME_PKH_MASKS must have 4 hex values")
	}
	for i, part := range parts {
		h := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(part), "0x"), "0X")
		v, err := strconv.ParseUint(h, 16, 64)
		if err != nil {
			return out, err
		}
		out[i] = v
	}
	return out, nil
}

func pkhKeyIV(seed uint64) (key, iv []byte, err error) {
	masks, err := loadPKHMasks()
	if err != nil {
		return nil, nil, err
	}
	key, iv = make([]byte, 16), make([]byte, 16)
	binary.BigEndian.PutUint64(key[0:], seed^masks[0])
	binary.BigEndian.PutUint64(key[8:], seed&masks[1])
	binary.BigEndian.PutUint64(iv[0:], seed^masks[2])
	binary.BigEndian.PutUint64(iv[8:], seed|masks[3])
	return key, iv, nil
}

// pkhCrypt decrypts (or encrypts) the body in place of a copy; the header is kept.
func pkhCrypt(b []byte, encrypt bool) ([]byte, error) {
	if len(b) < pkhHeader+16 {
		return nil, errors.New("too short")
	}
	if v := binary.LittleEndian.Uint16(b); v < 1 || v > 4 {
		return nil, errors.New("unknown version")
	}
	body := b[pkhHeader:]
	if len(body)%16 != 0 {
		return nil, errors.New("body is not block aligned")
	}
	key, iv, err := pkhKeyIV(binary.LittleEndian.Uint64(b[2:]))
	if err != nil {
		return nil, err
	}
	blk, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	out := append([]byte(nil), b...)
	if encrypt {
		cipher.NewCBCEncrypter(blk, iv).CryptBlocks(out[pkhHeader:], body)
	} else {
		cipher.NewCBCDecrypter(blk, iv).CryptBlocks(out[pkhHeader:], body)
	}
	return out, nil
}

// PKHPlain returns the container with its body decrypted, the form the legality service opens.
// TODO(capture): detect an already-plain container (PKHeX tests string terminators) and the
// checksum at 0x0A; for now the wire form is assumed encrypted.
func PKHPlain(b []byte) ([]byte, error) { return pkhCrypt(b, false) }

// PKHWrap re-encrypts a plain container for sending to a client.
func PKHWrap(b []byte) ([]byte, error) { return pkhCrypt(b, true) }
