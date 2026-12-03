package commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseInstanceFamilies(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  []string
	}{
		{name: "one family", value: "c7i", want: []string{"c7i"}},
		{name: "several families", value: "c7i,m7i,g5", want: []string{"c7i", "m7i", "g5"}},
		{name: "spaces are trimmed", value: " c7i , m7i ", want: []string{"c7i", "m7i"}},
		{name: "empty entries are dropped", value: "c7i,,m7i,", want: []string{"c7i", "m7i"}},
		{name: "empty value clears the list", value: "", want: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, parseInstanceFamilies(tt.value))
		})
	}
}
