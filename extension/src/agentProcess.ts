import { ChildProcessWithoutNullStreams, spawn } from "node:child_process";
import { randomUUID } from "node:crypto";
import { existsSync } from "node:fs";
import * as path from "node:path";
import * as readline from "node:readline";
import * as vscode from "vscode";

type PendingRequest = {
  resolve: (value: BridgeResponse) => void;
  reject: (reason: Error) => void;
};

export type AgentResult = {
  action: "chat" | "create_file" | "edit_file";
  answer: string | null;
  path: string | null;
  content: string | null;
  diff: string | null;
  explanation: string | null;
};

export type BridgeResponse = {
  id: string;
  ok: boolean;
  result?: AgentResult;
  applied_path?: string;
  rejected_path?: string;
  error?: string;
};

export class AgentProcess implements vscode.Disposable {
  private process: ChildProcessWithoutNullStreams | undefined;
  private readonly pending = new Map<string, PendingRequest>();

  constructor(
    private readonly workspace: string,
    private readonly output: vscode.OutputChannel,
    private readonly onStatus: (running: boolean) => void,
  ) {}

  async processMessage(message: string, selectedFile?: string): Promise<{ requestId: string; result: AgentResult }> {
    const requestId = randomUUID();
    const response = await this.request({
      id: requestId,
      type: "process",
      message,
      selected_file: selectedFile,
    });
    if (!response.result) {
      throw new Error("Python-агент вернул пустой результат");
    }
    return { requestId, result: response.result };
  }

  async apply(requestId: string): Promise<string> {
    const response = await this.request({ id: randomUUID(), type: "apply", request_id: requestId });
    return response.applied_path ?? "";
  }

  async reject(requestId: string): Promise<void> {
    await this.request({ id: randomUUID(), type: "reject", request_id: requestId });
  }

  restart(): void {
    this.dispose();
  }

  dispose(): void {
    this.process?.kill();
    this.process = undefined;
    this.failPending(new Error("Процесс Python-агента остановлен"));
    this.onStatus(false);
  }

  private request(payload: Record<string, unknown>): Promise<BridgeResponse> {
    this.ensureStarted();
    const id = String(payload.id);
    return new Promise((resolve, reject) => {
      this.pending.set(id, { resolve, reject });
      this.process!.stdin.write(`${JSON.stringify(payload)}\n`);
    });
  }

  private ensureStarted(): void {
    if (this.process) {
      return;
    }

    const configured = vscode.workspace.getConfiguration("codeAgent").get<string>("pythonPath", "").trim();
    const defaultPython = path.join(
      this.workspace,
      ".venv",
      process.platform === "win32" ? "Scripts/python.exe" : "bin/python",
    );
    const python = configured || defaultPython;
    if (!existsSync(python)) {
      throw new Error(`Python не найден: ${python}. Выполни make install-python или укажи codeAgent.pythonPath.`);
    }

    this.output.appendLine(`Запуск Python-агента: ${python}`);
    this.process = spawn(python, ["-m", "agent.bridge", this.workspace], {
      cwd: this.workspace,
      env: process.env,
    });
    this.onStatus(true);

    readline.createInterface({ input: this.process.stdout }).on("line", (line) => this.handleLine(line));
    this.process.stderr.on("data", (chunk) => this.output.append(chunk.toString()));
    this.process.on("exit", (code) => {
      this.output.appendLine(`Python-агент завершился с кодом ${code ?? "unknown"}`);
      this.process = undefined;
      this.failPending(new Error("Python-агент неожиданно завершился"));
      this.onStatus(false);
    });
  }

  private handleLine(line: string): void {
    let response: BridgeResponse;
    try {
      response = JSON.parse(line) as BridgeResponse;
    } catch {
      this.output.appendLine(`Некорректный ответ Python: ${line}`);
      return;
    }

    const pending = this.pending.get(response.id);
    if (!pending) {
      return;
    }
    this.pending.delete(response.id);
    if (response.ok) {
      pending.resolve(response);
    } else {
      pending.reject(new Error(response.error || "Неизвестная ошибка Python-агента"));
    }
  }

  private failPending(error: Error): void {
    for (const pending of this.pending.values()) {
      pending.reject(error);
    }
    this.pending.clear();
  }
}
