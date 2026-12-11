<script lang="ts">
  import { onMount } from 'svelte';
  import { Plus, Search, X } from '@lucide/svelte';
  import { api } from '../../lib/api';
  import { formatIDR } from '../../lib/format';
  import Pagination, { type PageMeta } from '../../components/Pagination.svelte';

  let customers = $state<any[]>([]);
  let meta = $state<PageMeta>({ page: 1, per_page: 15, total: 0, last_page: 1 });
  let search = $state('');
  let typeFilter = $state('');
  let loading = $state(true);

  let showModal = $state(false);
  let editingId = $state<number | null>(null);
  let form = $state({
    code: '',
    name: '',
    type: 'corporate',
    contact_person: '',
    phone: '',
    email: '',
    address: '',
    city: '',
    npwp: '',
    credit_limit: 25000000,
    payment_terms_days: 14,
    is_active: true,
  });
  let errMsg = $state('');

  async function loadCustomers(page = 1, perPage = meta.per_page) {
    loading = true;
    try {
      const params = new URLSearchParams({ page: String(page), per_page: String(perPage) });
      if (search.trim()) params.set('search', search.trim());
      if (typeFilter) params.set('type', typeFilter);
      const res = await api.get<{ customers: any[]; meta: PageMeta }>(`/api/admin/customers?${params.toString()}`);
      customers = res.customers || [];
      meta = res.meta || meta;
    } finally {
      loading = false;
    }
  }

  onMount(() => loadCustomers(1));

  function openNew() {
    editingId = null;
    errMsg = '';
    form = { code: '', name: '', type: 'corporate', contact_person: '', phone: '', email: '', address: '', city: '', npwp: '', credit_limit: 25000000, payment_terms_days: 14, is_active: true };
    showModal = true;
  }

  function openEdit(c: any) {
    editingId = c.id;
    errMsg = '';
    form = { ...c };
    showModal = true;
  }

  async function submit(e: Event) {
    e.preventDefault();
    errMsg = '';
    const payload = { ...form, credit_limit: Number(form.credit_limit), payment_terms_days: Number(form.payment_terms_days) };
    try {
      if (editingId) await api.put(`/api/admin/customers/${editingId}`, payload);
      else await api.post('/api/admin/customers', payload);
      showModal = false;
      await loadCustomers();
    } catch (err: any) {
      errMsg = err?.message || 'Gagal menyimpan pelanggan.';
    }
  }
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <h1 class="text-2xl font-extrabold text-slate-900">Pelanggan & Akun Korporat</h1>
      <p class="text-sm text-slate-500 mt-0.5">Kelola data pelanggan, limit kredit tempo, dan pantau sisa piutang per pelanggan.</p>
    </div>
    <button type="button" onclick={openNew} class="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-xl bg-orange-600 text-white text-sm font-semibold cursor-pointer">
      <Plus class="w-4 h-4" /> Tambah Pelanggan
    </button>
  </div>

  <div class="bg-white rounded-2xl border border-[#DDD8CE] p-4 flex flex-wrap gap-3">
    <div class="relative flex-1 max-w-md">
      <Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
      <input type="text" bind:value={search} onkeydown={(e) => e.key === 'Enter' && loadCustomers(1)} placeholder="Cari nama, kode, atau telepon..." class="w-full pl-9 pr-3 py-2 rounded-xl border border-[#D4CFC4] text-sm" />
    </div>
    <select bind:value={typeFilter} onchange={() => loadCustomers(1)} class="rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm bg-white">
      <option value="">Semua Tipe</option>
      <option value="corporate">Korporat</option>
      <option value="retail">Retail</option>
    </select>
    <button type="button" onclick={() => loadCustomers(1)} class="px-4 py-2 rounded-xl bg-[#0D1321] text-white text-sm font-semibold cursor-pointer">Cari</button>
  </div>

  <div class="bg-white rounded-2xl border border-[#DDD8CE] shadow-xs overflow-hidden">
    {#if loading}
      <div class="p-8 text-sm text-slate-500">Memuat pelanggan...</div>
    {:else}
      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="bg-slate-50 text-xs text-slate-500 uppercase border-b border-slate-200">
            <tr>
              <th class="text-left px-4 py-3">Kode & Nama</th>
              <th class="text-left px-4 py-3">Tipe</th>
              <th class="text-left px-4 py-3">Kontak & Kota</th>
              <th class="text-right px-4 py-3">Limit Kredit</th>
              <th class="text-right px-4 py-3">Total Order</th>
              <th class="text-right px-4 py-3">Piutang Berjalan</th>
              <th class="text-right px-4 py-3">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            {#each customers as c}
              <tr class="hover:bg-slate-50/70">
                <td class="px-4 py-3">
                  <div class="font-bold text-slate-900">{c.name}</div>
                  <div class="text-xs font-mono text-slate-500">{c.code}</div>
                </td>
                <td class="px-4 py-3 text-xs uppercase font-semibold">{c.type} ({c.payment_terms_days} hr)</td>
                <td class="px-4 py-3 text-xs text-slate-600">{c.contact_person} &bull; {c.phone}<div class="text-slate-400">{c.city}</div></td>
                <td class="px-4 py-3 text-right">{formatIDR(c.credit_limit)}</td>
                <td class="px-4 py-3 text-right font-semibold">{c.total_orders}</td>
                <td class="px-4 py-3 text-right font-bold {c.outstanding_balance > 0 ? 'text-rose-700' : 'text-slate-500'}">{formatIDR(c.outstanding_balance)}</td>
                <td class="px-4 py-3 text-right">
                  <button type="button" onclick={() => openEdit(c)} class="text-xs font-semibold text-orange-600 cursor-pointer">Edit</button>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
      <Pagination {meta} onChange={loadCustomers} />
    {/if}
  </div>
</div>

{#if showModal}
  <div class="fixed inset-0 z-50 bg-slate-950/60 flex items-center justify-center p-4">
    <div class="bg-white rounded-2xl shadow-2xl w-full max-w-xl p-6 space-y-4">
      <div class="flex justify-between items-center border-b border-slate-200 pb-3">
        <h2 class="font-bold text-lg">{editingId ? 'Edit Pelanggan' : 'Tambah Pelanggan'}</h2>
        <button type="button" onclick={() => (showModal = false)} class="cursor-pointer"><X class="w-5 h-5" /></button>
      </div>
      <form onsubmit={submit} class="space-y-3 text-sm">
        <div class="grid grid-cols-3 gap-3">
          <input type="text" placeholder="Kode (opsional)" bind:value={form.code} class="rounded-xl border border-slate-300 px-3 py-2 uppercase" />
          <input type="text" required placeholder="Nama Perusahaan / Pelanggan" bind:value={form.name} class="col-span-2 rounded-xl border border-slate-300 px-3 py-2" />
        </div>
        <div class="grid grid-cols-3 gap-3">
          <select bind:value={form.type} class="rounded-xl border border-slate-300 px-3 py-2">
            <option value="corporate">Korporat (B2B)</option>
            <option value="retail">Retail</option>
          </select>
          <input type="text" placeholder="PIC / Contact Person" bind:value={form.contact_person} class="rounded-xl border border-slate-300 px-3 py-2" />
          <input type="text" required placeholder="No. HP / Telp" bind:value={form.phone} class="rounded-xl border border-slate-300 px-3 py-2" />
        </div>
        <div class="grid grid-cols-2 gap-3">
          <input type="email" placeholder="Email" bind:value={form.email} class="rounded-xl border border-slate-300 px-3 py-2" />
          <input type="text" placeholder="Kota" bind:value={form.city} class="rounded-xl border border-slate-300 px-3 py-2" />
        </div>
        <input type="text" placeholder="Alamat" bind:value={form.address} class="w-full rounded-xl border border-slate-300 px-3 py-2" />
        <div class="grid grid-cols-3 gap-3">
          <input type="text" placeholder="NPWP" bind:value={form.npwp} class="rounded-xl border border-slate-300 px-3 py-2" />
          <div><label class="text-xs" for="cu_lim">Limit Kredit</label><input id="cu_lim" type="number" min="0" bind:value={form.credit_limit} class="w-full rounded-xl border border-slate-300 px-3 py-2" /></div>
          <div><label class="text-xs" for="cu_trm">Termin (Hari)</label><input id="cu_trm" type="number" min="0" bind:value={form.payment_terms_days} class="w-full rounded-xl border border-slate-300 px-3 py-2" /></div>
        </div>
        {#if errMsg}<div class="text-xs text-rose-700">{errMsg}</div>{/if}
        <div class="flex justify-end gap-2 pt-2">
          <button type="button" onclick={() => (showModal = false)} class="px-4 py-2 rounded-xl border border-slate-300 cursor-pointer">Batal</button>
          <button type="submit" class="px-5 py-2 rounded-xl bg-orange-600 text-white font-semibold cursor-pointer">Simpan</button>
        </div>
      </form>
    </div>
  </div>
{/if}
