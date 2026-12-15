const App = () => window.go.main.App;
const EventsOn = (name, cb) => window.runtime.EventsOn(name, cb);

let selectedId = "";
let templates = [];
let status = { running: false, mode: "standby", text: "", dataPath: "" };

const $ = (id) => document.getElementById(id);

function toast(msg) {
  const el = $("toast");
  el.textContent = msg;
  el.hidden = false;
  clearTimeout(toast._t);
  toast._t = setTimeout(() => { el.hidden = true; }, 3800);
}

function errText(err) {
  if (err == null) return "未知错误";
  if (typeof err === "string") return err;
  if (err.message) return err.message;
  try { return JSON.stringify(err); } catch (_) { return String(err); }
}

function setView(name) {
  document.querySelectorAll(".nav-item").forEach((b) => {
    b.classList.toggle("active", b.dataset.view === name);
  });
  $("view-home").hidden = name !== "home";
  $("view-create").hidden = name !== "create";
  $("view-title").textContent = name === "home" ? "模板" : "新建";
  if (name === "create") {
    $("panel-manual").hidden = true;
    $("panel-record").hidden = true;
    document.querySelector(".create-grid").hidden = false;
  }
}

function renderStatus() {
  $("status-text").textContent = status.text || "测试模式（待命）";
  $("data-path").textContent = status.dataPath || "—";
  const pill = $("run-pill");
  if (status.running) {
    pill.textContent = status.mode === "idle" ? "挂机中" : "测试中";
    pill.classList.add("running");
  } else {
    pill.textContent = "待命";
    pill.classList.remove("running");
  }
  selectedId = status.selectedId || selectedId;
}

function renderTemplates() {
  const list = $("template-list");
  const empty = $("empty-state");
  list.innerHTML = "";
  if (!templates.length) {
    empty.hidden = false;
    return;
  }
  empty.hidden = true;
  templates.forEach((t) => {
    const card = document.createElement("div");
    card.className = "card" + (t.id === selectedId ? " selected" : "");
    card.innerHTML = `
      <div class="card-title">${escapeHtml(t.name)}</div>
      <div class="card-summary">${escapeHtml(t.summary || "")}</div>
      <div class="card-actions">
        <button class="btn ghost" data-act="rename">重命名</button>
        <button class="btn danger" data-act="del">删除</button>
      </div>`;
    card.addEventListener("click", async (e) => {
      const act = e.target?.dataset?.act;
      if (act === "del") {
        e.stopPropagation();
        if (!confirm(`确定删除「${t.name}」？`)) return;
        try {
          await App().DeleteTemplate(t.id);
          toast("已删除");
        } catch (err) {
          toast(String(err));
        }
        return;
      }
      if (act === "rename") {
        e.stopPropagation();
        const name = prompt("新名称", t.name);
        if (!name) return;
        try {
          await App().RenameTemplate(t.id, name);
          toast("已重命名");
        } catch (err) {
          toast(String(err));
        }
        return;
      }
      selectedId = t.id;
      await App().SelectTemplate(t.id);
      renderTemplates();
    });
    list.appendChild(card);
  });
}

function escapeHtml(s) {
  return String(s)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

async function refresh() {
  templates = await App().GetTemplates();
  status = await App().GetStatus();
  if (!selectedId && templates.length) {
    selectedId = templates[0].id;
    await App().SelectTemplate(selectedId);
    status = await App().GetStatus();
  }
  renderStatus();
  renderTemplates();
}

async function modeOrRun(mode) {
  const label = mode === "idle" ? "挂机" : "测试";
  toast(`正在启动${label}模式…`);
  try {
    if (!window.go || !window.go.main || !window.go.main.App) {
      toast("界面绑定未就绪，请重启程序");
      return;
    }
    if (!templates.length) {
      toast("还没有模板，请先到「新建」创建一个");
      setView("create");
      return;
    }
    if (!selectedId) {
      selectedId = templates[0].id;
      await App().SelectTemplate(selectedId);
    }
    await App().ModeOrRun(mode);
    await refresh();
    if (status.running) {
      toast(`已开始${label}模式`);
    } else {
      toast(`${label}模式未进入运行，请再点一次或查看状态栏`);
    }
  } catch (err) {
    toast(errText(err));
    try { await refresh(); } catch (_) {}
  }
}

document.querySelectorAll(".nav-item").forEach((b) => {
  b.addEventListener("click", () => setView(b.dataset.view));
});
$("btn-goto-create").addEventListener("click", () => setView("create"));
$("btn-test").addEventListener("click", () => modeOrRun("test"));
$("btn-idle").addEventListener("click", () => modeOrRun("idle"));
$("btn-stop").addEventListener("click", async () => {
  await App().Stop();
  await refresh();
});
$("btn-hud").addEventListener("click", async () => {
  try {
    await App().ShowHUD();
  } catch (err) {
    toast(String(err));
  }
});

$("choice-manual").addEventListener("click", () => {
  document.querySelector(".create-grid").hidden = true;
  $("panel-manual").hidden = false;
  $("panel-record").hidden = true;
});
$("choice-record").addEventListener("click", () => {
  document.querySelector(".create-grid").hidden = true;
  $("panel-record").hidden = false;
  $("panel-manual").hidden = true;
});
$("manual-cancel").addEventListener("click", () => setView("create"));
$("record-cancel").addEventListener("click", async () => {
  await App().CancelRecording();
  setView("create");
});

$("manual-start").addEventListener("click", async () => {
  const name = $("manual-name").value.trim();
  const count = Number($("manual-count").value || 0);
  const log = $("manual-log");
  log.textContent = "";
  if (!name || count < 1) {
    toast("请填写名称与次数");
    return;
  }
  const targets = [];
  try {
    for (let i = 1; i <= count; i++) {
      log.textContent += `第 ${i}/${count} 个：请框选区域…\n`;
      const region = await App().PickRegion();
      const secStr = prompt(`第 ${i}/${count} 个点击点：间隔秒数`, "2");
      const sec = Number(secStr);
      if (!sec || sec < 1) throw new Error("间隔必须是 ≥1 的整数秒");
      const desc = prompt(`第 ${i}/${count} 个点击点：描述`, `点击点${i}`);
      if (!desc) throw new Error("描述不能为空");
      targets.push({ description: desc, region, intervalSec: sec });
      log.textContent += `  已记录 ${desc} (${sec}s) @ (${region.x},${region.y} ${region.w}x${region.h})\n`;
    }
    await App().CreateManual(name, targets);
    toast("模板已创建");
    setView("home");
    await refresh();
  } catch (err) {
    toast(String(err));
  }
});

$("record-start").addEventListener("click", async () => {
  try {
    await App().StartRecording();
    $("record-status").textContent = "录制中… 用左键点击，空格保存";
  } catch (err) {
    toast(String(err));
  }
});
$("record-stop").addEventListener("click", async () => {
  const clicks = await App().StopRecording();
  const name = $("record-name").value.trim() || "录制模板";
  if (!clicks || !clicks.length) {
    toast("没有录到点击");
    return;
  }
  try {
    await App().CreateRecorded(name, clicks);
    toast(`已保存 ${clicks.length} 次点击`);
    setView("home");
    await refresh();
  } catch (err) {
    toast(String(err));
  }
});

window.addEventListener("DOMContentLoaded", async () => {
  EventsOn("templates", (data) => {
    templates = data || [];
    renderTemplates();
  });
  EventsOn("status", (data) => {
    status = data || status;
    renderStatus();
    renderTemplates();
  });
  EventsOn("recording", (data) => {
    if (!data) return;
    if (data.active) {
      $("record-status").textContent = `录制中… 已记录 ${data.count || 0} 次` +
        (data.x != null ? ` · 最近 (${data.x}, ${data.y}) ${data.delayMs}ms` : "");
    } else if (data.saved && data.clicks) {
      $("record-status").textContent = `录制结束，共 ${data.count} 次。点保存写入模板。`;
    } else {
      $("record-status").textContent = "已取消录制";
    }
  });
  EventsOn("tick", (data) => {
    if (!data) return;
    $("status-text").textContent = `${data.mode}模式 · ${data.remaining}s · ${data.desc || ""}`;
  });

  try {
    await refresh();
  } catch (err) {
    toast("初始化失败: " + err);
  }
});
