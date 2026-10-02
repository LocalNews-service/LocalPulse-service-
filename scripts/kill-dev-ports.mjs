import { execSync } from "node:child_process";

const ports = process.argv.slice(2).map(Number).filter(Boolean);
const targets = ports.length ? ports : [3001, 8080, 8081];

function killOnWindows(port) {
  try {
    const out = execSync(`netstat -ano | findstr :${port}`, { encoding: "utf8" });
    const pids = new Set();
    for (const line of out.split("\n")) {
      const match = line.trim().match(/\s+(\d+)\s*$/);
      if (match?.[1] && match[1] !== "0") pids.add(match[1]);
    }
    for (const pid of pids) {
      execSync(`taskkill /PID ${pid} /F`, { stdio: "ignore" });
      console.log(`[kill-dev-ports] Zatrzymano PID ${pid} (port ${port})`);
    }
  } catch {
    // brak procesu na porcie
  }
}

for (const port of targets) {
  if (process.platform === "win32") {
    killOnWindows(port);
  } else {
    try {
      execSync(`lsof -ti :${port} | xargs kill -9`, { stdio: "ignore", shell: true });
    } catch {
      // ignore
    }
  }
}
