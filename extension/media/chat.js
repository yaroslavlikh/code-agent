const vscode = acquireVsCodeApi();
const messages = document.getElementById("messages");
const empty = document.getElementById("empty");
const composer = document.getElementById("composer");
const input = document.getElementById("messageInput");
const sendButton = document.getElementById("sendButton");
const status = document.getElementById("status");
const statusDot = document.getElementById("statusDot");

let busy = false;
let workingNode;

composer.addEventListener("submit", (event) => {
  event.preventDefault();
  send();
});

input.addEventListener("keydown", (event) => {
  if (event.key === "Enter" && !event.shiftKey) {
    event.preventDefault();
    send();
  }
});

input.addEventListener("input", () => {
  input.style.height = "auto";
  input.style.height = `${Math.min(input.scrollHeight, 132)}px`;
});

window.addEventListener("message", (event) => {
  const message = event.data;
  if (message.type === "working") {
    setBusy(true);
  } else if (message.type === "result") {
    removeWorking();
    appendResult(message.requestId, message.result);
    setBusy(false);
  } else if (message.type === "error") {
    removeWorking();
    appendText("agent error", message.message);
    setBusy(false);
  } else if (message.type === "applied") {
    finishAction(message.requestId, `Применено: ${message.path}`);
  } else if (message.type === "rejected") {
    finishAction(message.requestId, "Изменение отклонено");
  } else if (message.type === "status") {
    status.textContent = message.running ? "Python-агент запущен" : "Готов к работе";
    statusDot.classList.toggle("offline", !message.running);
  } else if (message.type === "clear") {
    messages.replaceChildren(empty);
    empty.hidden = false;
    setBusy(false);
  }
});

function send() {
  const value = input.value.trim();
  if (!value || busy) {
    return;
  }
  empty.hidden = true;
  appendText("user", value);
  input.value = "";
  input.style.height = "auto";
  vscode.postMessage({ type: "send", message: value });
}

function appendResult(requestId, result) {
  const node = document.createElement("article");
  node.className = "message agent";
  node.dataset.requestId = requestId;

  const meta = document.createElement("div");
  meta.className = "meta";
  meta.textContent = result.path || "Ответ";
  node.append(meta);

  if (result.answer || result.explanation) {
    const text = document.createElement("p");
    text.textContent = result.answer || result.explanation;
    node.append(text);
  }

  const preview = result.diff || (result.action === "create_file" ? result.content : null);
  if (preview) {
    const code = document.createElement("pre");
    code.textContent = preview;
    node.append(code);
  }

  if (result.action === "create_file" || result.action === "edit_file") {
    const actions = document.createElement("div");
    actions.className = "actions";
    actions.append(
      actionButton("Применить", "primary", () => postAction("apply", requestId, actions)),
      actionButton("Отклонить", "secondary", () => postAction("reject", requestId, actions)),
    );
    node.append(actions);
  }

  messages.append(node);
  scrollToBottom();
}

function appendText(className, value) {
  const node = document.createElement("article");
  node.className = `message ${className}`;
  const text = document.createElement("p");
  text.textContent = value;
  node.append(text);
  messages.append(node);
  scrollToBottom();
}

function actionButton(label, className, handler) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = className;
  button.textContent = label;
  button.addEventListener("click", handler);
  return button;
}

function postAction(type, requestId, actions) {
  actions.querySelectorAll("button").forEach((button) => (button.disabled = true));
  vscode.postMessage({ type, requestId });
}

function finishAction(requestId, label) {
  const node = messages.querySelector(`[data-request-id="${requestId}"]`);
  const actions = node?.querySelector(".actions");
  if (actions) {
    actions.replaceChildren();
    const meta = document.createElement("span");
    meta.className = "meta";
    meta.textContent = label;
    actions.append(meta);
  }
}

function setBusy(value) {
  busy = value;
  sendButton.disabled = value;
  input.disabled = value;
  if (value) {
    workingNode = document.createElement("article");
    workingNode.className = "message agent working";
    workingNode.textContent = "Обрабатываю запрос...";
    messages.append(workingNode);
    scrollToBottom();
  } else {
    input.focus();
  }
}

function removeWorking() {
  workingNode?.remove();
  workingNode = undefined;
}

function scrollToBottom() {
  messages.scrollTop = messages.scrollHeight;
}
