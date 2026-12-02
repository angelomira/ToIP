package service

import (
    "testing"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

// stubRepo — тест-дабл, реализующий UserRepo без БД.
type stubRepo struct {
    users map[string]User
}

func (r stubRepo) ByEmail(email string) (User, error) {
    u, ok := r.users[email]
    if !ok {
        return User{}, ErrNotFound
    }
    return u, nil
}

func TestService_FindIDByEmail(t *testing.T) {
    repo := stubRepo{
        users: map[string]User{
            "alice@example.com": {ID: 1, Email: "alice@example.com"},
        },
    }
    svc := New(repo)

    t.Run("пользователь найден", func(t *testing.T) {
        id, err := svc.FindIDByEmail("alice@example.com")
        require.NoError(t, err)
        assert.Equal(t, int64(1), id)
    })

    t.Run("пользователь не найден", func(t *testing.T) {
        _, err := svc.FindIDByEmail("bob@example.com")
        assert.ErrorIs(t, err, ErrNotFound)
    })
}