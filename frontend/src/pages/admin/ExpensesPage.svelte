<script lang="ts">
  import { onMount } from 'svelte';
  import { Plus, Search, Trash2, X } from '@lucide/svelte';
  import { api, type Branch } from '../../lib/api';
  import { EXPENSE_CATEGORIES, formatDate, formatIDR } from '../../lib/format';
  import Pagination, { type PageMeta } from '../../components/Pagination.svelte';

  let expenses = $state<any[]>([]);
  let meta = $state<PageMeta>({ page: 1, per_page: 15, total: 0, last_page: 1 });
  let totalFiltered = $state(0);
  let branches = $state<Branch[]>([]);
  let categoryFilter = $state('');
  let branchFilter = $state('');
  let search = $state('');
  let fromDate = $state('');
  let toDate = $state('');
  let loading = $state(true);

  let showModal = $state(false);
  let editingId = $state<number | null>(null);
  let form = $state({
    branch_id: 0,
    category: 'fuel',
    description: '',
    amount: 0,
    expense_date: new Date().toISOString().slice(0, 10),
    payment_method: 'cash',
    reference_no: '',
  });
  let errMsg = $state('');

  async function loadExpenses(page = 1, perPage = meta.per_page) {
    loading = true;
    try {
      const params = new URLSearchParams({ page: String(page), per_page: String(perPage) });
      if (categoryFilter) params.set('category', categoryFilter);
      if (branchFilter) params.set('branch_id', branchFilter);
      if (search.trim()) params.set('search', search.trim());
      if (fromDate) params.set('from_date', fromDate);
      if (toDate) params.set('to_date', toDate);

      const [expRes, brRes] = await Promise.all([
        api.get<{ expenses: any[]; total_amount: number; meta: PageMeta }>(`/api/admin/expenses?${params.toString()}`),
        branches.length === 0 ? api.get<{ branches: Branch[] }>('/api/admin/branches') : Promise.resolve({ branches }),
      ]);
      expenses = expRes.expenses || [];
      totalFiltered = expRes.total_amount || 0;
      meta = expRes.meta || meta;
      if (branches.length === 0) branches = brRes.branches || [];
    } finally {
      loading = false;
    }
  }

  onMount(() => loadExpenses(1));

  function openCreate() {
    editingId = null;
    errMsg = '';
    form = {
      branch_id: branches[0]?.id || 0,
      category: 'fuel',
      description: '',
      amount: 0,
      expense_date: new Date().toISOString().slice(0, 10),
      payment_method: 'cash',
      reference_no: '',
    };
    showModal = true;
  }

  function openEdit(item: any) {
    editingId = item.id;
    errMsg = '';
    form = {
      branch_id: item.branch_id || 0,
      category: item.category,
      description: item.description,
      amount: item.amount,
      expense_date: item.expense_date,
      payment_method: item.payment_method,
      reference_no: item.reference_no || '',
    };
    showModal = true;
  }

  async function submit(e: Event) {
    e.preventDefault();
    errMsg = '';
    const payload = {
      ...form,
      branch_id: form.branch_id > 0 ? Number(form.branch_id) : null,
      amount: Number(form.amount),
    };
    try {
      if (editingId) await api.put(`/api/admin/expenses/${editingId}`, payload);
      else await api.post('/api/admin/expenses', payload);
      showModal = false;
      await loadExpenses(meta.page);
    } catch (err: any) {
      errMsg = err?.message || 'Gagal menyimpan biaya.';
    }
  }

  async function remove(id: number) {
    if (!confirm('Hapus catatan biaya operasional ini?')) return;
    await api.del(`/api/admin/expenses/${id}`);
    await loadExpenses(meta.page);
  }
</script>

<div class="space-y-5">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <div class="text-xs font-semibold uppercase tracking-wider text-[#FF4D1C]">Pengeluaran Operasional</div>
      <h1 class="text-2xl font-bold text-[#0D1321] mt-0.5">Biaya Operasional</h1>
    </div>
    <button type="button" onclick={openCreate} class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-[#FF4D1C] hover:bg-[#E03D10] text-white text-sm font-semibold cursor-pointer">
      <Plus class="w-4 h-4" /> Catat Biaya
    </button>
  </div>

  <div class="bg-white rounded-2xl border border-[#DDD8CE] p-4 grid sm:grid-cols-2 lg:grid-cols-6 gap-2.5 items-center">
    <div class="relative lg:col-span-2">
      <Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
      <input type="text" bind:value={search} onkeydown={(e) => e.key === 'Enter' && loadExpenses(1)} placeholder="Cari keterangan, no. bukti..." class="w-full pl-9 pr-3 py-2 rounded-xl border border-[#D4CFC4] text-sm" />
    </div>
    <select bind:value={categoryFilter} onchange={() => loadExpenses(1)} class="rounded-xl border border-[#D4CFC4] px-2.5 py-2 text-xs bg-white">
      <option value="">Semua Kategori</option>
      {#each Object.entries(EXPENSE_CATEGORIES) as [k, label]}<option value={k}>{label}</option>{/each}
    </select>
    <select bind:value={branchFilter} onchange={() => loadExpenses(1)} class="rounded-xl border border-[#D4CFC4] px-2.5 py-2 text-xs bg-white">
      <option value="">Semua Cabang</option>
      {#each branches as b}<option value={String(b.id)}>{b.name}</option>{/each}
    </select>
    <input type="date" bind:value={fromDate} onchange={() => loadExpenses(1)} class="rounded-xl border border-[#D4CFC4] px-2.5 py-2 text-xs font-mono" />
    <div class="text-right text-xs font-mono">
      <span class="text-slate-500">Total:</span>
      <strong class="text-rose-700 text-sm block">{formatIDR(totalFiltered)}</strong>
    </div>
  </div>

  <div class="bg-white rounded-2xl border border-[#DDD8CE] shadow-xs overflow-hidden">
    {#if loading}
      <div class="p-8 text-sm font-mono text-slate-500">Memuat data biaya...</div>
    {:else if expenses.length === 0}
      <div class="p-8 text-center text-sm text-slate-500">Belum ada catatan biaya operasional.</div>
    {:else}
      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="bg-[#F6F4EF] text-[11px] font-mono text-slate-500 uppercase border-b border-[#DDD8CE]">
            <tr>
              <th class="text-left px-4 py-3">Tanggal & No. Bukti</th>
              <th class="text-left px-4 py-3">Kategori</th>
              <th class="text-left px-4 py-3">Keterangan</th>
              <th class="text-left px-4 py-3">Cabang</th>
              <th class="text-left px-4 py-3">Metode</th>
              <th class="text-right px-4 py-3">Nominal</th>
              <th class="text-right px-4 py-3">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[#EFECE6]">
            {#each expenses as ex}
              <tr class="hover:bg-[#F6F4EF]/50">
                <td class="px-4 py-3">
                  <div class="font-semibold text-[#0D1321]">{formatDate(ex.expense_date)}</div>
                  <div class="text-xs font-mono text-slate-500">{ex.expense_number}</div>
                </td>
                <td class="px-4 py-3 text-xs font-semibold text-slate-700">{EXPENSE_CATEGORIES[ex.category] || ex.category}</td>
                <td class="px-4 py-3 text-slate-700">
                  {ex.description}
                  {#if ex.reference_no}<div class="text-[11px] font-mono text-slate-400">Ref: {ex.reference_no}</div>{/if}
                </td>
                <td class="px-4 py-3 text-xs text-slate-600">{ex.branch_name}</td>
                <td class="px-4 py-3 text-xs font-mono uppercase font-semibold text-slate-600">{ex.payment_method}</td>
                <td class="px-4 py-3 text-right font-mono font-bold text-rose-700 tabular-nums">{formatIDR(ex.amount)}</td>
                <td class="px-4 py-3 text-right space-x-2">
                  <button type="button" onclick={() => openEdit(ex)} class="text-xs font-semibold text-[#FF4D1C] cursor-pointer">Edit</button>
                  <button type="button" onclick={() => remove(ex.id)} class="p-1 text-rose-600 hover:bg-rose-50 rounded cursor-pointer"><Trash2 class="w-4 h-4 inline" /></button>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
      <Pagination {meta} onChange={loadExpenses} />
    {/if}
  </div>
</div>

{#if showModal}
  <div class="fixed inset-0 z-50 bg-[#0D1321]/70 flex items-center justify-center p-4">
    <div class="bg-white rounded-2xl shadow-2xl w-full max-w-lg p-6 space-y-4">
      <div class="flex items-center justify-between border-b border-[#EFECE6] pb-3">
        <h2 class="text-lg font-bold text-[#0D1321]">{editingId ? 'Edit Biaya Operasional' : 'Catat Biaya Operasional'}</h2>
        <button type="button" onclick={() => (showModal = false)} class="p-1 rounded-lg hover:bg-slate-100 cursor-pointer"><X class="w-5 h-5" /></button>
      </div>

      <form onsubmit={submit} class="space-y-3.5">
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="e_cat">Kategori</label>
            <select id="e_cat" bind:value={form.category} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm">
              {#each Object.entries(EXPENSE_CATEGORIES) as [k, label]}<option value={k}>{label}</option>{/each}
            </select>
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="e_br">Cabang</label>
            <select id="e_br" bind:value={form.branch_id} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm">
              <option value={0}>Kantor Pusat</option>
              {#each branches as b}<option value={b.id}>{b.name}</option>{/each}
            </select>
          </div>
        </div>

        <div>
          <label class="block text-xs font-semibold text-slate-700 mb-1" for="e_desc">Deskripsi Pengeluaran</label>
          <input id="e_desc" type="text" required bind:value={form.description} placeholder="Mis. Solar truk fuso rute JKT-SBY" class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm" />
        </div>

        <div class="grid grid-cols-3 gap-3">
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="e_amt">Nominal (IDR)</label>
            <input id="e_amt" type="number" min="1" required bind:value={form.amount} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm font-mono font-bold" />
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="e_dt">Tanggal</label>
            <input id="e_dt" type="date" required bind:value={form.expense_date} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm font-mono" />
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="e_pm">Pembayaran</label>
            <select id="e_pm" bind:value={form.payment_method} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm">
              <option value="cash">Kas Tunai</option>
              <option value="transfer">Transfer Bank</option>
            </select>
          </div>
        </div>

        <input type="text" placeholder="No. Nota / Referensi (opsional)" bind:value={form.reference_no} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm" />

        {#if errMsg}<div class="text-xs text-rose-700 bg-rose-50 border border-rose-200 rounded-xl px-3 py-2">{errMsg}</div>{/if}

        <div class="flex justify-end gap-2 pt-2">
          <button type="button" onclick={() => (showModal = false)} class="px-4 py-2 rounded-xl border border-[#D4CFC4] text-sm font-semibold cursor-pointer">Batal</button>
          <button type="submit" class="px-5 py-2 rounded-xl bg-[#FF4D1C] hover:bg-[#E03D10] text-white text-sm font-semibold cursor-pointer">Simpan</button>
        </div>
      </form>
    </div>
  </div>
{/if}
