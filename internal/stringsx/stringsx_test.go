package stringsx

import (
    "testing"

    "github.com/stretchr/testify/assert"
)

func TestClip(t *testing.T) {
    tests := []struct {
        name string
        s    string
        max  int
        want string
    }{
        {"пустая строка", "", 5, ""},
        {"max = 0", "hello", 0, ""},
        {"max < 0", "hello", -3, ""},
        {"max == len(s)", "hello", 5, "hello"},
        {"max > len(s)", "hello", 10, "hello"},
        {"max меньше длины", "hello", 3, "hel"},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := Clip(tt.s, tt.max)
            assert.Equal(t, tt.want, got)
        })
    }
}