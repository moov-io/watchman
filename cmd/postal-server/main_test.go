// Copyright The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestReadDuration(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  time.Duration
	}{
		{name: "valid", input: "5s", want: 5 * time.Second},
		{name: "unset", input: "", want: 10 * time.Second},
		{name: "malformed", input: "ten seconds", want: 10 * time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, readDuration(tt.input, 10*time.Second))
		})
	}
}
