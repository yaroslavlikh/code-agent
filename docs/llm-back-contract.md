Для каждой ноды фиксируем:

- входной JSON
- выходной JSON
- тип обработки: алгоритмами или ллм

---

## 1.1 Frontend / Chat UI СА Backend API

**Тип обработки:** 

```javascript
algorithm
```

Frontend отправляет пользовательский запрос на backend.

### Request

```javascript
{
  "message": "Объясни, что делает файл src/parser.py",
  "workspace_root": "/Users/user/project",
  "selected_file": null,
  "metadata": {
    "source": "vscode_chat"
  }
}
```

### Response

```javascript
{
  "request_id": "req_001",
  "status": "accepted"
}
```

---

## 1.2 Backend API - Orchestrator

**Тип обработки:** 

```javascript
algorithm
```

Backend API создаёт 

```javascript
request_id
```

 и передаёт запрос в orchestrator.

### Input

```javascript
{
  "request_id": "req_001",
  "message": "Объясни, что делает файл src/parser.py",
  "workspace_root": "/Users/user/project",
  "selected_file": null,
  "metadata": {
    "source": "vscode_chat"
  }
}
```

### Output

```javascript
{
  "request_id": "req_001",
  "status": "processing"
}
```

---

## 1.3 Orchestrator - Request Classifier

**Тип обработки:** 

```javascript
llm
```

 или 

```javascript
algorithm
```

На MVP можно начать с LLM-классификации, но простые случаи можно определять алгоритмически.

### Input

```javascript
{
  "request_id": "req_001",
  "message": "Объясни, что делает файл src/parser.py",
  "selected_file": null
}
```

### Output

```javascript
{
  "request_id": "req_001",
  "request_type": "explain_file",
  "requires_files": true,
  "target_files": ["src/parser.py"],
  "needs_confirmation": false
}
```

### Возможные 

```javascript
chat
explain_file
create_file
edit_file
error
```

---

## 1.4 Orchestrator - Workspace Tools

**Тип обработки:** 

```javascript
algorithm
```

Workspace Tools отвечают за работу с файлами.

---

### 1.4.1 Resolve file path

Используется, когда нужно найти или нормализовать путь к файлу.

#### Input

```javascript
{
  "request_id": "req_001",
  "workspace_root": "/Users/user/project",
  "raw_path": "src/parser.py"
}
```

#### Output

```javascript
{
  "request_id": "req_001",
  "path": "src/parser.py",
  "absolute_path": "/Users/user/project/src/parser.py",
  "exists": true
}
```

---

### 1.4.2 Read file

Используется для 

```javascript
explain_file
```

 и 

```javascript
edit_file
```

.

#### Input

```javascript
{
  "request_id": "req_001",
  "path": "src/parser.py",
  "absolute_path": "/Users/user/project/src/parser.py"
}
```

#### Output

```javascript
{
  "request_id": "req_001",
  "path": "src/parser.py",
  "content": "def parse_input(text):\n    ...",
  "language": "python",
  "size_bytes": 1240
}
```

---

### 1.4.3 Create file

Используется после preview и confirmation.

#### Input

```javascript
{
  "request_id": "req_002",
  "path": "src/utils/date.ts",
  "absolute_path": "/Users/user/project/src/utils/date.ts",
  "content": "export function formatDate(date: Date): string {\n  return date.toISOString().split('T')[0];\n}\n"
}
```

#### Output

```javascript
{
  "request_id": "req_002",
  "status": "created",
  "path": "src/utils/date.ts"
}
```

---

### 1.4.4 Replace file

Используется после diff и confirmation.

#### Input

```javascript
{
  "request_id": "req_003",
  "path": "src/api/client.ts",
  "absolute_path": "/Users/user/project/src/api/client.ts",
  "new_content": "..."
}
```

#### Output

```javascript
{
  "request_id": "req_003",
  "status": "updated",
  "path": "src/api/client.ts"
}
```

---

## 1.5 Orchestrator - Safety Layer

**Тип обработки:** 

```javascript
algorithm
```

Safety Layer проверяет, можно ли работать с файлом.

### Input

```javascript
{
  "request_id": "req_001",
  "workspace_root": "/Users/user/project",
  "path": "src/parser.py",
  "operation": "read"
}
```

### Output: allow

```javascript
{
  "request_id": "req_001",
  "allowed": true,
  "path": "src/parser.py",
  "reason": null
}
```

### Output: block

```javascript
{
  "request_id": "req_001",
  "allowed": false,
  "path": "../secret.txt",
  "reason": "PATH_OUTSIDE_WORKSPACE"
}
```

### Возможные 

```javascript
read
create
edit
delete
```

В MVP 

```javascript
delete
```

 не используется.

---

## 1.6 Orchestrator - LLM Layer

**Тип обработки:** 

```javascript
llm
```

LLM Layer получает подготовленный контекст и возвращает structured response.

---

### 1.6.1 Chat

#### Input

```javascript
{
  "request_id": "req_004",
  "request_type": "chat",
  "message": "Что такое REST API?"
}
```

#### Output

```javascript
{
  "request_id": "req_004",
  "action": "chat",
  "answer": "REST API — это способ взаимодействия между клиентом и сервером через HTTP..."
}
```

---

### 1.6.2 Explain file

#### Input

```javascript
{
  "request_id": "req_001",
  "request_type": "explain_file",
  "message": "Объясни, что делает файл src/parser.py",
  "files": [
    {
      "path": "src/parser.py",
      "language": "python",
      "content": "def parse_input(text):\n    ..."
    }
  ]
}
```

#### Output

```javascript
{
  "request_id": "req_001",
  "action": "chat",
  "answer": "Файл src/parser.py отвечает за парсинг входного текста..."
}
```

---

### 1.6.3 Create file

#### Input

```javascript
{
  "request_id": "req_002",
  "request_type": "create_file",
  "message": "Создай src/utils/date.ts с функцией formatDate",
  "target_path": "src/utils/date.ts",
  "related_files": []
}
```

#### Output

```javascript
{
  "request_id": "req_002",
  "action": "create_file",
  "path": "src/utils/date.ts",
  "content": "export function formatDate(date: Date): string {\n  return date.toISOString().split('T')[0];\n}\n",
  "explanation": "Создана функция форматирования даты."
}
```

---

### 1.6.4 Edit file

#### Input

```javascript
{
  "request_id": "req_003",
  "request_type": "edit_file",
  "message": "В файле src/api/client.ts добавь retry на 3 попытки при статусе 500",
  "files": [
    {
      "path": "src/api/client.ts",
      "language": "typescript",
      "content": "const response = await fetch(url, options);"
    }
  ]
}
```

#### Output

```javascript
{
  "request_id": "req_003",
  "action": "edit_file",
  "path": "src/api/client.ts",
  "new_content": "const response = await fetchWithRetry(url, options, 3);",
  "explanation": "Добавлен вызов fetchWithRetry с 3 попытками."
}
```

---

## 1.7 LLM Layer - Response Parser

**Тип обработки:** 

```javascript
algorithm
```

Response Parser проверяет, что ответ модели валидный.

### Input

```javascript
{
  "request_id": "req_003",
  "raw_llm_response": {
    "action": "edit_file",
    "path": "src/api/client.ts",
    "new_content": "const response = await fetchWithRetry(url, options, 3);",
    "explanation": "Добавлен retry."
  }
}
```

### Output: valid

```javascript
{
  "request_id": "req_003",
  "valid": true,
  "action": "edit_file",
  "path": "src/api/client.ts",
  "new_content": "const response = await fetchWithRetry(url, options, 3);",
  "explanation": "Добавлен retry."
}
```

### Output: invalid

```javascript
{
  "request_id": "req_003",
  "valid": false,
  "error_code": "INVALID_LLM_RESPONSE",
  "message": "LLM вернула невалидный JSON"
}
```

---

## 1.8 Orchestrator - Preview / Confirmation

**Тип обработки:** 

```javascript
algorithm
```

Preview / Confirmation показывает пользователю будущие изменения.

---

### 1.8.1 Preview create file

#### Input

```javascript
{
  "request_id": "req_002",
  "action": "create_file",
  "path": "src/utils/date.ts",
  "content": "export function formatDate(date: Date): string {\n  return date.toISOString().split('T')[0];\n}\n",
  "explanation": "Создана функция форматирования даты."
}
```

#### Output to frontend

```javascript
{
  "request_id": "req_002",
  "status": "waiting_confirmation",
  "preview_type": "create_file",
  "path": "src/utils/date.ts",
  "content": "export function formatDate(date: Date): string {\n  return date.toISOString().split('T')[0];\n}\n",
  "message": "Создать файл src/utils/date.ts?"
}
```

---

### 1.8.2 Preview edit file

#### Input

```javascript
{
  "request_id": "req_003",
  "action": "edit_file",
  "path": "src/api/client.ts",
  "old_content": "const response = await fetch(url, options);",
  "new_content": "const response = await fetchWithRetry(url, options, 3);",
  "explanation": "Добавлен retry."
}
```

#### Output to frontend

```javascript
{
  "request_id": "req_003",
  "status": "waiting_confirmation",
  "preview_type": "diff",
  "path": "src/api/client.ts",
  "diff": "- const response = await fetch(url, options);\n+ const response = await fetchWithRetry(url, options, 3);",
  "message": "Применить изменение в src/api/client.ts?"
}
```

---

## 1.9 Frontend - Confirmation Handler

**Тип обработки:** 

```javascript
algorithm
```

Пользователь подтверждает или отклоняет действие.

### Input: approve

```javascript
{
  "request_id": "req_003",
  "decision": "approve"
}
```

### Input: reject

```javascript
{
  "request_id": "req_003",
  "decision": "reject"
}
```

### Output

```javascript
{
  "request_id": "req_003",
  "decision": "approve",
  "next_step": "apply_change"
}
```

---

## 1.10 Change Applier - Workspace Tools

**Тип обработки:** 

```javascript
algorithm
```

Change Applier применяет только подтверждённые изменения.

### Input

```javascript
{
  "request_id": "req_003",
  "action": "edit_file",
  "path": "src/api/client.ts",
  "new_content": "const response = await fetchWithRetry(url, options, 3);"
}
```

### Output

```javascript
{
  "request_id": "req_003",
  "status": "updated",
  "path": "src/api/client.ts"
}
```

---

## 1.11 Trace Logger

**Тип обработки:** 

```javascript
algorithm
```

Trace Logger получает события от всех ключевых нод.

### Trace event

```javascript
{
  "request_id": "req_003",
  "step": "called_llm",
  "node": "LLM Layer",
  "status": "success",
  "metadata": {
    "request_type": "edit_file",
    "model": "provider/model-name",
    "files_used": ["src/api/client.ts"]
  }
}
```

### Final trace

```javascript
{
  "request_id": "req_003",
  "request_type": "edit_file",
  "steps": [
    "received_user_message",
    "classified_request",
    "validated_path",
    "read_file",
    "called_llm",
    "parsed_llm_response",
    "generated_diff",
    "user_confirmed",
    "applied_change",
    "returned_result"
  ],
  "files_read": ["src/api/client.ts"],
  "files_changed": ["src/api/client.ts"],
  "final_status": "success",
  "error_code": null
}
```

---

## 1.12 Backend API - Frontend / Chat UI

**Тип обработки:** 

```javascript
algorithm
```

Финальный ответ пользователю.

### Chat / explain response

```javascript
{
  "request_id": "req_001",
  "status": "success",
  "response_type": "chat",
  "answer": "Файл src/parser.py отвечает за парсинг входного текста..."
}
```

### Create file response

```javascript
{
  "request_id": "req_002",
  "status": "success",
  "response_type": "file_created",
  "path": "src/utils/date.ts",
  "message": "Файл src/utils/date.ts создан"
}
```

### Edit file response

```javascript
{
  "request_id": "req_003",
  "status": "success",
  "response_type": "file_updated",
  "path": "src/api/client.ts",
  "message": "Файл src/api/client.ts изменён"
}
```

### Error response

```javascript
{
  "request_id": "req_005",
  "status": "error",
  "response_type": "error",
  "error_code": "PATH_OUTSIDE_WORKSPACE",
  "message": "Файл находится вне текущего workspace"
}
```

  