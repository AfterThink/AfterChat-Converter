// 使用 mygo 注入的 window.mygo 运行时调用 Go 后端
const mygo = window.mygo;

const STORAGE_KEY = "converters.output-mode";
// i18n 配置
const i18n = {
  en: {
    inplace: "In-place",
    hint: "Drop files here",
    reveal: "Reveal",
    chooseInput: "Select input file",
    selecting: "Select destination...",
    processing: "Processing...",
    success: "Done",
    error: "Failed",
    errorTitle: "Why it failed",
    copy: "Copy",
    details: "Raw log",
    switchToZh: "Switch to Chinese",
    switchToEn: "Switch to English",
    aboutDesc: "",
    helpModeOpen: "Drag in supported export files from other LLM providers and convert to markdown format.",
    helpModeImport: "Drag in supported export files from other LLM providers into AfterChat.",
    supportedFormats: "Supported Formats:",
    importHint: "Drop files to import",
    importProcessing: "Importing...",
    importSuccess: "Import complete",
    importError: "Import failed",
  },
  zh: {
    inplace: "同目录输出",
    hint: "拖拽文件至此",
    reveal: "打开位置",
    chooseInput: "选择输入文件",
    selecting: "选择保存位置...",
    processing: "处理中...",
    success: "完成",
    error: "失败",
    errorTitle: "失败原因",
    copy: "复制详情",
    details: "原始日志",
    switchToZh: "切换到中文",
    switchToEn: "切换到英文",
    aboutDesc: "",
    helpModeOpen: "拖入受支持的、从其他 LLM 供应商的导出文件，转换为 markdown 格式。",
    helpModeImport: "拖入受支持的、从其他 LLM 供应商的导出文件，导入到 AfterChat。",
    supportedFormats: "支持的格式：",
    importHint: "拖拽文件以导入",
    importProcessing: "导入中...",
    importSuccess: "导入完成",
    importError: "导入失败",
  }
};

const ICONS = {
  ready: `
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" y1="3" x2="12" y2="15"/></svg>
  `,
  hovering: `
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M8 12h8"/><path d="M12 8v8"/></svg>
  `,
  selecting: `
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/></svg>
  `,
  processing: `
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-6.219-8.56"/></svg>
  `,
  success: `
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round"><path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"/><polyline points="22 4 12 14.01 9 11.01"/></svg>
  `,
  error: `
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/></svg>
  `,
};

const state = {
  phase: "ready",
  isBusy: false,
  revealPath: "",
  errorMessage: "",
  streamLines: [],
  resetTimer: null,
  detailsOpen: false,
  outputBesideSource: loadOutputMode(),
  lang: loadLang(),
  importMode: false,
  fixedOutputPath: null,
};

const elements = {
  card: document.querySelector("#drop-card"),
  icon: document.querySelector("#state-icon"),
  detailsPanel: document.querySelector("#details-panel"),
  detailsText: document.querySelector("#details-text"),
  revealButton: document.querySelector("#reveal-button"),
  statusSub: document.querySelector("#status-sub"),
  errorMessage: document.querySelector("#error-message"),
  errorTitleRow: document.querySelector("#error-title-row"),
  btnErrorDetails: document.querySelector("#btn-error-details"),
  btnCopyError: document.querySelector("#btn-copy-error"),
  outputToggle: document.querySelector("#output-toggle"),
  // i18n 元素
  inplaceLabel: document.querySelector("#i18n-inplace"),
  hintLabel: document.querySelector("#i18n-hint"),
  revealLabel: document.querySelector("#i18n-reveal"),
  // 新按钮
  btnHelp: document.querySelector("#btn-help"),
  btnLang: document.querySelector("#btn-lang"),
  currentLangText: document.querySelector("#current-lang"),
  // Modal elements
  helpModal: document.querySelector("#help-modal"),
  modalClose: document.querySelector("#modal-close"),
  appVersion: document.querySelector("#app-version"),
  aboutDesc: document.querySelector("#i18n-about-desc"),
  helpModeDesc: document.querySelector("#i18n-help-mode-desc"),
  supportedFormats: document.querySelector("#i18n-supported-formats"),
  errorTitle: document.querySelector("#i18n-error-title"),
  btnClose: document.querySelector("#btn-close"),
  outputPreference: document.querySelector("#output-preference"),
};

// 获取翻译
function getT() {
  return i18n[state.lang];
}

// 初始化 i18n 文本
function updateI18nUI() {
  const t = getT();
  elements.inplaceLabel.textContent = t.inplace;
  elements.revealLabel.textContent = t.reveal;
  elements.errorTitle.textContent = t.errorTitle;
  elements.currentLangText.textContent = state.lang === "zh" ? "中" : "EN";
  elements.btnLang.title = state.lang === "zh" ? t.switchToEn : t.switchToZh;
  elements.btnLang.setAttribute("aria-label", elements.btnLang.title);
  elements.icon.title = t.chooseInput;
  elements.icon.setAttribute("aria-label", t.chooseInput);
  elements.btnCopyError.title = t.copy;
  elements.btnErrorDetails.title = t.details;
  // Update modal texts
  // if (elements.aboutDesc) elements.aboutDesc.textContent = t.aboutDesc;
  if (elements.helpModeDesc) {
    elements.helpModeDesc.textContent = state.importMode ? t.helpModeImport : t.helpModeOpen;
  }
  if (elements.supportedFormats) elements.supportedFormats.textContent = t.supportedFormats;
}

function openHelpModal() {
  elements.helpModal.classList.add("is-open");
  elements.helpModal.setAttribute("aria-hidden", "false");
}

function closeHelpModal() {
  elements.helpModal.classList.remove("is-open");
  elements.helpModal.setAttribute("aria-hidden", "true");
}

// 语言切换逻辑
elements.btnLang.addEventListener("click", () => {
  state.lang = state.lang === "zh" ? "en" : "zh";
  localStorage.setItem("converters.lang", state.lang);
  updateI18nUI();
  render();
});

// 关闭逻辑
elements.btnClose.addEventListener("click", async () => {
  try {
    await mygo.window.close();
  } catch (error) {
    console.error("Failed to close window", error);
  }
});

// 帮助逻辑
elements.btnHelp.addEventListener("click", () => {
  openHelpModal();
});

elements.modalClose.addEventListener("click", () => {
  closeHelpModal();
});

elements.helpModal.addEventListener("click", (e) => {
  if (e.target === elements.helpModal) {
    closeHelpModal();
  }
});

document.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && elements.helpModal.classList.contains("is-open")) {
    closeHelpModal();
  }
});

document.addEventListener("contextmenu", (event) => {
  event.preventDefault();
});

// 获取版本号
mygo.call("App.Version").then(version => {
  if (elements.appVersion) {
    elements.appVersion.textContent = version;
  }
});

async function pickInputFile() {
  if (state.isBusy) return;
  clearResetTimer();

  const selectedPath = await mygo.call("App.ChooseInputFile");
  if (!selectedPath) return;

  await handleDrop([selectedPath]);
}

function normalizeErrorMessage(error) {
  if (!error) return "Unknown error";
  if (typeof error === "string") return error;
  if (error instanceof Error) return error.message;

  try {
    return JSON.stringify(error, null, 2);
  } catch (_) {
    return String(error);
  }
}

elements.icon.addEventListener("click", async () => {
  await pickInputFile();
});

elements.icon.addEventListener("keydown", async (event) => {
  if (event.key !== "Enter" && event.key !== " ") return;

  event.preventDefault();
  await pickInputFile();
});

// 转换器输出的流式回显：处理中实时显示最近几行，结束时恢复常规状态
function appendStreamLine(line) {
  state.streamLines.push(line);
  if (state.phase !== "processing") return;
  elements.detailsText.textContent = state.streamLines.slice(-6).join("\n");
  elements.detailsPanel.classList.remove("hidden");
}

function showError(message) {
  state.isBusy = false;
  state.phase = "error";
  state.revealPath = "";
  state.errorMessage = message;
  state.detailsOpen = false;
  render();
}

// 从原始日志里提取人话那行：剥掉 "[2026-... ERROR chatgpt]" 之类的前缀
function humanizeError(raw) {
  const text = (raw || "").trim();
  if (!text) return "";
  // 取第一个非空行（stderr 常见前导空行）
  const first = text.split("\n").find((l) => l.trim()) ?? text;
  const cleaned = first
    .replace(/^\[[\d:.TZ-]+\s+(?:ERROR|WARN|INFO|DEBUG)\s+[^\]]*\]\s*/i, "")
    .trim();
  return cleaned || text;
}

async function copyText(text) {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch (_) {
    const ta = document.createElement("textarea");
    ta.value = text;
    ta.style.position = "fixed";
    ta.style.opacity = "0";
    document.body.appendChild(ta);
    ta.select();
    try {
      return document.execCommand("copy");
    } catch (_) {
      return false;
    } finally {
      ta.remove();
    }
  }
}

elements.btnErrorDetails.addEventListener("click", () => {
  state.detailsOpen = !state.detailsOpen;
  render();
});

elements.btnCopyError.addEventListener("click", async () => {
  const ok = await copyText(state.errorMessage);
  if (!ok) return;
  elements.btnCopyError.classList.add("is-copied");
  setTimeout(() => elements.btnCopyError.classList.remove("is-copied"), 1200);
});

function loadLang() {
  const saved = localStorage.getItem("converters.lang");
  if (saved) return saved;
  return navigator.language.startsWith("zh") ? "zh" : "en";
}

// 初始化开关状态
elements.outputToggle.checked = state.outputBesideSource;
elements.outputToggle.addEventListener("change", (e) => {
  state.outputBesideSource = e.target.checked;
  localStorage.setItem(STORAGE_KEY, String(state.outputBesideSource));
});

elements.revealButton.addEventListener("click", async () => {
  if (state.revealPath) {
    try {
      await mygo.call("App.RevealInFileManager", state.revealPath);
    } catch (e) {}
  }
});

// mygo 原生文件拖放事件：drop 时带完整路径（DOM drop 事件拿不到路径）
mygo.on("mygo:file-drop", async ({ paths }) => {
  if (state.isBusy) return;
  if (!paths?.length) return;
  await handleDrop(paths);
});

// mygo 无 hover 阶段事件，用 DOM 拖拽事件模拟悬停高亮
function hasFiles(event) {
  return event.dataTransfer?.types?.includes("Files");
}

elements.card.addEventListener("dragover", (event) => {
  if (!hasFiles(event) || state.isBusy) return;
  clearResetTimer();
  if (state.phase !== "hovering" && state.phase !== "success" && state.phase !== "error") {
    state.phase = "hovering";
    render();
  }
});

elements.card.addEventListener("dragleave", (event) => {
  if (!hasFiles(event) || state.isBusy) return;
  if (!elements.card.contains(event.relatedTarget)) {
    resetToReady();
  }
});

async function handleDrop(paths) {
  if (!paths?.length) return;
  clearResetTimer();

  const targetPath = paths[0];
  state.isBusy = true;
  state.revealPath = "";
  state.errorMessage = "";
  state.detailsOpen = false;
  state.phase = "processing";
  render();

  try {
    const input = await mygo.call("App.InspectInput", targetPath);
    const converter = selectConverter(input);

    const outputPath = await resolveOutputPath(input, converter);
    if (outputPath === null) {
      resetToReady();
      return;
    }

    // 转换器 CLI 的输出逐行流式回传，实时刷进度
    state.streamLines = [];
    const lines = mygo.channel((line) => appendStreamLine(line));
    const result = await mygo.call(
      "App.RunConversion",
      {
        converter,
        inputPath: input.path,
        outputPath: outputPath || undefined,
      },
      lines,
    );

    state.isBusy = false;

    if (result.exitCode === 0) {
      state.revealPath = result.outputPath;
      state.phase = "success";
      render();
      scheduleReset();
    } else {
      showError([result.stderr, result.stdout].filter(Boolean).join("\n") || "Conversion failed.");
    }
  } catch (error) {
    showError(normalizeErrorMessage(error));
  }
}

async function resolveOutputPath(input, converter) {
  if (state.importMode) return state.fixedOutputPath;
  if (state.outputBesideSource) return undefined;

  state.phase = "selecting";
  render();

  const t = getT();
  const isDirOutput = input.isDir || converterOutputsDirectory(converter);

  if (isDirOutput) {
    const picked = await mygo.call("App.ChooseDirectory", input.path);
    return picked || null;
  }

  const picked = await mygo.call("App.ChooseSaveFile", buildSuggestedPath(input));
  return picked || null;
}

function buildSuggestedPath(input) {
  const name = input.name;
  const dotIndex = name.lastIndexOf(".");
  return dotIndex > 0 ? `${name.slice(0, dotIndex)}.md` : `${name}.md`;
}

function converterOutputsDirectory(converter) {
  return converter === null || converter === "cherry" || converter === "claude" || converter === "rikka" || converter === "chatgpt" || converter === "deepseek";
}

function selectConverter(input) {
  const name = input.name.toLowerCase();
  if (name.endsWith(".zip") && name.includes("cherry")) return "cherry";
  if (name.includes("cherry")) return "cherry";
  if (name.includes("qwen")) return "qwen";
  if (name.includes("batch") || name.includes("claude")) return "claude";
  if (name.includes("rikka")) return "rikka";
  if (name.includes("ai-studio") || name.includes("aistudio") || name.includes("gemini")) return "ai-studio";
  if (name.includes("chatgpt") || name.includes("openai") || /^[0-9a-f]{64}/i.test(name)) return "chatgpt";
  if (name.includes("deepseek")) return "deepseek";
  return null;
}

function loadOutputMode() {
  const saved = localStorage.getItem(STORAGE_KEY);
  return saved === null ? true : saved === "true";
}

function resetToReady() {
  state.isBusy = false;
  state.phase = "ready";
  state.revealPath = "";
  state.errorMessage = "";
  render();
}

function scheduleReset() {
  clearResetTimer();
  state.resetTimer = setTimeout(resetToReady, 4000);
}

function clearResetTimer() {
  if (state.resetTimer) clearTimeout(state.resetTimer);
}

function render() {
  const t = getT();
  elements.card.dataset.phase = state.phase;
  elements.icon.innerHTML = ICONS[state.phase];
  
  // 更新状态文字
  const im = state.importMode;
  if (state.phase === "ready") elements.hintLabel.textContent = im ? t.importHint : t.hint;
  else if (state.phase === "selecting") elements.hintLabel.textContent = t.selecting;
  else if (state.phase === "processing") elements.hintLabel.textContent = im ? t.importProcessing : t.processing;
  else if (state.phase === "success") elements.hintLabel.textContent = im ? t.importSuccess : t.success;
  else if (state.phase === "error") elements.hintLabel.textContent = im ? t.importError : t.error;

  // 成功副行：显示输出文件名
  if (state.phase === "success" && state.revealPath) {
    elements.statusSub.textContent = state.revealPath.split(/[\\/]/).pop();
    elements.statusSub.hidden = false;
  } else {
    elements.statusSub.textContent = "";
    elements.statusSub.hidden = true;
  }

  // 错误/进度面板：processing 实时回显流式日志，error 展示人话 + 可展开的原始日志
  const isError = state.phase === "error";
  const showPanel = isError ? !!state.errorMessage : state.phase === "processing";
  elements.detailsPanel.classList.toggle("hidden", !showPanel);
  elements.errorMessage.textContent = isError ? humanizeError(state.errorMessage) : "";
  elements.detailsText.textContent = isError
    ? state.errorMessage
    : state.streamLines.slice(-6).join("\n");
  elements.errorTitleRow.hidden = !isError;
  elements.detailsPanel.classList.toggle("is-expanded", isError && state.detailsOpen);
  elements.revealButton.classList.toggle("hidden", state.phase !== "success" || !state.revealPath);
  elements.outputToggle.disabled = state.isBusy;
  elements.outputPreference.classList.toggle("is-disabled", state.isBusy);
  elements.icon.classList.toggle("is-clickable", !state.isBusy);
  elements.icon.tabIndex = state.isBusy ? -1 : 0;
  elements.icon.setAttribute("aria-disabled", String(state.isBusy));
}

updateI18nUI();

// 供自动化测试（mygo-automation 的 eval）驱动转换流程
window.__afterchat = { state, handleDrop, resetToReady, render };

// 获取启动配置，判断是否为导入模式
mygo.call("App.LaunchConfig").then((launchConfig) => {
  state.importMode = !!launchConfig.outputPath;
  state.fixedOutputPath = launchConfig.outputPath || null;
  if (launchConfig.lang && i18n[launchConfig.lang]) {
    state.lang = launchConfig.lang;
    localStorage.setItem("converters.lang", state.lang);
  }
  if (state.importMode) {
    elements.outputPreference.classList.add("hidden");
  }
  updateI18nUI();
  render();
}).catch(() => {
  render();
});
