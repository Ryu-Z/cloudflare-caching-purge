import fs from "node:fs";
import path from "node:path";
import { execFileSync } from "node:child_process";

const caseName = process.argv[2];
const root = process.cwd();
const baseUrl = process.env.E2E_BASE_URL || "http://127.0.0.1:5173";
const caseAliases = {
  "login-success": "ls",
  "login-failure": "lf",
  "domains-list": "dl",
  "permissions-sidebar": "ps",
  "purge-hostname": "ph",
  "purge-prefix": "pp",
  "logs-page": "lp",
};

if (!caseName) {
  console.error("缺少测试用例名");
  process.exit(1);
}

const session = `${caseAliases[caseName] || "pw"}${Date.now().toString(36)}`;
const snapshotsDir = path.join(root, "tests/snapshots");
const screenshotsDir = path.join(root, "tests/screenshots");
const logsDir = path.join(root, "tests/logs");

fs.mkdirSync(snapshotsDir, { recursive: true });
fs.mkdirSync(screenshotsDir, { recursive: true });
fs.mkdirSync(logsDir, { recursive: true });

const logResult = {
  name: caseName,
  session,
  status: "failed",
  startedAt: new Date().toISOString(),
  finishedAt: "",
  screenshot: "",
  reason: "",
  logs: [],
};

try {
  await runCase(caseName);
  logResult.status = "passed";
} catch (error) {
  logResult.reason = error instanceof Error ? error.message : String(error);
  console.error(logResult.reason);
  process.exitCode = 1;
} finally {
  logResult.finishedAt = new Date().toISOString();
  try {
    cli(["-s=" + session, "close"]);
  } catch {
    logResult.logs.push("session close skipped");
  }
  const output = path.join(logsDir, `${caseName}.json`);
  fs.writeFileSync(output, JSON.stringify(logResult, null, 2));
}

async function runCase(name) {
  switch (name) {
    case "login-success":
      await loginSuccess();
      return;
    case "login-failure":
      await loginFailure();
      return;
    case "domains-list":
      await domainsList();
      return;
    case "permissions-sidebar":
      await permissionsSidebar();
      return;
    case "purge-hostname":
      await purgeHostname();
      return;
    case "purge-prefix":
      await purgePrefix();
      return;
    case "logs-page":
      await logsPage();
      return;
    default:
      throw new Error(`未知测试用例: ${name}`);
  }
}

async function loginSuccess() {
  await openLogin();
  await fillLoginForm("admin", "admin123");
  await snapshot("login-success-after");
  await expectText(path.join(snapshotsDir, "login-success-after.json"), "缓存清理控制台");
  await screenshot("login-success.png");
}

async function loginFailure() {
  await openLogin();
  await fillLoginForm("admin", "wrong-password");
  await snapshot("login-failure-after");
  await expectText(path.join(snapshotsDir, "login-failure-after.json"), "用户名或密码错误");
  await screenshot("login-failure.png");
}

async function domainsList() {
  await loginThroughUI();
  const file = await waitForSnapshotText("domains-list", "www.example.com");
  await expectText(file, "assets.example.com");
  await screenshot("domains-list.png");
}

async function permissionsSidebar() {
  const suffix = Date.now().toString(36);
  const username = `operator_${suffix}`;
  const password = `Pwd_${suffix}123`;
  const domain = `e2e-${suffix}.example.com`;
  const zoneId = `zone-${suffix}`;
  const ruleName = `purge-${suffix}`;
  const ruleLabel = `E2E清理${suffix}`;

  await loginThroughUI();
  let file = await snapshot("permissions-admin-dashboard");
  await expectText(file, "缓存配置");
  await expectText(file, "用户管理");

  cli(["-s=" + session, "goto", `${baseUrl}/users`]);
  await sleep(2000);

  file = await snapshot("permissions-users-open");
  await createUserByUI(file, { username, password });

  file = await snapshot("permissions-user-created");
  await expectText(file, "账号已新增");

  cli(["-s=" + session, "goto", `${baseUrl}/cache-configs`]);
  await sleep(2000);
  file = await snapshot("permissions-cache-configs-open");
  await createConfigByUI(file, { domain, zoneId, ruleName, ruleLabel, allowedUsers: username });

  file = await snapshot("permissions-config-created");
  await expectText(file, "缓存清理配置已新增");
  await logoutThroughUI("admin");
  await loginWithCredentials(username, password);

  file = await snapshot("permissions-user-dashboard");
  await expectText(file, domain);
  await expectText(file, ruleLabel);
  await expectNotText(file, 'link "缓存配置"');
  await expectNotText(file, 'link "用户管理"');
  await expectNotText(file, "www.example.com");
  await expectNotText(file, "assets.example.com");
  await screenshot("permissions-sidebar.png");
}

async function purgeHostname() {
  await loginThroughUI();
  let file = await waitForSnapshotText("purge-hostname-before", "全站清理");
  let ref = findNthRef(file, ["button", "执行清理"], 1);
  cli(["-s=" + session, "click", ref]);
  await sleep(1500);
  file = await snapshot("purge-hostname-confirm");
  ref = findRef(file, ["button", "确认清理"]);
  cli(["-s=" + session, "click", ref]);
  await sleep(2500);
  file = await snapshot("purge-hostname-after");
  await expectText(file, "Purge 执行成功");
  await screenshot("purge-hostname.png");
}

async function purgePrefix() {
  await loginThroughUI();
  let file = await waitForSnapshotText("purge-prefix-before", "清理多语言目录缓存");
  let ref = findNthRef(file, ["button", "执行清理"], 0);
  cli(["-s=" + session, "click", ref]);
  await sleep(1500);
  file = await snapshot("purge-prefix-confirm");
  ref = findRef(file, ["button", "确认清理"]);
  cli(["-s=" + session, "click", ref]);
  await sleep(2500);
  file = await snapshot("purge-prefix-after");
  await expectText(file, "Purge 执行成功");
  await expectText(file, "清理多语言目录缓存");
  await screenshot("purge-prefix.png");
}

async function logsPage() {
  await loginThroughUI();
  let file = await waitForSnapshotText("logs-prepare", "清理多语言目录缓存");
  let ref = findNthRef(file, ["button", "执行清理"], 0);
  cli(["-s=" + session, "click", ref]);
  await sleep(1500);
  file = await snapshot("logs-prepare-confirm");
  ref = findRef(file, ["button", "确认清理"]);
  cli(["-s=" + session, "click", ref]);
  await sleep(2500);
  cli(["-s=" + session, "goto", `${baseUrl}/logs`]);
  await sleep(2000);
  file = await snapshot("logs-page");
  await expectText(file, "assets.example.com");
  await expectText(file, "清理多语言目录缓存");
  await screenshot("logs-page.png");
}

async function openLogin() {
  cli(["-s=" + session, "open", `${baseUrl}/login`]);
  await sleep(1000);
  await snapshot("login-open");
}

async function fillLoginForm(username, password) {
  const file = path.join(snapshotsDir, "login-open.json");
  const usernameRef = findRef(file, ["textbox", "用户名"]);
  const passwordRef = findRef(file, ["textbox", "密码"]);
  const buttonRef = findRef(file, ["button", "登录"]);

  cli(["-s=" + session, "fill", usernameRef, username]);
  cli(["-s=" + session, "fill", passwordRef, password]);
  cli(["-s=" + session, "click", buttonRef]);
  await sleep(2500);
}

async function loginThroughUI() {
  await loginWithCredentials("admin", "admin123");
  const file = await snapshot("dashboard-after-login");
  await expectText(file, "缓存清理控制台");
}

async function loginWithCredentials(username, password) {
  await openLogin();
  await fillLoginForm(username, password);
}

async function logoutThroughUI(username = "admin") {
  const file = await snapshot("logout-before");
  const triggerRef = findRef(file, [username]);
  cli(["-s=" + session, "click", triggerRef]);
  await sleep(1000);
  const menuFile = await snapshot("logout-menu-open");
  const ref = findRef(menuFile, ["button", "退出登录"]);
  cli(["-s=" + session, "click", ref]);
  await sleep(1500);
}

async function snapshot(name) {
  const filename = path.join(snapshotsDir, `${name}.json`);
  cli(["-s=" + session, "snapshot", `--filename=${filename}`]);
  logResult.logs.push(`snapshot:${filename}`);
  return filename;
}

async function screenshot(name) {
  const filename = path.join(screenshotsDir, name);
  cli(["-s=" + session, "screenshot", `--filename=${filename}`]);
  logResult.logs.push(`screenshot:${filename}`);
  logResult.screenshot = path.relative(root, filename);
}

async function waitForSnapshotText(name, expected, attempts = 8, intervalMs = 1000) {
  let lastFile = "";
  for (let i = 0; i < attempts; i += 1) {
    lastFile = await snapshot(name);
    const content = fs.readFileSync(lastFile, "utf-8").toLowerCase();
    if (content.includes(expected.toLowerCase())) {
      return lastFile;
    }
    await sleep(intervalMs);
  }
  throw new Error(`快照中未找到文本: ${expected}`);
}

async function createUserByUI(snapshotFile, { username, password }) {
  const usernameRef = findRef(snapshotFile, ["textbox", "用户名"]);
  const passwordRef = findRef(snapshotFile, ["textbox", "密码"]);
  const submitRef = findRef(snapshotFile, ["button", "新增账号"]);

  cli(["-s=" + session, "fill", usernameRef, username]);
  cli(["-s=" + session, "fill", passwordRef, password]);
  cli(["-s=" + session, "click", submitRef]);
  await sleep(2500);
}

async function createConfigByUI(snapshotFile, { domain, zoneId, ruleName, ruleLabel, allowedUsers }) {
  const domainRef = findNthRef(snapshotFile, ["textbox", "域名"], 0);
  const zoneIdRef = findRef(snapshotFile, ["textbox", "Zone ID"]);
  const ruleNameRef = findRef(snapshotFile, ["textbox", "规则名"]);
  const ruleLabelRef = findRef(snapshotFile, ["textbox", "展示名称"]);
  const allowedUsersRef = findRef(snapshotFile, ["textbox", "授权用户"]);
  const targetsRef = findRef(snapshotFile, ["textbox", "目标列表"]);
  const submitRef = findRef(snapshotFile, ["button", "新增配置"]);

  cli(["-s=" + session, "fill", domainRef, domain]);
  cli(["-s=" + session, "fill", zoneIdRef, zoneId]);
  cli(["-s=" + session, "fill", ruleNameRef, ruleName]);
  cli(["-s=" + session, "fill", ruleLabelRef, ruleLabel]);
  cli(["-s=" + session, "fill", allowedUsersRef, allowedUsers]);
  cli(["-s=" + session, "fill", targetsRef, domain]);
  cli(["-s=" + session, "click", submitRef]);
  await sleep(2500);
}

function cli(args) {
  execFileSync("npx", ["playwright-cli", ...args], {
    stdio: "pipe",
    cwd: root,
    env: {
      ...process.env,
      TMPDIR: "/tmp",
      TMP: "/tmp",
      TEMP: "/tmp",
    },
  });
}

function findRef(snapshotFile, queries) {
  return findNthRef(snapshotFile, queries, 0);
}

function findNthRef(snapshotFile, queries, index) {
  const content = fs.readFileSync(snapshotFile, "utf-8");
  const lines = content.split(/\r?\n/);
  const matches = [];
  for (const line of lines) {
    const lowerLine = line.toLowerCase();
    const matched = queries.every((query) => lowerLine.includes(query.toLowerCase()));
    if (!matched) {
      continue;
    }
    const refMatch = line.match(/\[ref=([^\]]+)\]/);
    if (refMatch) {
      matches.push(refMatch[1]);
    }
  }
  if (matches[index]) {
    return matches[index];
  }
  throw new Error(`未在快照中找到元素引用: ${queries.join(", ")} #${index}`);
}

async function expectText(snapshotFile, expected) {
  const content = fs.readFileSync(snapshotFile, "utf-8").toLowerCase();
  if (!content.includes(expected.toLowerCase())) {
    throw new Error(`快照中未找到文本: ${expected}`);
  }
}

async function expectNotText(snapshotFile, unexpected) {
  const content = fs.readFileSync(snapshotFile, "utf-8").toLowerCase();
  if (content.includes(unexpected.toLowerCase())) {
    throw new Error(`快照中不应包含文本: ${unexpected}`);
  }
}

function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}
