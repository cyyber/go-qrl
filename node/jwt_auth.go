// Copyright 2022 The go-ethereum Authors
// This file is part of the go-ethereum library.
//
// The go-ethereum library is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// The go-ethereum library is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with the go-ethereum library. If not, see <http://www.gnu.org/licenses/>.

package node

import (
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/theQRL/go-qrl/rpc"
)

// JWTSecretSize is the size in bytes of the shared QRL Engine API HS512 key.
const JWTSecretSize = 64

// ParseJWTSecret decodes a hex-encoded Engine API secret with an optional 0x prefix.
func ParseJWTSecret(input string) ([JWTSecretSize]byte, error) {
	var secret [JWTSecretSize]byte
	input = strings.TrimSpace(input)
	if strings.HasPrefix(input, "0x") || strings.HasPrefix(input, "0X") {
		input = input[2:]
	}
	if len(input) == hex.EncodedLen(len(secret)) {
		if _, err := hex.Decode(secret[:], []byte(input)); err == nil {
			return secret, nil
		}
	}
	return [JWTSecretSize]byte{}, errors.New("invalid HS512 JWT secret: expected 64 bytes (128 hexadecimal digits)")
}

// NewJWTAuth creates an HS512 authentication provider for the QRL Engine API.
func NewJWTAuth(jwtsecret [JWTSecretSize]byte) rpc.HTTPAuth {
	return func(h http.Header) error {
		token := jwt.NewWithClaims(jwt.SigningMethodHS512, jwt.MapClaims{
			"iat": &jwt.NumericDate{Time: time.Now()},
		})
		s, err := token.SignedString(jwtsecret[:])
		if err != nil {
			return fmt.Errorf("failed to create JWT token: %w", err)
		}
		h.Set("Authorization", "Bearer "+s)
		return nil
	}
}
