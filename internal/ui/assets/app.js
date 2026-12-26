(() => {
  const $ = (id) => document.getElementById(id);

  const state = {
    settings: { theme: "light", fontSize: 17, tocVisible: true, recentFiles: [] },
    document: null,
    hits: [],
    hitIndex: -1,
  };

  async function api(path, options) {
    const res = await fetch(path, options);
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
      throw new Error(data.error || "Une erreur est survenue");
    }
    return data;
  }

  function applySettings() {
    const theme = state.settings.theme === "dark" ? "dark" : "light";
    document.body.classList.toggle("theme-dark", theme === "dark");
    document.body.classList.toggle("theme-light", theme !== "dark");
    document.documentElement.style.setProperty("--font-size", `${state.settings.fontSize}px`);
    $("btn-theme").textContent = theme === "dark" ? "Clair" : "Sombre";
    $("toc").classList.toggle("collapsed", !state.settings.tocVisible);
  }

  async function saveSettings() {
    state.settings = await api("/api/settings", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        theme: state.settings.theme,
        fontSize: state.settings.fontSize,
        tocVisible: state.settings.tocVisible,
      }),
    });
    applySettings();
    renderRecents();
  }

  function showStatus(message) {
    const el = $("status");
    if (!message) {
      el.classList.add("hidden");
      el.textContent = "";
      return;
    }
    el.textContent = message;
    el.classList.remove("hidden");
  }

  function renderRecents() {
    const recents = state.settings.recentFiles || [];
    const menu = $("recents-menu");
    menu.innerHTML = "";
    if (!recents.length) {
      menu.innerHTML = `<div class="menu-empty">Aucun fichier récent</div>`;
    } else {
      recents.forEach((path) => {
        const btn = document.createElement("button");
        btn.type = "button";
        btn.textContent = path;
        btn.title = path;
        btn.addEventListener("click", () => {
          menu.classList.add("hidden");
          openPath(path);
        });
        menu.appendChild(btn);
      });
    }

    const welcome = $("welcome-recents");
    if (!recents.length) {
      welcome.innerHTML = "";
      return;
    }
    welcome.innerHTML = "<h3>Fichiers récents</h3>";
    recents.slice(0, 5).forEach((path) => {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.textContent = path;
      btn.addEventListener("click", () => openPath(path));
      welcome.appendChild(btn);
    });
  }

  function renderTOC(toc) {
    const list = $("toc-list");
    list.innerHTML = "";
    if (!toc || !toc.length) {
      list.innerHTML = `<div class="toc-empty">Aucun titre dans ce document.</div>`;
      return;
    }
    toc.forEach((item) => {
      const a = document.createElement("a");
      a.href = `#${item.id}`;
      a.textContent = item.text;
      a.className = `level-${item.level}`;
      a.addEventListener("click", (ev) => {
        ev.preventDefault();
        const target = document.getElementById(item.id);
        if (target) target.scrollIntoView({ behavior: "smooth", block: "start" });
      });
      list.appendChild(a);
    });
  }

  function bindDocumentEvents(root) {
    root.querySelectorAll("a[href]").forEach((a) => {
      a.addEventListener("click", (ev) => {
        const href = a.getAttribute("href") || "";
        if (href.startsWith("#")) return;
        if (/^(https?:|mailto:)/i.test(href)) {
          ev.preventDefault();
          api("/api/external", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ url: href }),
          }).catch((err) => showStatus(err.message));
        }
      });
    });

    root.querySelectorAll("[data-copy]").forEach((btn) => {
      btn.addEventListener("click", async () => {
        const block = btn.closest(".code-block");
        const code = block ? block.querySelector("code") : null;
        const text = code ? code.innerText : "";
        try {
          await navigator.clipboard.writeText(text);
          btn.textContent = "Copié";
          setTimeout(() => { btn.textContent = "Copier"; }, 1200);
        } catch {
          btn.textContent = "Échec";
        }
      });
    });
  }

  function showDocument(doc) {
    state.document = doc;
    $("welcome").classList.add("hidden");
    $("document").classList.remove("hidden");
    $("document").innerHTML = doc.html;
    $("doc-name").textContent = doc.path || doc.name;
    document.title = `${doc.name} — LecteurMD`;
    renderTOC(doc.toc || []);
    bindDocumentEvents($("document"));
    showStatus((doc.warnings || []).join(" "));
    $("main").scrollTop = 0;
    clearSearch();
  }

  function showWelcome() {
    state.document = null;
    $("document").classList.add("hidden");
    $("welcome").classList.remove("hidden");
    $("doc-name").textContent = "Aucun fichier ouvert";
    document.title = "LecteurMD";
    renderTOC([]);
  }

  async function openPath(path) {
    try {
      const doc = await api("/api/open", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ path }),
      });
      const fresh = await api("/api/state");
      state.settings = fresh.settings;
      showDocument(doc);
      renderRecents();
    } catch (err) {
      showStatus(err.message);
    }
  }

  async function openDialog() {
    try {
      const doc = await api("/api/dialog", { method: "POST" });
      if (doc.cancelled) return;
      const fresh = await api("/api/state");
      state.settings = fresh.settings;
      showDocument(doc);
      renderRecents();
    } catch (err) {
      showStatus(err.message);
    }
  }

  async function reloadDoc() {
    if (!state.document) return;
    try {
      const doc = await api("/api/reload", { method: "POST" });
      showDocument(doc);
    } catch (err) {
      showStatus(err.message);
    }
  }

  function changeFont(delta, reset) {
    if (reset) state.settings.fontSize = 17;
    else state.settings.fontSize = Math.min(28, Math.max(13, state.settings.fontSize + delta));
    saveSettings();
  }

  function toggleTheme() {
    state.settings.theme = state.settings.theme === "dark" ? "light" : "dark";
    saveSettings();
  }

  function toggleTOC() {
    state.settings.tocVisible = !state.settings.tocVisible;
    saveSettings();
  }

  function openSearch() {
    $("search-bar").classList.remove("hidden");
    $("search-input").focus();
    $("search-input").select();
  }

  function closeSearch() {
    $("search-bar").classList.add("hidden");
    clearSearch();
  }

  function clearSearch() {
    const root = $("document");
    root.querySelectorAll("mark.hit").forEach((mark) => {
      const text = document.createTextNode(mark.textContent);
      mark.replaceWith(text);
    });
    root.normalize();
    state.hits = [];
    state.hitIndex = -1;
    $("search-count").textContent = "";
  }

  function runSearch() {
    clearSearch();
    const q = $("search-input").value.trim();
    if (!q || !state.document) return;
    const root = $("document");
    const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT, {
      acceptNode(node) {
        if (!node.nodeValue.trim()) return NodeFilter.FILTER_REJECT;
        if (node.parentElement && node.parentElement.closest("script,style")) return NodeFilter.FILTER_REJECT;
        return NodeFilter.FILTER_ACCEPT;
      },
    });
    const needle = q.toLowerCase();
    const nodes = [];
    while (walker.nextNode()) nodes.push(walker.currentNode);
    nodes.forEach((node) => {
      const value = node.nodeValue;
      const lower = value.toLowerCase();
      let idx = lower.indexOf(needle);
      if (idx < 0) return;
      const frag = document.createDocumentFragment();
      let last = 0;
      while (idx >= 0) {
        frag.appendChild(document.createTextNode(value.slice(last, idx)));
        const mark = document.createElement("mark");
        mark.className = "hit";
        mark.textContent = value.slice(idx, idx + q.length);
        frag.appendChild(mark);
        state.hits.push(mark);
        last = idx + q.length;
        idx = lower.indexOf(needle, last);
      }
      frag.appendChild(document.createTextNode(value.slice(last)));
      node.replaceWith(frag);
    });
    if (state.hits.length) {
      state.hitIndex = 0;
      focusHit();
    }
    $("search-count").textContent = state.hits.length ? `1 / ${state.hits.length}` : "0 résultat";
  }

  function focusHit() {
    state.hits.forEach((h) => h.classList.remove("active"));
    const hit = state.hits[state.hitIndex];
    if (!hit) return;
    hit.classList.add("active");
    hit.scrollIntoView({ behavior: "smooth", block: "center" });
    $("search-count").textContent = `${state.hitIndex + 1} / ${state.hits.length}`;
  }

  function moveHit(delta) {
    if (!state.hits.length) return;
    state.hitIndex = (state.hitIndex + delta + state.hits.length) % state.hits.length;
    focusHit();
  }

  async function handleDrop(ev) {
    ev.preventDefault();
    $("drop-overlay").classList.add("hidden");
    const files = ev.dataTransfer && ev.dataTransfer.files;
    if (!files || !files.length) return;
    const file = files[0];
    if (file.path) {
      await openPath(file.path);
      return;
    }
    const content = await file.text();
    try {
      const doc = await api("/api/open-content", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ name: file.name, content }),
      });
      showDocument(doc);
    } catch (err) {
      showStatus(err.message);
    }
  }

  function bindUI() {
    $("btn-open").addEventListener("click", openDialog);
    $("btn-open-welcome").addEventListener("click", openDialog);
    $("btn-recents").addEventListener("click", () => $("recents-menu").classList.toggle("hidden"));
    $("btn-toc").addEventListener("click", toggleTOC);
    $("toc-collapse").addEventListener("click", toggleTOC);
    $("btn-font-dec").addEventListener("click", () => changeFont(-1, false));
    $("btn-font-inc").addEventListener("click", () => changeFont(1, false));
    $("btn-font-reset").addEventListener("click", () => changeFont(0, true));
    $("btn-theme").addEventListener("click", toggleTheme);
    $("btn-search").addEventListener("click", openSearch);
    $("btn-reload").addEventListener("click", reloadDoc);
    $("btn-print").addEventListener("click", () => window.print());
    $("search-close").addEventListener("click", closeSearch);
    $("search-next").addEventListener("click", () => moveHit(1));
    $("search-prev").addEventListener("click", () => moveHit(-1));
    $("search-input").addEventListener("input", runSearch);
    $("search-input").addEventListener("keydown", (ev) => {
      if (ev.key === "Enter") moveHit(ev.shiftKey ? -1 : 1);
      if (ev.key === "Escape") closeSearch();
    });

    document.addEventListener("click", (ev) => {
      if (!ev.target.closest(".menu")) $("recents-menu").classList.add("hidden");
    });

    document.addEventListener("keydown", (ev) => {
      const ctrl = ev.ctrlKey || ev.metaKey;
      if (ctrl && ev.key.toLowerCase() === "o") {
        ev.preventDefault();
        openDialog();
      } else if (ctrl && ev.key.toLowerCase() === "f") {
        ev.preventDefault();
        openSearch();
      } else if (ctrl && ev.key.toLowerCase() === "p") {
        ev.preventDefault();
        window.print();
      } else if (ev.key === "F5") {
        ev.preventDefault();
        reloadDoc();
      } else if (ev.key === "Escape") {
        closeSearch();
      }
    });

    ["dragenter", "dragover"].forEach((name) => {
      document.addEventListener(name, (ev) => {
        ev.preventDefault();
        $("drop-overlay").classList.remove("hidden");
      });
    });
    document.addEventListener("dragleave", (ev) => {
      if (ev.target === document || ev.relatedTarget === null) {
        $("drop-overlay").classList.add("hidden");
      }
    });
    document.addEventListener("drop", handleDrop);
  }

  async function boot() {
    bindUI();
    try {
      const fresh = await api("/api/state");
      state.settings = fresh.settings;
      applySettings();
      renderRecents();
      if (fresh.document) showDocument(fresh.document);
      else showWelcome();
    } catch (err) {
      showStatus(err.message);
    }
  }

  boot();
})();
