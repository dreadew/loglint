# loglint

Статический анализатор для Go, который проверяет строки лог-сообщений на соответствие четырём правилам. Совместим с `go vet` и `golangci-lint`.

## Правила

| Правило             | Что проверяет                                               |
| ------------------- | ----------------------------------------------------------- |
| `lowercase`         | Первый символ сообщения должен быть строчной буквой         |
| `english_only`      | Сообщение должно содержать только латинские символы         |
| `no_special_chars`  | Сообщение не должно содержать спецсимволы и эмодзи          |
| `no_sensitive_data` | Сообщение не должно содержать чувствительные ключевые слова |

Поддерживаемые пакеты логирования: `log/slog`, `go.uber.org/zap`, `log`.

## Как работает проверка

1. Анализатор получает на вход Go-пакет в виде AST (абстрактного синтаксического дерева).
2. Детектор обходит все узлы дерева и ищет вызовы функций. Для каждого вызова он через информацию о типах определяет, к какому пакету принадлежит вызываемый метод. Если пакет и имя метода совпадают с одним из поддерживаемых логгеров, вызов считается лог-вызовом.
3. Из первого аргумента лог-вызова извлекается строковый литерал. Если первый аргумент — не строковая константа, вызов пропускается.
4. Каждое извлечённое сообщение прогоняется через активные правила по очереди. Каждое правило возвращает список нарушений (или пустой список, если нарушений нет).
5. Для каждого нарушения анализатор сообщает диагностику с позицией вызова в исходном файле. Правило `lowercase` дополнительно предлагает автоисправление: заменить первую букву на строчную прямо в исходнике.
6. Набор активных правил и список паттернов для `no_sensitive_data` определяются конфигом `.loglint.yaml`. Если файл не найден, используются значения по умолчанию.

## Установка

```sh
go install github.com/dreadew/loglint/cmd/loglint@latest
```

## Использование

### Как отдельная утилита

```sh
# проверить все пакеты в проекте
loglint ./...

# указать кастомный конфиг
loglint -loglint.config=custom.yaml ./...
```

### Как плагин golangci-lint

Собрать плагин:

```sh
go build -buildmode=plugin -o loglint.so ./plugin
```

Добавить в `.golangci.yml`:

```yaml
linters-settings:
  custom:
    loglint:
      path: ./loglint.so
      description: "Log message style and security linter"
      original-url: https://github.com/dreadew/loglint
```

## Конфигурация

Файл `.loglint.yaml` в корне проекта:

```yaml
rules:
  lowercase: true
  english_only: true
  no_special_chars: true
  no_sensitive_data: true

sensitive_patterns:
  - "password"
  - "secret"
  - "token"
  - "api_key"
```

Все правила включены по умолчанию. Чтобы отключить правило, поставьте `false`. Список `sensitive_patterns` полностью перезаписывает дефолтный, если указан в конфиге.

## Примеры

Код с нарушениями:

```go
slog.Info("Starting server on port 8080")
// loglint: log message "Starting server on port 8080" must start with a lowercase letter

slog.Warn("server started!")
// loglint: log message "server started!" must not contain special characters or emoji (found '!')

slog.Error("запуск сервера")
// loglint: log message "запуск сервера" must use English (Latin) characters only

slog.Info("user password found")
// loglint: log message "user password found" may contain sensitive data (matched pattern "password")
```

Правильные варианты:

```go
slog.Info("starting server on port 8080")
slog.Warn("server started")
slog.Error("server startup failed")
slog.Info("user logged in")
```

Для нарушения `lowercase` анализатор предлагает автоисправление, которое применяется командой:

```sh
loglint -fix ./...
```
