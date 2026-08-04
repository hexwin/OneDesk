import { spawn, type ChildProcess } from "node:child_process";
import { EventEmitter } from "node:events";

export interface ClaudeProcessEvents {
  stdout: [string];
  stderr: [string];
  exit: [number | null];
  error: [Error];
}

export interface ClaudeProcessOptions {
  cwd?: string;
}

/**
 * Manages a single Claude CLI subprocess.
 * Uses `claude -p --output-format stream-json` for streaming output.
 * Supports session reuse via --resume flag.
 */
export class ClaudeProcess extends EventEmitter<ClaudeProcessEvents> {
  private proc: ChildProcess | null = null;
  private readonly prompt: string;
  private readonly resumeSessionId?: string;
  private readonly cwd?: string;
  private stdoutBuffer = "";
  private capturedSessionId?: string;

  constructor(prompt: string, resumeSessionId?: string, options?: ClaudeProcessOptions) {
    super();
    this.prompt = prompt;
    this.resumeSessionId = resumeSessionId;
    this.cwd = options?.cwd;
  }

  /** Returns the session ID captured from the CLI output (for reuse). */
  get sessionId(): string | undefined {
    return this.capturedSessionId;
  }

  start(): void {
    const args = ["-p", "--verbose", "--output-format", "stream-json"];
    if (this.resumeSessionId) {
      args.push("--resume", this.resumeSessionId);
    }

    // On Windows, npm global CLIs are *.cmd shims. spawn() without shell
    // looks for claude.exe only and fails with ENOENT.
    const isWin = process.platform === "win32";
    const proc = spawn("claude", args, {
      stdio: ["pipe", "pipe", "pipe"],
      cwd: this.cwd,
      env: { ...process.env },
      shell: isWin,
      windowsHide: true,
    });

    this.proc = proc;

    // Write the prompt and close stdin
    proc.stdin?.write(this.prompt);
    proc.stdin?.end();

    proc.stdout?.on("data", (chunk: Buffer) => {
      this.stdoutBuffer += chunk.toString("utf-8");
      // Process line-buffered JSON
      const lines = this.stdoutBuffer.split("\n");
      this.stdoutBuffer = lines.pop() || "";
      for (const line of lines) {
        const trimmed = line.trim();
        if (trimmed) {
          // Capture session_id from init message
          if (!this.capturedSessionId) {
            try {
              const parsed = JSON.parse(trimmed);
              if (parsed.type === "system" && parsed.subtype === "init" && parsed.session_id) {
                this.capturedSessionId = parsed.session_id;
              }
            } catch {}
          }
          this.emit("stdout", trimmed);
        }
      }
    });

    proc.stderr?.on("data", (chunk: Buffer) => {
      this.emit("stderr", chunk.toString("utf-8"));
    });

    proc.on("error", (err) => {
      this.emit("error", err);
    });

    proc.on("exit", (code) => {
      // Flush remaining stdout buffer
      if (this.stdoutBuffer.trim()) {
        this.emit("stdout", this.stdoutBuffer.trim());
        this.stdoutBuffer = "";
      }
      this.emit("exit", code);
    });
  }

  kill(): boolean {
    if (!this.proc || this.proc.killed) {
      return false;
    }
    this.proc.kill("SIGTERM");
    return true;
  }

  get pid(): number | undefined {
    return this.proc?.pid;
  }

  get running(): boolean {
    return this.proc !== null && !this.proc.killed;
  }
}
