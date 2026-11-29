if (initProtected("pengguna.html")) {
  if (!isAdmin()) { location.href = "index.html"; }
  const rows = document.getElementById("rows"), pager = document.getElementById("pager");
  const dlg = document.getElementById("dlg"), form = document.getElementById("form");
  const me = getUser() || {};
  let page = 1, editId = null;

  async function load(p = 1) {
    page = p;
    rows.innerHTML = `<tr><td colspan="5" class="loading">Memuat data...</td></tr>`;
    try {
      const r = await api("/pengguna?" + qs({ page, limit: 10, q: document.getElementById("q").value.trim(), peran: document.getElementById("f-peran").value }));
      if (!r.data || !r.data.length) rows.innerHTML = `<tr><td colspan="5" class="empty">Tidak ada pengguna yang cocok.</td></tr>`;
      else rows.innerHTML = r.data.map(u => `<tr><td>${esc(u.nama)}${u.id === me.id ? " <small>(Anda)</small>" : ""}</td><td>${esc(u.email)}</td>
        <td><span class="badge ${esc(u.peran)}">${esc(peranLabel(u.peran))}</span></td><td>${tgl(u.created_at)}</td>
        <td class="actions"><button class="btn ghost sm" data-edit="${u.id}">Ubah</button>${u.id === me.id ? "" : `<button class="btn danger sm" data-del="${u.id}">Hapus</button>`}</td></tr>`).join("");
      renderPager(pager, r.meta, load);
      rows.querySelectorAll("[data-edit]").forEach(b => b.onclick = () => openForm(r.data.find(x => x.id == b.dataset.edit)));
      rows.querySelectorAll("[data-del]").forEach(b => b.onclick = () => hapus(b.dataset.del, r.data.find(x => x.id == b.dataset.del)));
    } catch (e) { rows.innerHTML = `<tr><td colspan="5" class="empty">${esc(e.pesan)}</td></tr>`; }
  }

  function openForm(u) {
    clearFieldErrors(form); form.reset();
    editId = u ? u.id : null;
    document.getElementById("dlg-title").textContent = u ? "Ubah pengguna" : "Tambah pengguna";
    document.getElementById("lbl-pw").textContent = u ? "Kata sandi baru (kosongkan jika tidak diganti)" : "Kata sandi (minimal 6 karakter)";
    if (u) { form.nama.value = u.nama; form.email.value = u.email; form.peran.value = u.peran; }
    dlg.showModal();
  }

  async function hapus(id, u) {
    if (!confirm(`Hapus akun ${u ? u.nama : "ini"}? Riwayat peminjamannya ikut terhapus.`)) return;
    try { await api("/pengguna/" + id, { method: "DELETE" }); toast("Pengguna dihapus"); load(page); }
    catch (e) { toast(e.pesan, true); }
  }

  form.addEventListener("submit", async ev => {
    ev.preventDefault(); clearFieldErrors(form);
    const save = document.getElementById("save"); save.disabled = true; save.textContent = "Menyimpan...";
    try {
      const body = { nama: form.nama.value.trim(), email: form.email.value.trim(), peran: form.peran.value, password: form.password.value };
      if (editId) await api("/pengguna/" + editId, { method: "PUT", body });
      else await api("/pengguna", { method: "POST", body });
      dlg.close(); toast(editId ? "Pengguna diperbarui" : "Pengguna ditambahkan"); load(editId ? page : 1);
    } catch (e) { handleFormError(form, e); }
    finally { save.disabled = false; save.textContent = "Simpan"; }
  });

  document.getElementById("btn-add").onclick = () => openForm(null);
  document.getElementById("cancel").onclick = () => dlg.close();
  document.getElementById("q").addEventListener("input", debounce(() => load(1)));
  document.getElementById("f-peran").addEventListener("change", () => load(1));
  load(1);
}
