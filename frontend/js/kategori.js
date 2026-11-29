if (initProtected("kategori.html")) {
  const rows = document.getElementById("rows"), pager = document.getElementById("pager");
  const dlg = document.getElementById("dlg"), form = document.getElementById("form");
  const admin = isAdmin();
  let page = 1, editId = null;
  if (admin) document.getElementById("btn-add").classList.remove("hidden");

  async function load(p = 1) {
    page = p;
    rows.innerHTML = `<tr><td colspan="3" class="loading">Memuat data...</td></tr>`;
    try {
      const r = await api("/kategori?" + qs({ page, limit: 10, q: document.getElementById("q").value.trim() }));
      if (!r.data || !r.data.length) rows.innerHTML = `<tr><td colspan="3" class="empty">Belum ada kategori.${admin ? " Tambahkan yang pertama." : ""}</td></tr>`;
      else rows.innerHTML = r.data.map(k => `<tr><td>${esc(k.nama)}</td><td>${esc(k.deskripsi) || "-"}</td>
        <td class="actions">${admin ? `<button class="btn ghost sm" data-edit="${k.id}">Ubah</button><button class="btn danger sm" data-del="${k.id}">Hapus</button>` : ""}</td></tr>`).join("");
      renderPager(pager, r.meta, load);
      rows.querySelectorAll("[data-edit]").forEach(b => b.onclick = () => openForm(r.data.find(x => x.id == b.dataset.edit)));
      rows.querySelectorAll("[data-del]").forEach(b => b.onclick = () => hapus(b.dataset.del));
    } catch (e) { rows.innerHTML = `<tr><td colspan="3" class="empty">${esc(e.pesan)}</td></tr>`; }
  }

  function openForm(k) {
    clearFieldErrors(form); form.reset();
    editId = k ? k.id : null;
    document.getElementById("dlg-title").textContent = k ? "Ubah kategori" : "Tambah kategori";
    if (k) { form.nama.value = k.nama; form.deskripsi.value = k.deskripsi || ""; }
    dlg.showModal();
  }

  async function hapus(id) {
    if (!confirm("Hapus kategori ini?")) return;
    try { await api("/kategori/" + id, { method: "DELETE" }); toast("Kategori dihapus"); load(page); }
    catch (e) { toast(e.pesan, true); }
  }

  form.addEventListener("submit", async ev => {
    ev.preventDefault(); clearFieldErrors(form);
    const save = document.getElementById("save"); save.disabled = true; save.textContent = "Menyimpan...";
    try {
      const body = { nama: form.nama.value.trim(), deskripsi: form.deskripsi.value.trim() };
      if (editId) await api("/kategori/" + editId, { method: "PUT", body });
      else await api("/kategori", { method: "POST", body });
      dlg.close(); toast(editId ? "Kategori diperbarui" : "Kategori ditambahkan"); load(editId ? page : 1);
    } catch (e) { handleFormError(form, e); }
    finally { save.disabled = false; save.textContent = "Simpan"; }
  });

  document.getElementById("btn-add").onclick = () => openForm(null);
  document.getElementById("cancel").onclick = () => dlg.close();
  document.getElementById("q").addEventListener("input", debounce(() => load(1)));
  load(1);
}
