import { randomBytes } from "node:crypto";
import * as path from "node:path";
import * as vscode from "vscode";

import { AgentProcess } from "./agentProcess";

export function activate(context: vscode.ExtensionContext): void {
  const output = vscode.window.createOutputChannel("Code Agent");
  const provider = new ChatViewProvider(context.extensionUri, output);

  context.subscriptions.push(
    output,
    provider,
    vscode.window.registerWebviewViewProvider(ChatViewProvider.viewType, provider, {
      webviewOptions: { retainContextWhenHidden: true },
    }),
    vscode.commands.registerCommand("codeAgent.newChat", () => provider.newChat()),
  );
}

export function deactivate(): void {}

class ChatViewProvider implements vscode.WebviewViewProvider, vscode.Disposable {
  static readonly viewType = "codeAgent.chat";

  private view: vscode.WebviewView | undefined;
  private agent: AgentProcess | undefined;

  constructor(
    private readonly extensionUri: vscode.Uri,
    private readonly output: vscode.OutputChannel,
  ) {}

  resolveWebviewView(view: vscode.WebviewView): void {
    this.view = view;
    view.webview.options = {
      enableScripts: true,
      localResourceRoots: [vscode.Uri.joinPath(this.extensionUri, "media")],
    };
    view.webview.html = this.getHtml(view.webview);
    view.webview.onDidReceiveMessage((message) => this.handleMessage(message));
  }

  newChat(): void {
    this.agent?.restart();
    this.postMessage({ type: "clear" });
  }

  dispose(): void {
    this.agent?.dispose();
  }

  private async handleMessage(message: Record<string, string>): Promise<void> {
    try {
      if (message.type === "send") {
        await this.sendMessage(message.message);
      } else if (message.type === "apply") {
        await this.applyChange(message.requestId);
      } else if (message.type === "reject") {
        await this.agent?.reject(message.requestId);
        this.postMessage({ type: "rejected", requestId: message.requestId });
      } else if (message.type === "openFile") {
        await this.openFile(message.path);
      }
    } catch (error) {
      this.postMessage({
        type: "error",
        requestId: message.requestId,
        message: error instanceof Error ? error.message : String(error),
      });
    }
  }

  private async sendMessage(message: string): Promise<void> {
    const workspace = this.workspacePath();
    const agent = this.getAgent(workspace);
    const selectedFile = this.selectedFile(workspace);

    this.postMessage({ type: "working" });
    const response = await agent.processMessage(message, selectedFile);
    this.postMessage({
      type: "result",
      requestId: response.requestId,
      result: response.result,
    });
  }

  private async applyChange(requestId: string): Promise<void> {
    const workspace = this.workspacePath();
    const appliedPath = await this.getAgent(workspace).apply(requestId);
    this.postMessage({ type: "applied", requestId, path: appliedPath });
    if (appliedPath) {
      await this.openFile(appliedPath);
    }
  }

  private getAgent(workspace: string): AgentProcess {
    if (!this.agent) {
      this.agent = new AgentProcess(workspace, this.output, (running) => {
        this.postMessage({ type: "status", running });
      });
    }
    return this.agent;
  }

  private workspacePath(): string {
    const workspace = vscode.workspace.workspaceFolders?.[0];
    if (!workspace) {
      throw new Error("Открой папку проекта в VS Code");
    }
    return workspace.uri.fsPath;
  }

  private selectedFile(workspace: string): string | undefined {
    const editor = vscode.window.activeTextEditor;
    if (!editor) {
      return undefined;
    }
    const relative = path.relative(workspace, editor.document.uri.fsPath);
    return relative.startsWith("..") ? undefined : relative.split(path.sep).join("/");
  }

  private async openFile(relativePath: string): Promise<void> {
    const file = vscode.Uri.file(path.join(this.workspacePath(), relativePath));
    await vscode.window.showTextDocument(await vscode.workspace.openTextDocument(file));
  }

  private postMessage(message: Record<string, unknown>): void {
    void this.view?.webview.postMessage(message);
  }

  private getHtml(webview: vscode.Webview): string {
    const nonce = randomBytes(16).toString("hex");
    const styleUri = webview.asWebviewUri(vscode.Uri.joinPath(this.extensionUri, "media", "chat.css"));
    const scriptUri = webview.asWebviewUri(vscode.Uri.joinPath(this.extensionUri, "media", "chat.js"));

    return `<!doctype html>
<html lang="ru">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src ${webview.cspSource}; script-src 'nonce-${nonce}';">
  <link rel="stylesheet" href="${styleUri}">
  <title>Code Agent</title>
</head>
<body>
  <main class="shell">
    <header class="header">
      <div>
        <h1>Code Agent</h1>
        <p id="status">Готов к работе</p>
      </div>
      <span class="status-dot" id="statusDot" aria-hidden="true"></span>
    </header>

    <section class="messages" id="messages" aria-live="polite">
      <div class="empty" id="empty">
        <strong>Работаем с текущим workspace</strong>
        <span>Спроси о коде или попроси подготовить изменение.</span>
      </div>
    </section>

    <form class="composer" id="composer">
      <textarea id="messageInput" rows="1" aria-label="Сообщение" placeholder="Спросить Code Agent..."></textarea>
      <button class="send" id="sendButton" type="submit" title="Отправить" aria-label="Отправить">↑</button>
    </form>
  </main>
  <script nonce="${nonce}" src="${scriptUri}"></script>
</body>
</html>`;
  }
}
