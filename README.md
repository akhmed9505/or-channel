# or-channel

Небольшая утилита на Go для объединения нескольких **done-каналов** в один.  
Результирующий канал закрывается, как только закрывается **любой** из входящих каналов.

Этот шаблон полезен для координации горутин и обработки отмены в конкурентном коде.

---

## Содержание

- [Структура проекта](#структура-проекта)
- [Установка](#установка)
- [Использование](#использование)
- [Разработка](#разработка)
  - [Запуск примера](#запуск-примера)
  - [Запуск тестов](#запуск-тестов)

---


## Структура проекта

```text
or-channel/
├── or/
│   ├── or.go       # Основная логика
│   └── or_test.go  # Юнит-тесты
├── main.go         # Пример использования
├── Makefile        # Команды для разработки
├── go.mod
└── README.md
```

---

## Установка

```bash
go get github.com/akhmed9505/or-channel
```

---

## Использование

```go
package main

import (
    "fmt"
    "time"

    "github.com/akhmed9505/or-channel/or"
)

func sig(after time.Duration) <-chan any {
    c := make(chan any)
    go func() {
        defer close(c)
        time.Sleep(after)
    }()
    return c
}

func main() {
    start := time.Now()

    // Ожидание закрытия первого канала из списка
    <-or.Or(
        sig(2*time.Hour),
        sig(5*time.Minute),
        sig(1*time.Second),
        sig(1*time.Hour),
        sig(1*time.Minute),
    )

    fmt.Printf("done after %v\n", time.Since(start))
}
```

---

## Разработка

### Запуск примера
```bash
make run
```

### Запуск тестов
```bash
make test
```