# Интеграция Python-агента с Go backend

## 1. Целевая архитектура

```text
VS Code Extension
    -> Go backend
    -> gRPC
    -> Python agent
    -> LLM
    -> Python agent
    -> gRPC
    -> Go backend
    -> VS Code Extension
```

Go является доверенной границей workspace. Python не взаимодействует с UI и файловой
системой пользовательского проекта в интеграционном режиме.

Текущие `agent/cli.py`, `agent/bridge.py`, `agent/runner.py` и `agent/tools` остаются локальным
стендом для автономной разработки Python-агента. Go backend их не вызывает.

## 2. Разделение ответственности

### VS Code Extension

- отправляет сообщение пользователя в Go;
- передает текущий workspace и выбранный файл;
- показывает ответ, preview и diff;
- отправляет approve или reject.

### Go backend

- предоставляет API для Extension;
- генерирует `request_id` и хранит статус запроса;
- проверяет и нормализует все пути;
- запрещает выход за пределы workspace, включая symlink;
- проверяет существование, размер и тип файла;
- читает файлы и передает их содержимое Python;
- генерирует preview и diff;
- хранит подготовленные изменения;
- проверяет, что файл не изменился после preview;
- применяет изменения только после approve;
- вызывает Python по gRPC и обрабатывает его недоступность.

### Python agent

- классифицирует пользовательский запрос;
- определяет необходимые целевые файлы;
- получает от Go уже проверенный файловый контекст;
- вызывает нужный LLM-сценарий;
- валидирует структурированный ответ LLM через Pydantic;
- возвращает текстовый ответ, содержимое нового файла или новую версию существующего файла;
- не открывает, не создает и не изменяет файлы в интеграционном режиме.

## 3. Почему файловая безопасность находится в Go

Go уже принимает `workspace_root` от Extension и управляет жизненным циклом запроса. Поэтому
в одном месте должны находиться:

- доверенная граница workspace;
- файловые операции;
- pending-изменения;
- подтверждение пользователя;
- защита от race condition между preview и apply.

Результат LLM всегда считается недоверенным. Go обязан проверять путь из ответа Python и не
должен применять изменение, если путь отличается от ранее проверенного `target_path`.

## 4. gRPC API

Минимальный Python-сервис:

```protobuf
service AgentService {
  rpc ClassifyRequest(ClassifyRequest) returns (ClassifyResponse);
  rpc ExecuteRequest(ExecuteRequest) returns (ExecuteResponse);
  rpc Health(HealthRequest) returns (HealthResponse);
}
```

Общий контракт хранится в одном файле:

```text
proto/agent.proto
```

Go и Python генерируют типы из этого файла. Одинаковые структуры нельзя независимо
описывать вручную в двух языках.

Рекомендуемый адрес Python-сервиса:

```text
AGENT_GRPC_ADDR=127.0.0.1:50051
```

Python-сервис запускается один раз. Go не должен создавать новый Python-процесс для каждого
запроса.

## 5. ClassifyRequest

Первый вызов определяет сценарий и файлы, которые могут понадобиться агенту.

```protobuf
message ClassifyRequest {
  string request_id = 1;
  string message = 2;
  string selected_file = 3;
}

enum RequestType {
  REQUEST_TYPE_UNSPECIFIED = 0;
  REQUEST_TYPE_CHAT = 1;
  REQUEST_TYPE_EXPLAIN_FILE = 2;
  REQUEST_TYPE_CREATE_FILE = 3;
  REQUEST_TYPE_EDIT_FILE = 4;
  REQUEST_TYPE_ERROR = 5;
}

message AgentError {
  string code = 1;
  string message = 2;
}

message ClassifyResponse {
  string request_id = 1;
  RequestType request_type = 2;
  bool requires_files = 3;
  repeated string target_files = 4;
  bool needs_confirmation = 5;
  string reason = 6;
  AgentError error = 7;
}
```

`target_files` — только предположение агента. После получения ответа Go проверяет каждый путь
относительно workspace. Python не получает абсолютный путь workspace.

Пример:

```json
{
  "request_id": "req_001",
  "request_type": "REQUEST_TYPE_EXPLAIN_FILE",
  "requires_files": true,
  "target_files": ["src/parser.py"],
  "needs_confirmation": false
}
```

## 6. Подготовка контекста в Go

После классификации Go выполняет алгоритмическую часть.

Для `chat` файловый контекст не нужен.

Для `explain_file` и `edit_file` Go:

1. проверяет путь;
2. проверяет существование файла;
3. проверяет размер и отсутствие бинарного содержимого;
4. читает файл;
5. при необходимости читает явно связанные файлы на один уровень;
6. передает содержимое Python через `ExecuteRequest`.

Для `create_file` Go:

1. проверяет целевой путь;
2. проверяет, что файл еще не существует;
3. не создает файл до approve;
4. передает Python только нормализованный относительный `target_path`.

## 7. ExecuteRequest

```protobuf
message FileContext {
  string path = 1;
  string language = 2;
  string content = 3;
}

message ExecuteRequest {
  string request_id = 1;
  RequestType request_type = 2;
  string message = 3;
  string target_path = 4;
  repeated FileContext files = 5;
}

enum AgentAction {
  AGENT_ACTION_UNSPECIFIED = 0;
  AGENT_ACTION_CHAT = 1;
  AGENT_ACTION_CREATE_FILE = 2;
  AGENT_ACTION_EDIT_FILE = 3;
}

message ExecuteResponse {
  string request_id = 1;
  AgentAction action = 2;
  string answer = 3;
  string path = 4;
  string content = 5;
  string new_content = 6;
  string explanation = 7;
  AgentError error = 8;
}
```

Поля ответа:

- `chat` и `explain_file` используют `answer`;
- `create_file` использует `path` и `content`;
- `edit_file` использует `path` и `new_content`;
- `path` обязан совпадать с `target_path` из запроса;
- Python не возвращает абсолютные пути;
- Python не генерирует diff и не применяет изменение.

## 8. Обработка результата в Go

### Chat и explain_file

Go передает `answer` в Extension и завершает запрос со статусом `success`.

### Create file

Go:

1. проверяет совпадение `response.path` и ранее проверенного `target_path`;
2. сохраняет `content` как pending-изменение;
3. возвращает Extension preview и статус `waiting_confirmation`;
4. после approve повторно проверяет путь и создает файл;
5. после reject удаляет pending-изменение без записи.

### Edit file

Go:

1. проверяет совпадение пути;
2. строит diff между исходным `content` и `new_content`;
3. сохраняет новую версию и SHA-256 исходного файла;
4. возвращает Extension diff и статус `waiting_confirmation`;
5. после approve проверяет SHA-256 и заменяет файл;
6. после reject удаляет pending-изменение.

Python повторно не вызывается для approve или reject.

## 9. Health

```protobuf
message HealthRequest {}

message HealthResponse {
  bool ready = 1;
  string provider = 2;
  string model = 3;
}
```

Health-check проверяет запуск Python, конфигурацию и наличие обязательного API-токена. Он не
должен отправлять запрос в LLM.

## 10. Ошибки Python-агента

Python возвращает только ошибки своей зоны ответственности:

```text
INVALID_REQUEST
INVALID_REQUEST_TYPE
INVALID_LLM_RESPONSE
LLM_UNAVAILABLE
TARGET_PATH_MISMATCH
INTERNAL_ERROR
```

Ошибки файлов и workspace формирует Go:

```text
PATH_OUTSIDE_WORKSPACE
FILE_NOT_FOUND
FILE_ALREADY_EXISTS
FILE_TOO_LARGE
BINARY_FILE
FILE_CHANGED_AFTER_PREVIEW
CHANGE_NOT_FOUND
```

Go не показывает пользователю Python traceback. Полный traceback остается в логах
Python-сервиса.

## 11. Deadline и повторные вызовы

Рекомендуемый deadline:

- `ClassifyRequest` — 30 секунд;
- `ExecuteRequest` — 120 секунд;
- `Health` — 3 секунды.

Автоматический retry LLM-запросов необходимо согласовать отдельно. Повтор `ExecuteRequest`
может потратить токены и вернуть отличающийся результат, поэтому Go не должен повторять его
без ограничения количества попыток.

## 12. Что осталось реализовать в Python

1. Создать транспортонезависимый сервис с методами `classify_request` и `execute_request`.
2. Добавить Pydantic-схемы запросов и ответов из этого документа.
3. Вызывать существующие orchestrator и scenarios без `AgentRunner` и файловых tools.
4. Добавить структурированные ошибки LLM-слоя.
5. После согласования `proto/agent.proto` добавить тонкий gRPC-адаптер.
6. Добавить тесты сервиса и gRPC без реальных LLM-запросов.

Существующие `AgentRunner`, CLI, bridge и Python file tools остаются только для локальной
отладки и не являются частью контракта с Go.

## 13. Что осталось реализовать в Go

1. Добавить и согласовать `proto/agent.proto`.
2. Сгенерировать Go gRPC-клиент.
3. Реализовать проверку границ workspace и symlink.
4. Реализовать чтение, создание и замену файлов.
5. Реализовать лимит размера и проверку бинарных файлов.
6. Реализовать построение diff.
7. Реализовать pending-хранилище и approve/reject.
8. Реализовать SHA-256 проверку файла перед apply.
9. Добавить конфигурацию адреса Python-сервиса и deadlines.
10. Преобразовывать gRPC-ответ Python в API-ответ для Extension.

## 14. Изменения в VS Code Extension

После подключения Go расширение перестает запускать `python -m agent.bridge`.

Текущий `extension/src/agentProcess.ts` заменяется клиентом Go API. Чатовый UI, preview, diff
и кнопки подтверждения можно оставить.

## 15. Критерий готовности

Интеграция готова, когда через Extension -> Go -> Python проходят четыре сценария:

1. Chat возвращает ответ.
2. Explain получает проверенное Go содержимое файла и возвращает объяснение.
3. Create показывает preview и создает файл в Go только после approve.
4. Edit показывает сформированный Go diff и изменяет файл только после approve.

Также проверяются выход за workspace, symlink, reject, повторный approve, изменение файла после
preview, невалидный ответ LLM и недоступность Python-сервиса.
