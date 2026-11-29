if (initProtected("peminjaman.html")) {
  const rows = document.getElementById("rows"), pager = document.getElementById("pager");
  const dlgAdd = document.getElementById("dlg-add"), formAdd = document.getElementById("form-add");
  const dlgEdit = document.getElementById("dlg-edit"), formEdit = document.getElementById("form-edit");
  const admin = isAdmin();
  let page = 1, editId = null;

  document.getElementById("judul").textContent = admin ? "Semua peminjaman" : "Peminjaman saya";
  document.getElementById("lead").textContent = admin ? "Pantau dan kelola peminjaman seluruh anggota." : "Riwayat dan pinjaman aktif Anda.";
  if (!admin) document.querySelectorAll(".col-user").forEach(e => e.remove());
  const cols = admin ? 7 : 6;

  async function load(p = 1) {
    page = p;
    rows.innerHTML = `<tr><td colspan="${cols}" class="loading">Memuat data...</td></tr>`;
    try {
      const r = await api("/peminjaman?" + qs({ page, limit: 10, status: document.getElementById("fs").value === "terlambat" ? "" : document.getElementById("fs").value,
        terlambat: document.getElementById("fs").value === "terlambat" ? "true" : "" }));
      if (!r.data || !r.data.length) { rows.innerHTML = `<tr><td colspan="${cols}" class="empty">Belum ada data peminjaman.</td></tr>`; renderPager(pager, null); return; }
      rows.innerHTML = r.data.map(m => {
        const telat = m.terlambat && m.status === "dipinjam";
        const bisaPerpanjang = m.status === "dipinjam" && !m.terlambat && m.perpanjangan < 2;
        return `<tr>
          <td>${esc(m.buku ? m.buku.judul : "-")}</td>
          ${admin ? `<td>${esc(m.user ? m.user.nama : "-")}</td>` : ""}
          <td>${tgl(m.tanggal_pinjam)}</td>
          <td class="${telat ? "terlambat" : ""}">${tgl(m.jatuh_tempo)}${telat ? ` (terlambat ${m.hari_terlambat} hari)` : ""}${m.perpanjangan ? `<div class="lead">Diperpanjang ${m.perpanjangan}x</div>` : ""}</td>
          <td><span class="status-${esc(m.status)}">${m.status === "dipinjam" ? "Dipinjam" : "Dikembalikan"}</span>${m.catatan ? `<div class="lead">${esc(m.catatan)}</div>` : ""}</td>
          <td class="${m.denda ? "terlambat" : ""}">${m.denda ? rupiah(m.denda) : "-"}</td>
          <td class="actions">${bisaPerpanjang ? `<button class="btn ghost sm" data-ext="${m.id}">Perpanjang</button>` : ""}${admin ? `<button class="btn ghost sm" data-edit="${m.id}">Ubah</button><button class="btn danger sm" data-del="${m.id}">Hapus</button>` : ""}</td></tr>`;
      }).join("");
      renderPager(pager, r.meta, load);
      rows.querySelectorAll("[data-edit]").forEach(b => b.onclick = () => openEdit(r.data.find(x => x.id == b.dataset.edit)));
      rows.querySelectorAll("[data-ext]").forEach(b => b.onclick = () => perpanjang(b.dataset.ext));
      rows.querySelectorAll("[data-del]").forEach(b => b.onclick = () => hapus(b.dataset.del));
    } catch (e) { rows.innerHTML = `<tr><td colspan="${cols}" class="empty">${esc(e.pesan)}</td></tr>`; }
  }

  async function openAdd(bukuId) {
    clearFieldErrors(formAdd);
    try {
      const r = await api("/buku?limit=100");
      const tersedia = (r.data || []).filter(b => b.stok > 0);
      formAdd.buku_id.innerHTML = `<option value="">Pilih buku</option>` + tersedia.map(b => `<option value="${b.id}">${esc(b.judul)} (stok ${b.stok})</option>`).join("");
      if (bukuId) formAdd.buku_id.value = bukuId;
      dlgAdd.showModal();
    } catch (e) { toast(e.pesan, true); }
  }

  function openEdit(m) {
    clearFieldErrors(formEdit); editId = m.id;
    formEdit.status.value = m.status; formEdit.catatan.value = m.catatan || "";
    dlgEdit.showModal();
  }

  async function perpanjang(id) {
    if (!confirm("Perpanjang peminjaman ini 7 hari?")) return;
    try { await api("/peminjaman/" + id + "/perpanjang", { method: "POST" }); toast("Peminjaman diperpanjang 7 hari"); load(page); }
    catch (e) { toast(e.pesan, true); }
  }

  async function hapus(id) {
    if (!confirm("Hapus data peminjaman ini?")) return;
    try { await api("/peminjaman/" + id, { method: "DELETE" }); toast("Data peminjaman dihapus"); load(page); }
    catch (e) { toast(e.pesan, true); }
  }

  formAdd.addEventListener("submit", async ev => {
    ev.preventDefault(); clearFieldErrors(formAdd);
    const b = document.getElementById("save-add"); b.disabled = true; b.textContent = "Memproses...";
    try {
      await api("/peminjaman", { method: "POST", body: { buku_id: parseInt(formAdd.buku_id.value, 10) || 0, durasi_hari: parseInt(formAdd.durasi_hari.value, 10) || 0 } });
      dlgAdd.close(); toast("Peminjaman berhasil dicatat"); load(1);
    } catch (e) { handleFormError(formAdd, e); }
    finally { b.disabled = false; b.textContent = "Pinjam"; }
  });

  formEdit.addEventListener("submit", async ev => {
    ev.preventDefault(); clearFieldErrors(formEdit);
    const b = document.getElementById("save-edit"); b.disabled = true; b.textContent = "Menyimpan...";
    try {
      await api("/peminjaman/" + editId, { method: "PUT", body: { status: formEdit.status.value, catatan: formEdit.catatan.value.trim() } });
      dlgEdit.close(); toast("Peminjaman diperbarui"); load(page);
    } catch (e) { handleFormError(formEdit, e); }
    finally { b.disabled = false; b.textContent = "Simpan"; }
  });

  document.querySelectorAll("[data-close]").forEach(b => b.onclick = () => document.getElementById(b.dataset.close).close());
  document.getElementById("btn-add").onclick = () => openAdd();
  document.getElementById("fs").addEventListener("change", () => load(1));

  const filterAwal = new URLSearchParams(location.search);
  if (filterAwal.get("terlambat") === "true") document.getElementById("fs").value = "terlambat";
  else if (filterAwal.get("status")) document.getElementById("fs").value = filterAwal.get("status");
  load(1);
  const pre = new URLSearchParams(location.search).get("buku");
  if (pre) openAdd(pre);
}
