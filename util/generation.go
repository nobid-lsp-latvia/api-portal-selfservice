// SPDX-License-Identifier: EUPL-1.2

package util

import (
	"crypto/rand"
	"math/big"
)

func GenerateVerificationCode(length int) (string, error) {
	const digits = "0123456789"

	code := make([]byte, length)

	for i := range code {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		if err != nil {
			return "", err
		}

		code[i] = digits[num.Int64()]
	}

	return string(code), nil
}
