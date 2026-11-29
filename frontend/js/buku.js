if (initProtected("buku.html")) {
  const rows = document.getElementById("rows"), pager = document.getElementById("pager");
  const dlg = document.getElementById("dlg"), form = document.getElementById("form");
  const admin = isAdmin();
  let page = 1, editId = null, kategori = [];
  if (admin) document.getElementById("btn-add").classList.remove("hidden");

  async function loadKategori() {
    try {
      const r = await api("/kategori?limit=100");
      kategori = r.data || [];
      const opts = kategori.map(k => `<option value="${k.id}">${esc(k.nama)}</option>`).join("");
      document.getElementById("fk").innerHTML = `<option value="">Semua kategori</option>` + opts;
      form.kategori_id.innerHTML = `<option value="">Pilih kategori</option>` + opts;
    } catch (e) { toast(e.pesan, true); }
  }

  async function load(p = 1) {
    page = p;
    rows.innerHTML = `<tr><td colspan="6" class="loading">Memuat data...</td></tr>`;
    const srt = (document.getElementById("sort").value || ":").split(":");
    try {
      const r = await api("/buku?" + qs({ page, limit: 10, q: document.getElementById("q").value.trim(), kategori_id: document.getElementById("fk").value,
        tersedia: document.getElementById("tersedia").checked ? "true" : "", sort: srt[0], order: srt[1] }));
      if (!r.data || !r.data.length) rows.innerHTML = `<tr><td colspan="6" class="empty">Tidak ada buku yang cocok.</td></tr>`;
      else rows.innerHTML = r.data.map(b => `<tr>
        <td>${esc(b.judul)}</td><td>${esc(b.penulis)}</td><td>${b.tahun}</td><td>${esc(b.kategori ? b.kategori.nama : "-")}</td><td><span class="${b.stok < 1 ? "stok-habis" : b.stok <= 2 ? "stok-tipis" : ""}">${b.stok < 1 ? "Habis" : b.stok}</span></td>
        <td class="actions">
          <button class="btn sm" data-pinjam="${b.id}" ${b.stok < 1 ? "disabled" : ""}>Pinjam</button>
          ${admin ? `<button class="btn ghost sm" data-edit="${b.id}">Ubah</button><button class="btn danger sm" data-del="${b.id}">Hapus</button>` : ""}
        </td></tr>`).join("");
      renderPager(pager, r.meta, load);
      rows.querySelectorAll("[data-pinjam]").forEach(x => x.onclick = () => location.href = "peminjaman.html?buku=" + x.dataset.pinjam);
      rows.querySelectorAll("[data-edit]").forEach(x => x.onclick = () => openForm(r.data.find(b => b.id == x.dataset.edit)));
      rows.querySelectorAll("[data-del]").forEach(x => x.onclick = () => hapus(x.dataset.del));
    } catch (e) { rows.innerHTML = `<tr><td colspan="6" class="empty">${esc(e.pesan)}</td></tr>`; }
  }

  function openForm(b) {
    clearFieldErrors(form); form.reset();
    editId = b ? b.id : null;
    document.getElementById("dlg-title").textContent = b ? "Ubah buku" : "Tambah buku";
    if (b) { form.judul.value = b.judul; form.penulis.value = b.penulis; form.tahun.value = b.tahun; form.stok.value = b.stok; form.kategori_id.value = b.kategori_id; }
    dlg.showModal();
  }

  async function hapus(id) {
    if (!confirm("Hapus buku ini?")) return;
    try { await api("/buku/" + id, { method: "DELETE" }); toast("Buku dihapus"); load(page); }
    catch (e) { toast(e.pesan, true); }
  }

  form.addEventListener("submit", async ev => {
    ev.preventDefault(); clearFieldErrors(form);
    const save = document.getElementById("save"); save.disabled = true; save.textContent = "Menyimpan...";
    const body = {
      judul: form.judul.value.trim(), penulis: form.penulis.value.trim(),
      tahun: parseInt(form.tahun.value, 10) || 0,
      stok: form.stok.value === "" ? null : parseInt(form.stok.value, 10),
      kategori_id: parseInt(form.kategori_id.value, 10) || 0,
    };
    try {
      if (editId) await api("/buku/" + editId, { method: "PUT", body });
      else await api("/buku", { method: "POST", body });
      dlg.close(); toast(editId ? "Buku diperbarui" : "Buku ditambahkan"); load(editId ? page : 1);
    } catch (e) { handleFormError(form, e); }
    finally { save.disabled = false; save.textContent = "Simpan"; }
  });

  document.getElementById("btn-add").onclick = () => openForm(null);
  document.getElementById("cancel").onclick = () => dlg.close();
  document.getElementById("q").addEventListener("input", debounce(() => load(1)));
  document.getElementById("fk").addEventListener("change", () => load(1));
  document.getElementById("sort").addEventListener("change", () => load(1));
  document.getElementById("tersedia").addEventListener("change", () => load(1));
  loadKategori().then(() => load(1));
}
