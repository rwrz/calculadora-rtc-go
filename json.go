// SPDX-License-Identifier: MIT

package rtc

import (
	"bytes"
	"encoding/json"
)

// JSON serializa v com os bytes do Jackson da calculadora oficial: sem escapar <, > e & e sem quebra de linha no
// fim. Os tipos de saída já trazem a ordem dos campos e o formato de cada número.
func JSON(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(b.Bytes(), []byte{'\n'}), nil
}
