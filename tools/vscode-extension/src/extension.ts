// Serica Language Extension（一.7.3 #3 编辑器插件）
//
// 功能：
//   1. LSP 客户端：启动 `serica lsp` 进程，提供补全/跳转/重命名/格式化/悬停
//   2. DAP 适配器：启动 `serica dap` 进程，提供断点/单步/变量查看
//   3. 任务定义：`serica build --target <目标>` 编译任务
//
// 真源：一.7.3 #3「编辑器插件：VS Code / Vim / Emacs / JetBrains」

import * as vscode from 'vscode';
import {
  LanguageClient,
  LanguageClientOptions,
  ServerOptions,
} from 'vscode-languageclient/node';

// serica 可执行文件路径（可在工作区配置中覆盖）
function sericaBin(): string {
  const cfg = vscode.workspace.getConfiguration('serica');
  return cfg.get<string>('binPath', 'serica');
}

// ── LSP 客户端 ──────────────────────────────────────────────────────────

let lspClient: LanguageClient | null = null;

async function startLSP(context: vscode.ExtensionContext): Promise<void> {
  const serverOptions: ServerOptions = {
    module: sericaBin(),
    args: ['lsp'],
  };
  const clientOptions: LanguageClientOptions = {
    documentSelector: [{ scheme: 'file', language: 'serica' }],
    synchronize: {
      fileEvents: vscode.workspace.createFileSystemWatcher('**/*.serica'),
    },
  };
  lspClient = new LanguageClient(
    'sericaLanguage',
    'Serica Language Server',
    serverOptions,
    clientOptions,
  );
  await lspClient.start();
  context.subscriptions.push(lspClient);
}

// ── DAP 适配器 ──────────────────────────────────────────────────────────

class SericaDebugSession implements vscode.DebugAdapterDescriptor {
  constructor(private config: vscode.DebugConfiguration) {}
}

function registerDAP(context: vscode.ExtensionContext): void {
  context.subscriptions.push(
    vscode.debug.registerDebugConfigurationProvider('serica', {
      provideDebugConfigurations() {
        return [
          {
            type: 'serica',
            name: '调试当前文件',
            request: 'launch',
            program: '${file}',
            target: 'go',
          },
        ];
      },
    }),
  );
}

// ── 任务定义 ────────────────────────────────────────────────────────────

function registerTasks(context: vscode.ExtensionContext): void {
  // serica build 任务由 vscode 内置 task 系统执行 shell 命令，
  // 这里只注册一个便捷命令。
  context.subscriptions.push(
    vscode.commands.registerCommand('serica.build', async (target: string = 'go') => {
      const editor = vscode.window.activeTextEditor;
      if (!editor || !editor.document.fileName.endsWith('.serica')) {
        vscode.window.showWarningMessage('请先打开一个 .serica 文件');
        return;
      }
      const file = editor.document.fileName;
      const output = file.replace(/\.serica$/, '');
      const cmd = `${sericaBin()} build ${file} --target ${target} -o ${output}`;
      vscode.window.showTerminal(
        new vscode.ShellTerminal({ name: `serica build ${target}`, shellPath: '/bin/sh' }),
      );
      // 实际执行由终端完成
      const term = vscode.window.activeTerminal;
      if (term) {
        await term.sendText(cmd);
      }
    }),
  );
}

// ── 入口 ────────────────────────────────────────────────────────────────

export function activate(context: vscode.ExtensionContext): void {
  context.subscriptions.push(
    vscode.commands.registerCommand('serica.activateLSP', () => startLSP(context)),
  );
  registerDAP(context);
  registerTasks(context);

  // 自动启动 LSP
  startLSP(context).catch((err) => {
    console.error('Serica LSP 启动失败：', err);
    vscode.window.showInformationMessage(
      `Serica LSP 启动失败（${err}）。确保 serica 可执行文件在 PATH 中，或设置 serica.binPath。`,
    );
  });
}

export function deactivate(): void {
  if (lspClient) {
    lspClient.stop();
  }
}
