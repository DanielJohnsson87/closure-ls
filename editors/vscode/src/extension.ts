import * as fs from "fs";
import * as path from "path";
import * as os from "os";
import {
  ExtensionContext,
  window,
  workspace,
} from "vscode";
import {
  LanguageClient,
  LanguageClientOptions,
  ServerOptions,
} from "vscode-languageclient/node";

let client: LanguageClient | undefined;
const outputChannel = window.createOutputChannel("Closure LS");

function getServerPath(context: ExtensionContext): string {
  const platform = os.platform();
  const arch = os.arch();

  let platformDir: string;
  switch (platform) {
    case "darwin":
      platformDir = arch === "arm64" ? "darwin-arm64" : "darwin-amd64";
      break;
    case "linux":
      platformDir = "linux-amd64";
      break;
    case "win32":
      platformDir = "windows-amd64";
      break;
    default:
      throw new Error(`Unsupported platform: ${platform}-${arch}`);
  }

  const ext = platform === "win32" ? ".exe" : "";
  return path.join(context.extensionPath, "bin", platformDir, `closure-ls${ext}`);
}

export async function activate(context: ExtensionContext) {
  const serverPath = getServerPath(context);
  outputChannel.appendLine(`Server binary: ${serverPath}`);

  if (!fs.existsSync(serverPath)) {
    const msg = `Closure LS binary not found at ${serverPath}`;
    outputChannel.appendLine(msg);
    window.showErrorMessage(msg);
    return;
  }

  // Ensure the binary is executable on unix platforms
  if (os.platform() !== "win32") {
    try {
      fs.chmodSync(serverPath, 0o755);
    } catch {
      // ignore — may already be executable
    }
  }

  const workspaceFolder = workspace.workspaceFolders?.[0]?.uri.fsPath;

  const serverOptions: ServerOptions = {
    run: { command: serverPath, options: { cwd: workspaceFolder } },
    debug: { command: serverPath, options: { cwd: workspaceFolder } },
  };

  const clientOptions: LanguageClientOptions = {
    documentSelector: [{ scheme: "file", language: "javascript" }],
    synchronize: {
      fileEvents: workspace.createFileSystemWatcher("**/*.js"),
    },
    outputChannel,
  };

  client = new LanguageClient(
    "closureLS",
    "Closure Language Server",
    serverOptions,
    clientOptions
  );

  try {
    await client.start();
    outputChannel.appendLine("Client started successfully");
  } catch (err) {
    const msg = `Closure LS failed to start: ${err}`;
    outputChannel.appendLine(msg);
    window.showErrorMessage(msg);
    client = undefined;
  }
}

export async function deactivate() {
  if (client) {
    await client.stop();
    client = undefined;
  }
}
