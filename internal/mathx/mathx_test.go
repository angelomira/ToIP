package mathx

import (
    "testing"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestSum_Table(t *testing.T) {
    cases := []struct {
        name string
        a, b int
        want int
    }{
        {"положительные", 2, 3, 5},
        {"отрицательное и положительное", 10, -5, 5},
        {"нули", 0, 0, 0},
        {"оба отрицательные", -2, -3, -5},
    }

    for _, c := range cases {
        t.Run(c.name, func(t *testing.T) {
            got := Sum(c.a, c.b)
            if got != c.want {
                t.Fatalf("Sum(%d,%d)=%d; want %d", c.a, c.b, got, c.want)
            }
        })
    }
}

func TestSum_Table_Testify(t *testing.T) {
    cases := []struct {
        name string
        a, b int
        want int
    }{
        {"положительные", 2, 3, 5},
        {"отрицательное и положительное", 10, -5, 5},
        {"нули", 0, 0, 0},
    }

    for _, c := range cases {
        t.Run(c.name, func(t *testing.T) {
            assert.Equal(t, c.want, Sum(c.a, c.b))
        })
    }
}

func TestDivide_OkAndError(t *testing.T) {
    // Успешное деление.
    got, err := Divide(10, 2)
    require.NoError(t, err)
    assert.Equal(t, 5, got)

    // Деление на ноль.
    _, err = Divide(10, 0)
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "divide by zero")
}

func TestDivide_ErrorIs(t *testing.T) {
    _, err := Divide(1, 0)
    assert.ErrorIs(t, err, errDivideByZero)
}

func TestSafeDivide_Panics(t *testing.T) {
    require.Panics(t, func() {
        SafeDivide(1, 0)
    }, "SafeDivide должен паниковать при делении на ноль")

    require.NotPanics(t, func() {
        SafeDivide(10, 2)
    })
}

func BenchmarkSum(b *testing.B) {
    for i := 0; i < b.N; i++ {
        _ = Sum(123, 456)
    }
}