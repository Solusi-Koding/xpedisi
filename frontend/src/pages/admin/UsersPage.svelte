<script lang="ts">
  import { onMount } from 'svelte';
  import { Plus, Search, Trash2, X } from '@lucide/svelte';
  import { api, type Branch } from '../../lib/api';
  import { formatDateTime } from '../../lib/format';
  import Pagination, { type PageMeta } from '../../components/Pagination.svelte';

  let users = $state<any[]>([]);
  let branches = $state<Branch[]>([]);
  let meta = $state<PageMeta>({ page: 1, per_page: 15, total: 0, last_page: 1 });
  let search = $state('');
  let roleFilter = $state('');
  let loading = $state(true);

  let showModal = $state(false);
  let editingId = $state<number | null>(null);
  let form = $state({ name: '', email: '', role: 'operator', branch_id: 0, password: '' });
  let errMsg = $state('');

  async function loadUsers(page = 1, perPage = meta.per_page) {
    loading = true;
    try {
      const params = new URLSearchParams({ page: String(page), per_page: String(perPage) });
      if (search.trim()) params.set('search', search.trim());
      if (roleFilter) params.set('role', roleFilter);
      const [uRes, bRes] = await Promise.all([
        api.get<{ users: any[]; meta: PageMeta }>(`/api/admin/users?${params.toString()}`),
        branches.length === 0 ? api.get<{ branches: Branch[] }>('/api/admin/branches') : Promise.resolve({ branches }),
      ]);
      users = uRes.users || [];
      meta = uRes.meta || meta;
      if (branches.length === 0) branches = bRes.branches || [];
    } finally {
      loading = false;
    }
  }

  onMount(() => loadUsers(1));

  function openNew() {
    editingId = null;
    errMsg = '';
    form = { name: '', email: '', role: 'operator', branch_id: branches[0]?.id || 0, password: '' };
    showModal = true;
  }

  function openEdit(u: any) {
    editingId = u.id;
    errMsg = '';
    form = { name: u.name, email: u.email, role: u.role, branch_id: u.branch_id || 0, password: '' };
    showModal = true;
  }

  async function submit(e: Event) {
    e.preventDefault();
    errMsg = '';
    const payload: any = {
      name: form.name,
      email: form.email,
      role: form.role,
      branch_id: form.branch_id > 0 ? Number(form.branch_id) : null,
      password: form.password,
    };
    try {
      if (editingId) await api.put(`/api/admin/users/${editingId}`, payload);
      else await api.post('/api/admin/users', payload);
      showModal = false;
      await loadUsers(meta.page);
    } catch (err: any) {
      errMsg = err?.message || 'Gagal menyimpan pengguna.';
    }
  }

  async function remove(u: any) {
    if (!confirm(`Hapus pengguna ${u.name}?`)) return;
    try {
      await api.del(`/api/admin/users/${u.id}`);
      await loadUsers(meta.page);
    } catch (err: any) {
      alert(err?.message || 'Gagal menghapus pengguna.');
    }
  }
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <div class="text-xs font-semibold uppercase tracking-wider text-[#FF4D1C]">Akun &amp; Hak Akses</div>
      <h1 class="text-2xl font-bold text-[#0D1321] mt-0.5">Manajemen Pengguna & Staf</h1>
    </div>
    <button type="button" onclick={openNew} class="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-xl bg-[#FF4D1C] hover:bg-[#E03D10] text-white text-sm font-semibold cursor-pointer">
      <Plus class="w-4 h-4" /> Tambah Staf
    </button>
  </div>

  <div class="bg-white rounded-2xl border border-[#DDD8CE] p-4 flex flex-wrap gap-3">
    <div class="relative flex-1 min-w-[200px] max-w-md">
      <Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
      <input type="text" bind:value={search} onkeydown={(e) => e.key === 'Enter' && loadUsers(1)} placeholder="Cari nama atau email..." class="w-full pl-9 pr-3 py-2 rounded-xl border border-[#D4CFC4] text-sm" />
    </div>
    <select bind:value={roleFilter} onchange={() => loadUsers(1)} class="rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm bg-white">
      <option value="">Semua Role</option>
      <option value="admin">Admin</option>
      <option value="finance">Finance / Keuangan</option>
      <option value="operator">Operator Cabang</option>
    </select>
    <button type="button" onclick={() => loadUsers(1)} class="px-4 py-2 rounded-xl bg-[#0D1321] text-white text-sm font-semibold cursor-pointer">Filter</button>
  </div>

  <div class="bg-white rounded-2xl border border-[#DDD8CE] overflow-hidden">
    {#if loading}
      <div class="p-8 text-sm font-mono text-slate-500">Memuat daftar staf...</div>
    {:else}
      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="bg-[#F6F4EF] text-[11px] font-mono text-slate-500 uppercase border-b border-[#DDD8CE]">
            <tr>
              <th class="text-left px-4 py-3">Nama & Email</th>
              <th class="text-left px-4 py-3">Role</th>
              <th class="text-left px-4 py-3">Cabang Penempatan</th>
              <th class="text-left px-4 py-3">Terdaftar</th>
              <th class="text-right px-4 py-3">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[#EFECE6]">
            {#each users as u}
              <tr class="hover:bg-[#F6F4EF]/50">
                <td class="px-4 py-3">
                  <div class="font-bold text-[#0D1321]">{u.name}</div>
                  <div class="text-xs font-mono text-slate-500">{u.email}</div>
                </td>
                <td class="px-4 py-3">
                  <span class="px-2.5 py-0.5 rounded-full text-xs font-mono font-semibold uppercase bg-[#0D1321] text-white">{u.role}</span>
                </td>
                <td class="px-4 py-3 text-xs font-medium text-slate-700">{u.branch_name}</td>
                <td class="px-4 py-3 text-xs font-mono text-slate-500">{formatDateTime(u.created_at)}</td>
                <td class="px-4 py-3 text-right space-x-2">
                  <button type="button" onclick={() => openEdit(u)} class="text-xs font-semibold text-[#FF4D1C] cursor-pointer">Edit</button>
                  <button type="button" onclick={() => remove(u)} class="p-1 text-rose-600 cursor-pointer"><Trash2 class="w-4 h-4 inline" /></button>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
      <Pagination {meta} onChange={loadUsers} />
    {/if}
  </div>
</div>

{#if showModal}
  <div class="fixed inset-0 z-50 bg-[#0D1321]/70 flex items-center justify-center p-4">
    <div class="bg-white rounded-2xl shadow-2xl w-full max-w-md p-6 space-y-4">
      <div class="flex justify-between items-center border-b border-[#EFECE6] pb-3">
        <h2 class="font-bold text-lg">{editingId ? 'Edit Staf' : 'Tambah Staf Baru'}</h2>
        <button type="button" onclick={() => (showModal = false)} class="cursor-pointer"><X class="w-5 h-5" /></button>
      </div>
      <form onsubmit={submit} class="space-y-3 text-sm">
        <input type="text" required placeholder="Nama Lengkap" bind:value={form.name} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2" />
        <input type="email" required placeholder="Email Login" bind:value={form.email} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2" />
        <div class="grid grid-cols-2 gap-3">
          <select bind:value={form.role} class="rounded-xl border border-[#D4CFC4] px-3 py-2">
            <option value="admin">Admin</option>
            <option value="finance">Finance</option>
            <option value="operator">Operator</option>
          </select>
          <select bind:value={form.branch_id} class="rounded-xl border border-[#D4CFC4] px-3 py-2">
            <option value={0}>Kantor Pusat</option>
            {#each branches as b}<option value={b.id}>{b.name}</option>{/each}
          </select>
        </div>
        <input
          type="password"
          required={!editingId}
          placeholder={editingId ? 'Kata sandi baru (kosongkan jika tetap)' : 'Kata sandi (min. 6 karakter)'}
          bind:value={form.password}
          class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2"
        />
        {#if errMsg}<div class="text-xs text-rose-700">{errMsg}</div>{/if}
        <div class="flex justify-end gap-2 pt-2">
          <button type="button" onclick={() => (showModal = false)} class="px-4 py-2 rounded-xl border border-[#D4CFC4] cursor-pointer">Batal</button>
          <button type="submit" class="px-5 py-2 rounded-xl bg-[#FF4D1C] text-white font-semibold cursor-pointer">Simpan</button>
        </div>
      </form>
    </div>
  </div>
{/if}
