const TOKEN_KEY = "perpus_token";
const USER_KEY = "perpus_user";

const getToken = () => localStorage.getItem(TOKEN_KEY);
const getUser = () => { try { return JSON.parse(localStorage.getItem(USER_KEY)); } catch { return null; } };
const isAdmin = () => (getUser() || {}).peran === "admin";
const peranLabel = p => (p === "admin" ? "admin" : "pengguna");
function setSession(token, user) { localStorage.setItem(TOKEN_KEY, token); localStorage.setItem(USER_KEY, JSON.stringify(user)); }
function clearSession() { localStorage.removeItem(TOKEN_KEY); localStorage.removeItem(USER_KEY); }

function esc(s) {
  return String(s ?? "").replace(/[&<>"']/g, ch => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[ch]));
}
const tgl = s => s ? new Date(s).toLocaleDateString("id-ID", { day: "numeric", month: "short", year: "numeric" }) : "-";
const rupiah = n => "Rp" + Number(n || 0).toLocaleString("id-ID");
const qs = obj => { const p = new URLSearchParams(); Object.entries(obj).forEach(([k, v]) => { if (v !== "" && v != null) p.set(k, v); }); return p.toString(); };

// Pemanggil API terpusat. 401 -> hapus sesi lalu arahkan ke login.
async function api(path, { method = "GET", body } = {}) {
  const headers = { Accept: "application/json" };
  const t = getToken();
  if (t) headers.Authorization = "Bearer " + t;
  if (body !== undefined) headers["Content-Type"] = "application/json";

  let res;
  try {
    res = await fetch(window.API_URL + path, { method, headers, body: body !== undefined ? JSON.stringify(body) : undefined });
  } catch {
    throw { status: 0, pesan: "Tidak dapat terhubung ke server. Periksa koneksi Anda." };
  }
  let json = {};
  try { json = await res.json(); } catch { /* respons bukan JSON */ }

  if (res.status === 401 && !path.startsWith("/auth/login")) {
    clearSession();
    location.href = "login.html";
    throw { status: 401, pesan: "Sesi berakhir, silakan login kembali." };
  }
  if (!res.ok) throw { status: res.status, pesan: json.pesan || "Terjadi kesalahan", errors: json.errors || null };
  return json;
}

function toast(pesan, err = false) {
  let box = document.getElementById("toasts");
  if (!box) { box = document.createElement("div"); box.id = "toasts"; document.body.appendChild(box); }
  const el = document.createElement("div");
  el.className = "toast" + (err ? " err" : "");
  el.setAttribute("role", err ? "alert" : "status");
  el.textContent = pesan;
  box.appendChild(el);
  setTimeout(() => el.remove(), 4200);
}

// Tampilkan pesan validasi 422 per kolom (name input = nama field JSON).
function clearFieldErrors(form) {
  form.querySelectorAll(".field-error").forEach(e => e.remove());
  form.querySelectorAll(".invalid").forEach(e => e.classList.remove("invalid"));
}
function showFieldErrors(form, errors) {
  clearFieldErrors(form);
  Object.entries(errors || {}).forEach(([field, msg]) => {
    const input = form.elements[field];
    if (!input) return;
    input.classList.add("invalid");
    const p = document.createElement("div");
    p.className = "field-error";
    p.textContent = msg;
    input.insertAdjacentElement("afterend", p);
  });
}
// Dipakai form: tangani error API (422 -> per kolom, lainnya -> toast).
function handleFormError(form, e) {
  if (e.status === 422) { showFieldErrors(form, e.errors); toast(e.pesan, true); }
  else toast(e.pesan || "Terjadi kesalahan", true);
}

function requireAuth() {
  if (!getToken()) { location.href = "login.html"; return false; }
  return true;
}

function renderTopbar(active) {
  const u = getUser() || {};
  const links = [["index.html", "Beranda"], ["kategori.html", "Kategori"], ["buku.html", "Buku"], ["peminjaman.html", "Peminjaman"]];
  if (u.peran === "admin") links.push(["pengguna.html", "Pengguna"]);
  document.getElementById("topbar").innerHTML = `
    <a class="brand" href="index.html">Perpustakaan Mini</a>
    <nav aria-label="Menu utama">${links.map(([h, t]) => `<a href="${h}" class="${h === active ? "active" : ""}">${t}</a>`).join("")}</nav>
    <div class="me"><span>${esc(u.nama)} <span class="badge">${esc(peranLabel(u.peran))}</span></span>
    <button class="btn ghost sm" id="btn-logout">Keluar</button></div>`;
  document.getElementById("btn-logout").onclick = async () => {
    try { await api("/auth/logout", { method: "POST" }); } catch { /* abaikan */ }
    clearSession();
    location.href = "login.html";
  };
}

function renderPager(el, m, onPage) {
  if (!m || m.total_halaman <= 1) { el.innerHTML = m && m.total ? `<span>${m.total} data</span>` : ""; return; }
  el.innerHTML = `<span>Halaman ${m.halaman} dari ${m.total_halaman} (${m.total} data)</span>
    <button class="btn ghost sm" id="pg-prev" ${m.halaman <= 1 ? "disabled" : ""}>Sebelumnya</button>
    <button class="btn ghost sm" id="pg-next" ${m.halaman >= m.total_halaman ? "disabled" : ""}>Berikutnya</button>`;
  el.querySelector("#pg-prev").onclick = () => onPage(m.halaman - 1);
  el.querySelector("#pg-next").onclick = () => onPage(m.halaman + 1);
}

function debounce(fn, ms = 350) { let t; return (...a) => { clearTimeout(t); t = setTimeout(() => fn(...a), ms); }; }

// Halaman terlindungi: panggil di awal skrip halaman.
function initProtected(active) {
  if (!requireAuth()) return false;
  renderTopbar(active);
  return true;
}
