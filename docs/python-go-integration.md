# Интеграция Python-агента с Go backend

## 1. Назначение

Этот документ фиксирует границу между Go backend и Python-агентом.

Целевая цепочка запроса:

```text
VS Code Extension
    -> Go backend
    -> gRPC
    -> Python agent
    -> Gemini
    -> Python agent
    -> gRPC
    -> Go backend
    -> VS Code Extension
```

Python не взаимодействует с UI напрямую. Go не содержит LLM-логику и не знает детали
промптов или сценариев агента.

Текущие `agent/cli.py` и `agent/bridge.py` остаются локальными инструментами для разработки
и тестирования. В целевой цепочке они не используются.

## 2. Ответственность компонентов

### VS Code Extension

- отправляет пользовательское сообщение в Go backend;
- передает путь открытого workspace и выбранного файла;
- показывает обычный ответ, preview или diff;
- отправляет подтверждение или отказ пользователя.

### Go backend

- предоставляет API для VS Code Extension;
- генерирует уникальный `request_id`;
- хранит внешний статус запроса;
- управляет очередью запросов;
- вызывает Python-агент по gRPC;
- передает результат Python-агента в UI;
- передает подтверждение пользователя обратно Python-агенту;
- задает deadline и обрабатывает недоступность Python-сервиса.

### Python agent

- классифицирует запрос;
- вызывает нужный LLM-сценарий;
- проверяет, что пути находятся внутри workspace;
- читает необходимые файлы;
- формирует ответ, содержимое нового файла или diff;
- хранит подготовленные изменения до подтверждения;
- применяет изменение только после `approve`;
- возвращает структурированные ошибки.

Для MVP файловые операции остаются на стороне Python, потому что они уже реализованы в
`agent/tools`. Go может выполнять дополнительную проверку входных данных, но Python обязан
самостоятельно проверять границы workspace перед каждой файловой операцией.

## 3. Транспорт

Для связи Go и Python используется gRPC.

Рекомендуемый адрес Python-сервиса:

```text
127.0.0.1:50051
```

Адрес должен настраиваться через переменную окружения:

```text
AGENT_GRPC_ADDR=127.0.0.1:50051
```

Python-сервис запускается один раз и обслуживает несколько запросов. Нельзя запускать новый
Python-процесс для каждого сообщения: это увеличит задержку и уничтожит ожидающие
подтверждения изменения.

Go должен устанавливать deadline для `ProcessRequest`. Для MVP рекомендуемое значение —
120 секунд. Для `ConfirmChange` достаточно 10 секунд.

## 4. gRPC API

Минимальный сервис состоит из трех методов:

```protobuf
service AgentService {
  rpc ProcessRequest(ProcessRequest) returns (AgentResponse);
  rpc ConfirmChange(ConfirmRequest) returns (ConfirmResponse);
  rpc Health(HealthRequest) returns (HealthResponse);
}
```

Файл `.proto` должен храниться в общей папке проекта, например:

```text
proto/agent.proto
```

Go и Python генерируют типы из одного файла. Нельзя отдельно описывать одинаковые структуры
в двух языках вручную.

## 5. ProcessRequest

Go вызывает `ProcessRequest`, когда пользователь отправляет новое сообщение.

### Запрос

```protobuf
message ProcessRequest {
  string request_id = 1;
  string message = 2;
  string workspace_root = 3;
  string selected_file = 4;
  map<string, string> metadata = 5;
}
```

Правила:

- `request_id` генерирует Go;
- `message` не может быть пустым;
- `workspace_root` передается абсолютным путем;
- пустой `selected_file` означает, что файл не выбран;
- путь в `selected_file` должен быть относительным к workspace;
- повторный активный `request_id` считается ошибкой.

### Ответ

```protobuf
enum AgentStatus {
  AGENT_STATUS_UNSPECIFIED = 0;
  AGENT_STATUS_SUCCESS = 1;
  AGENT_STATUS_WAITING_CONFIRMATION = 2;
  AGENT_STATUS_ERROR = 3;
}

enum AgentAction {
  AGENT_ACTION_UNSPECIFIED = 0;
  AGENT_ACTION_CHAT = 1;
  AGENT_ACTION_CREATE_FILE = 2;
  AGENT_ACTION_EDIT_FILE = 3;
}

message AgentError {
  string code = 1;
  string message = 2;
}

message AgentResponse {
  string request_id = 1;
  AgentStatus status = 2;
  AgentAction action = 3;
  string answer = 4;
  string path = 5;
  string content = 6;
  string diff = 7;
  string explanation = 8;
  AgentError error = 9;
}
```

Поля, которые не относятся к выбранному `action`, остаются пустыми.

### Обычный ответ или объяснение файла

```json
{
  "request_id": "req_001",
  "status": "AGENT_STATUS_SUCCESS",
  "action": "AGENT_ACTION_CHAT",
  "answer": "Файл отвечает за создание Gemini-клиента."
}
```

### Создание файла

Python пока не создает файл. Он сохраняет подготовленное изменение по `request_id` и
возвращает preview:

```json
{
  "request_id": "req_002",
  "status": "AGENT_STATUS_WAITING_CONFIRMATION",
  "action": "AGENT_ACTION_CREATE_FILE",
  "path": "src/utils/date.py",
  "content": "def format_date(value):\n    ...\n",
  "explanation": "Добавлена функция форматирования даты."
}
```

### Изменение файла

Python пока не записывает новую версию. Он сохраняет подготовленное изменение и возвращает
diff:

```json
{
  "request_id": "req_003",
  "status": "AGENT_STATUS_WAITING_CONFIRMATION",
  "action": "AGENT_ACTION_EDIT_FILE",
  "path": "src/client.py",
  "diff": "--- a/src/client.py\n+++ b/src/client.py\n...",
  "explanation": "Добавлен retry."
}
```

## 6. ConfirmChange

Go вызывает `ConfirmChange` только для ответа со статусом
`AGENT_STATUS_WAITING_CONFIRMATION`.

### Запрос

```protobuf
enum ConfirmationDecision {
  CONFIRMATION_DECISION_UNSPECIFIED = 0;
  CONFIRMATION_DECISION_APPROVE = 1;
  CONFIRMATION_DECISION_REJECT = 2;
}

message ConfirmRequest {
  string request_id = 1;
  ConfirmationDecision decision = 2;
}
```

### Ответ

```protobuf
enum ConfirmationStatus {
  CONFIRMATION_STATUS_UNSPECIFIED = 0;
  CONFIRMATION_STATUS_APPLIED = 1;
  CONFIRMATION_STATUS_REJECTED = 2;
  CONFIRMATION_STATUS_ERROR = 3;
}

message ConfirmResponse {
  string request_id = 1;
  ConfirmationStatus status = 2;
  string path = 3;
  AgentError error = 4;
}
```

При `APPROVE` Python повторно проверяет путь и состояние файла, применяет изменение и удаляет
его из pending-хранилища.

При `REJECT` Python ничего не записывает и удаляет изменение из pending-хранилища.

Повторный вызов `ConfirmChange` с тем же `request_id` возвращает `CHANGE_NOT_FOUND`.

## 7. Health

```protobuf
message HealthRequest {}

message HealthResponse {
  bool ready = 1;
  string model = 2;
}
```

`ready = true` означает, что Python-процесс запущен, конфигурация прочитана и обязательный
API-токен присутствует. Health-check не должен выполнять запрос к LLM.

## 8. Жизненный цикл запроса

### Chat и explain_file

```text
1. Extension отправляет сообщение в Go.
2. Go создает request_id и ставит запрос в обработку.
3. Go вызывает Python ProcessRequest.
4. Python классифицирует запрос и формирует ответ.
5. Go сохраняет результат и возвращает его Extension.
```

### Create и edit

```text
1. Extension отправляет сообщение в Go.
2. Go создает request_id.
3. Go вызывает Python ProcessRequest.
4. Python формирует preview или diff и сохраняет pending-изменение.
5. Go передает preview или diff в Extension.
6. Пользователь выбирает approve или reject.
7. Extension отправляет решение в Go.
8. Go вызывает Python ConfirmChange.
9. Python применяет или удаляет изменение.
10. Go возвращает финальный статус Extension.
```

## 9. Ошибки

Бизнес-ошибки возвращаются в `AgentError`, а не строкой без кода.

Минимальный список кодов:

```text
INVALID_REQUEST
PATH_OUTSIDE_WORKSPACE
FILE_NOT_FOUND
FILE_ALREADY_EXISTS
FILE_TOO_LARGE
BINARY_FILE
INVALID_LLM_RESPONSE
LLM_UNAVAILABLE
CHANGE_NOT_FOUND
FILE_CHANGED_AFTER_PREVIEW
INTERNAL_ERROR
```

Использование gRPC status:

- `INVALID_ARGUMENT` — невалидный обязательный параметр;
- `UNAVAILABLE` — Python-сервис или LLM временно недоступен;
- `DEADLINE_EXCEEDED` — истек deadline;
- `INTERNAL` — непредвиденная ошибка сервиса;
- бизнес-ошибка успешно обработанного RPC передается через `AgentError`.

Go не должен показывать пользователю внутренний traceback Python. Полный traceback остается в
логах Python-сервиса.

## 10. Состояние и ограничения MVP

Pending-изменения хранятся в памяти Python-процесса:

```text
request_id -> prepared change
```

Следствия для MVP:

- используется один экземпляр Python-сервиса;
- перезапуск Python удаляет неподтвержденные изменения;
- Go должен считать такие запросы завершившимися ошибкой;
- горизонтальное масштабирование без общего хранилища не поддерживается;
- pending-изменения должны удаляться по TTL, рекомендуемое значение — 15 минут.

Перед применением edit Python должен проверить, что исходный файл не изменился после создания
preview. Для этого можно сохранить SHA-256 исходного содержимого и сравнить его в
`ConfirmChange`.

## 11. Безопасность файлов

Python обязан перед каждым чтением и изменением:

- нормализовать `workspace_root`;
- разрешить symlink через `Path.resolve()`;
- проверить, что итоговый путь находится внутри workspace;
- отклонить бинарный файл;
- проверить лимит размера файла;
- не перезаписывать существующий файл в сценарии create;
- не создавать и не изменять файл до подтверждения пользователя.

Go не должен самостоятельно формировать абсолютный путь из ответа LLM. В gRPC-ответе Python
возвращает только нормализованный относительный `path`.

## 12. Что осталось реализовать в Python

До подключения Go необходимо:

1. Создать транспортонезависимый `AgentService` с методами `process_request` и
   `confirm_change`.
2. Перенести pending-хранилище из `agent/bridge.py` в `AgentService`.
3. Добавить Pydantic-схемы, соответствующие сообщениям из этого документа.
4. Добавить структурированные коды ошибок.
5. Добавить проверку размера и бинарного содержимого файла.
6. Добавить SHA-256 проверку перед применением edit.
7. Добавить TTL для pending-изменений.
8. После утверждения `.proto` реализовать Python gRPC-адаптер над `AgentService`.
9. Добавить интеграционные тесты gRPC без реального вызова LLM.

Существующие orchestrator, scenarios, prompts, LLM client, path validation и diff остаются без
архитектурных изменений.

## 13. Что осталось реализовать в Go

Go-разработчику необходимо:

1. Согласовать и добавить общий `proto/agent.proto`.
2. Сгенерировать Go gRPC-клиент.
3. Добавить конфигурацию `AGENT_GRPC_ADDR`.
4. Проверять Health Python-сервиса.
5. Передавать `request_id`, сообщение, workspace и выбранный файл в `ProcessRequest`.
6. Хранить статусы `processing`, `waiting_confirmation`, `success`, `error`.
7. Передавать approve/reject в `ConfirmChange`.
8. Настроить deadlines и обработку недоступности Python.
9. Возвращать Extension ответы, preview, diff и структурированные ошибки.

## 14. Изменения в VS Code Extension

После подключения Go расширение больше не должно запускать `python -m agent.bridge`.

Текущий `extension/src/agentProcess.ts` заменяется HTTP/WebSocket-клиентом Go backend.
Остальной UI — сообщения, preview, diff и кнопки подтверждения — можно сохранить.

## 15. Критерий готовности интеграции

Интеграция считается готовой, когда через цепочку Extension -> Go -> Python стабильно проходят
четыре сценария:

1. Обычный вопрос возвращает текстовый ответ.
2. Запрос по файлу возвращает объяснение.
3. Создание показывает preview и записывает файл только после approve.
4. Изменение показывает diff и записывает файл только после approve.

Дополнительно должны проходить проверки выхода за workspace, reject, повторного confirm,
недоступного Python-сервиса и изменения файла после preview.
