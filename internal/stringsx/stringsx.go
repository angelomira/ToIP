package stringsx

// Clip возвращает s, обрезанную до max байт.
// Для учебной работы UTF-8-безопасность опускается.
func Clip(s string, max int) string {
    if max < 0 {
        max = 0
    }
    if len(s) <= max {
        return s
    }
    return s[:max]
}