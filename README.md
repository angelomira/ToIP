# pz15-tests

Практическое занятие №15: unit-тестирование в Go.

## Запуск всех тестов

```powershell
go test ./...
```

## Подробный вывод

```powershell
go test -v ./...
```

## Покрытие

```powershell
go test -cover ./...
```

## HTML-отчёт покрытия

```powershell
go test -coverprofile="coverage.out" ./...
go tool cover -html="coverage.out"
```

## Бенчмарк

```powershell
go test -bench . ./internal/mathx
```

## Тест паники

```powershell
go test -v -run TestSafeDivide_Panics ./internal/mathx
```
