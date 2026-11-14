import { spawn, execSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const rootDir = path.dirname(fileURLToPath(import.meta.url));
const webDir = path.join(rootDir, 'web');

const args = process.argv.slice(2);
const noBrowser = args.includes('--no-browser') || args.includes('-NoBrowser');
const smokeTest = args.includes('--smoke-test');
const forceBuild = args.includes('--build') || args.includes('-Build');
const prodMode = args.includes('--prod') || args.includes('-Prod');
const listenIdx = args.findIndex((a) => a === '--listen' || a === '-BackendListen');
const backendListen = listenIdx >= 0 && args[listenIdx + 1] ? args[listenIdx + 1] : '127.0.0.1:8787';
const portIdx = args.findIndex((a) => a === '--port' || a === '-FrontendPort');
const frontendPort = portIdx >= 0 && args[portIdx + 1] ? Number(args[portIdx + 1]) : 5173;
const piIdx = args.findIndex((a) => a === '--pi' || a === '-PiPath');
const piPath = piIdx >= 0 && args[piIdx + 1] ? args[piIdx + 1] : path.join(rootDir, 'agent/node_modules/@earendil-works/pi-coding-agent/dist/bundle/cli.js');

function sleep(ms) {
  return new Promise((r) => setTimeout(r, ms));
}

async function waitHttpOk(url, maxAttempts = 45, intervalMs = 300) {
  for (let i = 0; i < maxAttempts; i++) {
    try {
      const res = await fetch(url);
      if (res.ok) return true;
    } catch {}
    await sleep(intervalMs);
  }
  return false;
}

function browserHostFromListen(listen) {
  const [host, port] = listen.split(':');
  if (!host || host === '0.0.0.0' || host === '::') {
    return `127.0.0.1:${port || '8787'}`;
  }
  return listen;
}

function openBrowser(url) {
  try {
    if (process.platform === 'win32') {
      spawn('cmd.exe', ['/c', 'start', '', url], { detached: true, stdio: 'ignore' }).unref();
    } else if (process.platform === 'darwin') {
      spawn('open', [url], { detached: true, stdio: 'ignore' }).unref();
    } else {
      spawn('xdg-open', [url], { detached: true, stdio: 'ignore' }).unref();
    }
  } catch {}
}

async function main() {
  if (!fs.existsSync(piPath) && piIdx < 0) {
    execSync(process.platform === 'win32' ? 'npm.cmd ci' : 'npm ci', { cwd: path.join(rootDir, 'agent'), stdio: 'inherit' });
  }
  if (!fs.existsSync(piPath)) throw new Error(`Pi CLI 不存在：${piPath}`);
  console.log('\x1b[36m============================================================\x1b[0m');
  console.log(
    prodMode
      ? '\x1b[33m  PriceMap (new-api-pricemap) · 单进程低内存生产模式\x1b[0m'
      : '\x1b[33m  PriceMap (new-api-pricemap) · 一键启动工作台\x1b[0m',
  );
  console.log('\x1b[36m============================================================\x1b[0m');

  // 1. Ensure web dependencies & (in --prod mode) static dist
  if (!fs.existsSync(path.join(webDir, 'node_modules'))) {
    console.log('\x1b[33m[1/4] 首次运行，正在安装前端依赖 (web/node_modules)...\x1b[0m');
    execSync(process.platform === 'win32' ? 'npm.cmd install' : 'npm install', {
      cwd: webDir,
      stdio: 'inherit',
    });
  } else {
    console.log('\x1b[32m[1/4] 前端依赖已就绪 (web/node_modules)\x1b[0m');
  }

  const webDistIndex = path.join(webDir, 'dist', 'index.html');
  if (prodMode && (forceBuild || !fs.existsSync(webDistIndex))) {
    console.log('\x1b[36m[1.5/4] 正在编译前端生产静态包 (web/dist)...\x1b[0m');
    execSync(process.platform === 'win32' ? 'npm.cmd run build' : 'npm run build', {
      cwd: webDir,
      stdio: 'inherit',
    });
  }

  // 2. Build & Start Go Backend
  const binDir = path.join(rootDir, 'bin');
  if (!fs.existsSync(binDir)) {
    fs.mkdirSync(binDir, { recursive: true });
  }
  const backendBin = path.join(binDir, process.platform === 'win32' ? 'backend.exe' : 'backend');
  console.log('\x1b[36m[2/4] 正在同步编译 Go 后端可执行文件...\x1b[0m');
  try {
    execSync(`go build -trimpath -ldflags="-s -w" -o "${backendBin}" ./cmd/server`, {
      cwd: rootDir,
      stdio: 'inherit',
    });
  } catch {
    throw new Error('编译后端失败，启动已停止');
  }

  const goArgs = ['-listen', backendListen, '-web', path.join(webDir, 'dist')];
  if (piPath) {
    goArgs.push('-pi', piPath);
  }
  const localBackendHost = browserHostFromListen(backendListen);
  console.log(`\x1b[36m[3/4] 正在启动 Go 服务 (http://${localBackendHost})...\x1b[0m`);
  const backendProc = spawn(backendBin, goArgs, {
    cwd: rootDir,
    stdio: ['ignore', 'pipe', 'pipe'],
  });
  backendProc.stdout.on('data', (d) => process.stdout.write(`\x1b[90m[backend]\x1b[0m ${d}`));
  backendProc.stderr.on('data', (d) => process.stderr.write(`\x1b[90m[backend]\x1b[0m ${d}`));

  if (prodMode) {
    let shuttingDown = false;
    const cleanup = (exitCode = 0) => {
      if (shuttingDown) return;
      shuttingDown = true;
      console.log('\n\x1b[33m正在关闭 PriceMap 服务...\x1b[0m');
      try { backendProc.kill(); } catch {}
      setTimeout(() => process.exit(exitCode), 80);
    };
    process.on('SIGINT', () => cleanup());
    process.on('SIGTERM', () => cleanup());
    backendProc.on('exit', (code) => {
      if (!shuttingDown) {
        console.error(`\x1b[31mGo 服务进程已退出 (code=${code})\x1b[0m`);
        cleanup(code || 1);
      }
    });

    const prodUrl = `http://${localBackendHost}`;
    const ok = await waitHttpOk(`${prodUrl}/healthz`);
    if (!ok) {
      console.error(`\x1b[31m启动超时，请检查端口 ${backendListen} 是否被其他程序占用。\x1b[0m`);
      cleanup(1);
      return;
    }
    console.log('\n\x1b[32m✓ PriceMap 单进程低内存生产模式已就绪（无常驻 Vite 进程）！\x1b[0m');
    console.log(`  \x1b[36m访问地址    :\x1b[0m ${prodUrl}`);
    console.log(`  \x1b[36m健康检查    :\x1b[0m ${prodUrl}/healthz`);
    console.log('  \x1b[33m按 Ctrl + C 可停止服务\x1b[0m\n');
    if (!noBrowser) openBrowser(prodUrl);
    if (smokeTest) cleanup();
    return;
  }

  // 3. Start Vite Frontend (Dev Mode)
  const viteBin = path.join(webDir, 'node_modules', 'vite', 'bin', 'vite.js');
  const frontendUrl = `http://127.0.0.1:${frontendPort}`;
  console.log(`\x1b[36m[4/4] 正在启动 Vite 前端开发服务 (${frontendUrl})...\x1b[0m`);
  const viteProc = spawn(
    process.execPath,
    [viteBin, '--host', '127.0.0.1', '--port', String(frontendPort), '--strictPort'],
    {
      cwd: webDir,
      env: { ...process.env, PRICEMAP_BACKEND_URL: `http://${localBackendHost}` },
      stdio: ['ignore', 'pipe', 'pipe'],
    }
  );
  viteProc.stdout.on('data', (d) => process.stdout.write(`\x1b[36m[web]\x1b[0m ${d}`));
  viteProc.stderr.on('data', (d) => process.stderr.write(`\x1b[36m[web]\x1b[0m ${d}`));

  let shuttingDown = false;
  const cleanup = (exitCode = 0) => {
    if (shuttingDown) return;
    shuttingDown = true;
    console.log('\n\x1b[33m正在关闭 PriceMap 前后端服务...\x1b[0m');
    try { viteProc.kill(); } catch {}
    try { backendProc.kill(); } catch {}
    setTimeout(() => process.exit(exitCode), 80);
  };

  process.on('SIGINT', () => cleanup());
  process.on('SIGTERM', () => cleanup());
  backendProc.on('exit', (code) => {
    if (!shuttingDown) {
      console.error(`\x1b[31mGo 后端进程已退出 (code=${code})\x1b[0m`);
      cleanup(code || 1);
    }
  });
  viteProc.on('exit', (code) => {
    if (!shuttingDown) {
      console.error(`\x1b[31mVite 前端进程已退出 (code=${code})\x1b[0m`);
      cleanup(code || 1);
    }
  });

  const [backendOk, frontendOk] = await Promise.all([
    waitHttpOk(`http://${localBackendHost}/healthz`),
    waitHttpOk(frontendUrl),
  ]);

  if (!backendOk || !frontendOk) {
    console.error('\x1b[31m启动超时，请检查端口 8787 / 5173 是否被其他程序占用。\x1b[0m');
    cleanup(1);
    return;
  }

  console.log('\n\x1b[32m✓ PriceMap 前后端已全部启动就绪！\x1b[0m');
  console.log(`  \x1b[36m前端工作台 :\x1b[0m ${frontendUrl}`);
  console.log(`  \x1b[36m后端健康检查:\x1b[0m http://${localBackendHost}/healthz`);
  console.log('  \x1b[33m按 Ctrl + C 可一键停止前后端所有服务\x1b[0m\n');

  if (!noBrowser) {
    openBrowser(frontendUrl);
  }
  if (smokeTest) {
    cleanup();
  }
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
