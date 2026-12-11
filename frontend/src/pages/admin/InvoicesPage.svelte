<script lang="ts">
  import { onMount } from 'svelte';
  import { Plus, Eye, Printer, CreditCard, Ban, Search, X } from '@lucide/svelte';
  import { api } from '../../lib/api';
  import { formatDate, formatIDR } from '../../lib/format';
  import StatusBadge from '../../components/StatusBadge.svelte';
  import Pagination, { type PageMeta } from '../../components/Pagination.svelte';
  import PdfPreviewModal from '../../components/PdfPreviewModal.svelte';

  let invoices = $state<any[]>([]);
  let meta = $state<PageMeta>({ page: 1, per_page: 15, total: 0, last_page: 1 });
  let customers = $state<any[]>([]);
  let statusFilter = $state('');
  let search = $state('');
  let loading = $state(true);

  let showCreate = $state(false);
  let unbilledShipments = $state<any[]>([]);
  let selectedShipmentIds = $state<number[]>([]);
  let createForm = $state({
    customer_id: 0,
    issue_date: new Date().toISOString().slice(0, 10),
    due_date: '',
    tax_amount: 0,
    discount_amount: 0,
    notes: '',
  });
  let createError = $state('');
  let saving = $state(false);

  let detail = $state<{ invoice: any; shipments: any[]; payments: any[] } | null>(null);
  let payForm = $state({ amount: 0, method: 'transfer', reference_no: '', payment_date: new Date().toISOString().slice(0, 10), notes: '' });
  let detailMsg = $state('');

  // Dedicated PDF Modal
  let pdfOpen = $state(false);
  let pdfUrl = $state('');
  let pdfTitle = $state('');

  async function loadInvoices(page = 1, perPage = meta.per_page) {
    loading = true;
    try {
      const params = new URLSearchParams({ page: String(page), per_page: String(perPage) });
      if (statusFilter) params.set('status', statusFilter);
      if (search.trim()) params.set('search', search.trim());
      const [invRes, custRes] = await Promise.all([
        api.get<{ invoices: any[]; meta: PageMeta }>(`/api/admin/invoices?${params.toString()}`),
        customers.length === 0 ? api.get<{ customers: any[] }>('/api/admin/customers?all=1') : Promise.resolve({ customers }),
      ]);
      invoices = invRes.invoices || [];
      meta = invRes.meta || meta;
      if (customers.length === 0) customers = custRes.customers || [];
    } finally {
      loading = false;
    }
  }

  onMount(() => loadInvoices(1));

  async function loadUnbilledForCustomer() {
    if (!createForm.customer_id) {
      unbilledShipments = [];
      selectedShipmentIds = [];
      return;
    }
    const res = await api.get<{ shipments: any[] }>(`/api/admin/shipments?all=1&unbilled=1&customer_id=${createForm.customer_id}`);
    unbilledShipments = res.shipments || [];
    selectedShipmentIds = unbilledShipments.map((s) => s.id);
    const cust = customers.find((c) => c.id === Number(createForm.customer_id));
    if (cust) {
      const d = new Date();
      d.setDate(d.getDate() + (cust.payment_terms_days || 14));
      createForm.due_date = d.toISOString().slice(0, 10);
    }
  }

  function openCreate() {
    createError = '';
    const corp = customers.find((c) => c.type === 'corporate') || customers[0];
    createForm.customer_id = corp?.id || 0;
    showCreate = true;
    loadUnbilledForCustomer();
  }

  const selectedSubtotal = $derived(
    unbilledShipments.filter((s) => selectedShipmentIds.includes(s.id)).reduce((acc, s) => acc + s.total_cost, 0)
  );
  const selectedTotal = $derived(
    Math.max(0, selectedSubtotal + Number(createForm.tax_amount || 0) - Number(createForm.discount_amount || 0))
  );

  function toggleShip(id: number) {
    if (selectedShipmentIds.includes(id)) selectedShipmentIds = selectedShipmentIds.filter((x) => x !== id);
    else selectedShipmentIds = [...selectedShipmentIds, id];
  }

  async function submitCreate(e: Event) {
    e.preventDefault();
    createError = '';
    saving = true;
    try {
      await api.post('/api/admin/invoices', {
        ...createForm,
        customer_id: Number(createForm.customer_id),
        shipment_ids: selectedShipmentIds,
        tax_amount: Number(createForm.tax_amount || 0),
        discount_amount: Number(createForm.discount_amount || 0),
      });
      showCreate = false;
      await loadInvoices(1);
    } catch (err: any) {
      createError = err?.message || 'Gagal membuat invoice.';
    } finally {
      saving = false;
    }
  }

  async function openDetail(id: number) {
    detailMsg = '';
    const res = await api.get<{ invoice: any; shipments: any[]; payments: any[] }>(`/api/admin/invoices/${id}`);
    detail = res;
    payForm = {
      amount: Math.max(0, res.invoice.total_amount - res.invoice.paid_amount),
      method: 'transfer',
      reference_no: '',
      payment_date: new Date().toISOString().slice(0, 10),
      notes: '',
    };
  }

  async function submitPayment(e: Event) {
    e.preventDefault();
    if (!detail) return;
    detailMsg = '';
    try {
      await api.post(`/api/admin/invoices/${detail.invoice.id}/payments`, {
        ...payForm,
        amount: Number(payForm.amount),
      });
      await openDetail(detail.invoice.id);
      detailMsg = 'Pembayaran invoice berhasil dicatat & status order tersinkron.';
      await loadInvoices(meta.page);
    } catch (err: any) {
      detailMsg = err?.message || 'Gagal mencatat pembayaran.';
    }
  }

  async function voidInvoice(id: number, num: string) {
    if (!confirm(`Batalkan (void) invoice ${num}?`)) return;
    try {
      await api.post(`/api/admin/invoices/${id}/void`);
      detail = null;
      await loadInvoices(meta.page);
    } catch (err: any) {
      alert(err?.message || 'Gagal void invoice.');
    }
  }

  function openInvoicePdf(inv: any) {
    pdfUrl = `/api/admin/invoices/${inv.id}/pdf`;
    pdfTitle = `Cetak Invoice ${inv.invoice_number}`;
    pdfOpen = true;
  }
</script>

<div class="space-y-5">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <div class="text-xs font-semibold uppercase tracking-wider text-[#FF4D1C]">Tagihan &amp; Piutang</div>
      <h1 class="text-2xl font-bold text-[#0D1321] mt-0.5">Invoice & Piutang Korporat</h1>
    </div>
    <button type="button" onclick={openCreate} class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-[#FF4D1C] hover:bg-[#E03D10] text-white text-sm font-semibold cursor-pointer">
      <Plus class="w-4 h-4" /> Buat Invoice
    </button>
  </div>

  <div class="bg-white rounded-2xl border border-[#DDD8CE] p-4 flex flex-wrap gap-3 items-center">
    <div class="relative flex-1 min-w-[200px] max-w-sm">
      <Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
      <input type="text" bind:value={search} onkeydown={(e) => e.key === 'Enter' && loadInvoices(1)} placeholder="Cari no. invoice atau pelanggan..." class="w-full pl-9 pr-3 py-2 rounded-xl border border-[#D4CFC4] text-sm" />
    </div>
    <select bind:value={statusFilter} onchange={() => loadInvoices(1)} class="rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm bg-white">
      <option value="">Semua Status</option>
      <option value="unpaid">Belum Lunas</option>
      <option value="partial">Dibayar Sebagian</option>
      <option value="overdue">Lewat Jatuh Tempo</option>
      <option value="paid">Lunas</option>
      <option value="void">Dibatalkan</option>
    </select>
    <button type="button" onclick={() => loadInvoices(1)} class="px-4 py-2 rounded-xl bg-[#0D1321] text-white text-sm font-semibold cursor-pointer">Filter</button>
  </div>

  <div class="bg-white rounded-2xl border border-[#DDD8CE] shadow-xs overflow-hidden">
    {#if loading}
      <div class="p-8 text-sm font-mono text-slate-500">Memuat daftar invoice...</div>
    {:else if invoices.length === 0}
      <div class="p-8 text-center text-sm text-slate-500">Belum ada invoice.</div>
    {:else}
      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="bg-[#F6F4EF] text-[11px] font-mono text-slate-500 uppercase border-b border-[#DDD8CE]">
            <tr>
              <th class="text-left px-4 py-3">No. Invoice</th>
              <th class="text-left px-4 py-3">Pelanggan</th>
              <th class="text-left px-4 py-3">Terbit / Tempo</th>
              <th class="text-right px-4 py-3">Total</th>
              <th class="text-right px-4 py-3">Terbayar</th>
              <th class="text-right px-4 py-3">Sisa Piutang</th>
              <th class="text-left px-4 py-3">Status</th>
              <th class="text-right px-4 py-3">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[#EFECE6]">
            {#each invoices as inv}
              {@const rem = Math.max(0, inv.total_amount - inv.paid_amount)}
              <tr class="hover:bg-[#F6F4EF]/50">
                <td class="px-4 py-3 font-mono font-bold text-[#0D1321]">
                  {inv.invoice_number}
                  <div class="text-[11px] font-sans font-normal text-slate-500">{inv.shipment_count} Resi</div>
                </td>
                <td class="px-4 py-3 font-semibold text-slate-800">{inv.customer_name}</td>
                <td class="px-4 py-3 text-xs font-mono text-slate-600">
                  <div>{formatDate(inv.issue_date)}</div>
                  <div>Tempo: {formatDate(inv.due_date)}</div>
                </td>
                <td class="px-4 py-3 text-right font-mono tabular-nums font-semibold">{formatIDR(inv.total_amount)}</td>
                <td class="px-4 py-3 text-right font-mono tabular-nums text-emerald-700 font-medium">{formatIDR(inv.paid_amount)}</td>
                <td class="px-4 py-3 text-right font-mono tabular-nums font-bold {rem > 0 ? 'text-rose-700' : 'text-slate-500'}">{formatIDR(rem)}</td>
                <td class="px-4 py-3"><StatusBadge kind="payment" value={inv.status} /></td>
                <td class="px-4 py-3 text-right space-x-1 whitespace-nowrap">
                  <button type="button" onclick={() => openInvoicePdf(inv)} class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-[#0D1321] text-white text-xs font-semibold cursor-pointer">
                    <Printer class="w-3.5 h-3.5 text-[#FF6B42]" /> PDF
                  </button>
                  <button type="button" onclick={() => openDetail(inv.id)} class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-[#F6F4EF] border border-[#D4CFC4] text-xs font-semibold cursor-pointer">
                    <Eye class="w-3.5 h-3.5" /> Detail
                  </button>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
      <Pagination {meta} onChange={loadInvoices} />
    {/if}
  </div>
</div>

<PdfPreviewModal open={pdfOpen} title={pdfTitle} url={pdfUrl} onClose={() => (pdfOpen = false)} />

<!-- Create Invoice Modal -->
{#if showCreate}
  <div class="fixed inset-0 z-50 bg-[#0D1321]/70 flex items-center justify-center p-4 overflow-y-auto">
    <div class="bg-white rounded-2xl shadow-2xl w-full max-w-3xl max-h-[90vh] overflow-y-auto p-6 space-y-5">
      <div class="flex items-center justify-between border-b border-[#EFECE6] pb-3">
        <h2 class="text-lg font-bold text-[#0D1321]">Terbitkan Invoice Baru</h2>
        <button type="button" onclick={() => (showCreate = false)} class="p-1.5 rounded-lg hover:bg-slate-100 cursor-pointer"><X class="w-5 h-5" /></button>
      </div>

      <form onsubmit={submitCreate} class="space-y-4">
        <div class="grid sm:grid-cols-3 gap-3">
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="i_cust">Pelanggan</label>
            <select id="i_cust" bind:value={createForm.customer_id} onchange={loadUnbilledForCustomer} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm">
              {#each customers as c}<option value={c.id}>{c.name}</option>{/each}
            </select>
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="i_iss">Tanggal Terbit</label>
            <input id="i_iss" type="date" bind:value={createForm.issue_date} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm font-mono" />
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="i_due">Jatuh Tempo</label>
            <input id="i_due" type="date" bind:value={createForm.due_date} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm font-mono" />
          </div>
        </div>

        <div>
          <div class="text-xs font-semibold text-slate-700 mb-1.5">Order Belum Ditagih (Metode Invoice)</div>
          {#if unbilledShipments.length === 0}
            <div class="rounded-xl bg-[#F6F4EF] border border-[#DDD8CE] p-4 text-xs text-slate-500">
              Tidak ada order metode Invoice yang belum ditagih untuk pelanggan ini.
            </div>
          {:else}
            <div class="border border-[#DDD8CE] rounded-xl divide-y divide-[#EFECE6] max-h-52 overflow-y-auto">
              {#each unbilledShipments as s}
                <label class="flex items-center justify-between px-3.5 py-2.5 text-xs hover:bg-[#F6F4EF] cursor-pointer">
                  <div class="flex items-center gap-2.5">
                    <input type="checkbox" checked={selectedShipmentIds.includes(s.id)} onchange={() => toggleShip(s.id)} class="rounded border-slate-300 text-[#FF4D1C]" />
                    <span class="font-mono font-bold text-[#0D1321]">{s.tracking_number}</span>
                    <span class="text-slate-600">{s.origin_branch_code} &rarr; {s.destination_branch_code} ({s.item_description})</span>
                  </div>
                  <span class="font-mono font-bold text-[#0D1321]">{formatIDR(s.total_cost)}</span>
                </label>
              {/each}
            </div>
          {/if}
        </div>

        <div class="grid sm:grid-cols-3 gap-3">
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="i_tax">Pajak / PPN (IDR)</label>
            <input id="i_tax" type="number" min="0" bind:value={createForm.tax_amount} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm font-mono" />
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="i_disc">Diskon (IDR)</label>
            <input id="i_disc" type="number" min="0" bind:value={createForm.discount_amount} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm font-mono" />
          </div>
          <div class="bg-[#0D1321] text-white rounded-xl px-4 py-2 flex flex-col justify-center">
            <span class="text-[11px] font-mono text-slate-400">TOTAL INVOICE</span>
            <span class="text-base font-extrabold font-mono text-[#FF6B42]">{formatIDR(selectedTotal)}</span>
          </div>
        </div>

        <input type="text" placeholder="Catatan invoice (opsional)" bind:value={createForm.notes} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm" />

        {#if createError}
          <div class="rounded-xl bg-rose-50 border border-rose-200 px-4 py-2 text-sm text-rose-700">{createError}</div>
        {/if}

        <div class="flex justify-end gap-2 pt-2 border-t border-[#EFECE6]">
          <button type="button" onclick={() => (showCreate = false)} class="px-4 py-2 rounded-xl border border-[#D4CFC4] text-sm font-semibold cursor-pointer">Batal</button>
          <button type="submit" disabled={saving || selectedShipmentIds.length === 0} class="px-6 py-2 rounded-xl bg-[#FF4D1C] hover:bg-[#E03D10] disabled:opacity-50 text-white text-sm font-semibold cursor-pointer">
            {saving ? 'Menyimpan...' : 'Terbitkan Invoice'}
          </button>
        </div>
      </form>
    </div>
  </div>
{/if}

<!-- Detail Modal -->
{#if detail}
  {@const inv = detail.invoice}
  {@const rem = Math.max(0, inv.total_amount - inv.paid_amount)}
  <div class="fixed inset-0 z-50 bg-[#0D1321]/70 flex items-center justify-center p-4 overflow-y-auto">
    <div class="bg-white rounded-2xl shadow-2xl w-full max-w-4xl max-h-[92vh] overflow-y-auto p-6 space-y-5">
      <div class="flex items-center justify-between border-b border-[#EFECE6] pb-3">
        <div>
          <span class="text-xs font-mono text-slate-500">DETAIL TAGIHAN INVOICE</span>
          <h2 class="text-lg font-extrabold font-mono text-[#0D1321]">{inv.invoice_number}</h2>
        </div>
        <div class="flex items-center gap-2">
          <button type="button" onclick={() => openInvoicePdf(inv)} class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-[#0D1321] text-white text-xs font-semibold cursor-pointer">
            <Printer class="w-4 h-4 text-[#FF6B42]" /> Cetak Invoice (PDF)
          </button>
          {#if inv.paid_amount === 0 && inv.status !== 'void'}
            <button type="button" onclick={() => voidInvoice(inv.id, inv.invoice_number)} class="inline-flex items-center gap-1 px-3 py-2 rounded-xl bg-rose-50 text-rose-700 text-xs font-semibold cursor-pointer">
              <Ban class="w-3.5 h-3.5" /> Batalkan
            </button>
          {/if}
          <button type="button" onclick={() => (detail = null)} class="p-1.5 rounded-lg hover:bg-slate-100 cursor-pointer"><X class="w-5 h-5" /></button>
        </div>
      </div>

      <div class="grid sm:grid-cols-3 gap-4 bg-[#F6F4EF] border border-[#DDD8CE] rounded-xl p-4 text-xs">
        <div>
          <div class="font-mono text-slate-500">PELANGGAN</div>
          <div class="font-bold text-sm text-[#0D1321] mt-0.5">{inv.customer_name}</div>
          <div>{inv.customer_city} &bull; {inv.customer_phone}</div>
        </div>
        <div>
          <div class="font-mono text-slate-500">PERIODE TAGIHAN</div>
          <div class="font-mono mt-0.5">Terbit: <strong>{formatDate(inv.issue_date)}</strong></div>
          <div class="font-mono">Tempo: <strong>{formatDate(inv.due_date)}</strong></div>
        </div>
        <div class="font-mono space-y-0.5">
          <div class="flex justify-between"><span>Total:</span><strong>{formatIDR(inv.total_amount)}</strong></div>
          <div class="flex justify-between text-emerald-700"><span>Terbayar:</span><strong>{formatIDR(inv.paid_amount)}</strong></div>
          <div class="flex justify-between text-rose-700"><span>Sisa:</span><strong>{formatIDR(rem)}</strong></div>
        </div>
      </div>

      <table class="w-full text-xs border border-[#DDD8CE] rounded-xl overflow-hidden">
        <thead class="bg-[#F6F4EF] border-b border-[#DDD8CE] font-mono">
          <tr>
            <th class="text-left px-3 py-2">No. Resi</th>
            <th class="text-left px-3 py-2">Rute & Layanan</th>
            <th class="text-left px-3 py-2">Barang</th>
            <th class="text-right px-3 py-2">Berat</th>
            <th class="text-right px-3 py-2">Total</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[#EFECE6]">
          {#each detail.shipments as s}
            <tr>
              <td class="px-3 py-2 font-mono font-bold">{s.tracking_number}</td>
              <td class="px-3 py-2">{s.origin_branch_code} &rarr; {s.destination_branch_code} ({s.service_code})</td>
              <td class="px-3 py-2">{s.item_description}</td>
              <td class="px-3 py-2 text-right font-mono">{s.chargeable_weight_kg} kg</td>
              <td class="px-3 py-2 text-right font-mono font-semibold">{formatIDR(s.total_cost)}</td>
            </tr>
          {/each}
        </tbody>
      </table>

      {#if detailMsg}
        <div class="rounded-xl bg-emerald-50 border border-emerald-200 px-4 py-2.5 text-sm text-emerald-800">{detailMsg}</div>
      {/if}

      {#if rem > 0 && inv.status !== 'void'}
        <form onsubmit={submitPayment} class="bg-[#F6F4EF] border border-[#DDD8CE] rounded-xl p-4 space-y-3">
          <h3 class="text-sm font-bold text-[#0D1321] flex items-center gap-1.5">
            <CreditCard class="w-4 h-4 text-emerald-600" /> Catat Pembayaran / Pelunasan Invoice
          </h3>
          <div class="grid sm:grid-cols-4 gap-3">
            <input type="number" min="1" max={rem} required bind:value={payForm.amount} class="rounded-lg border border-[#D4CFC4] px-3 py-2 text-xs bg-white font-mono" />
            <select bind:value={payForm.method} class="rounded-lg border border-[#D4CFC4] px-3 py-2 text-xs bg-white">
              <option value="transfer">Transfer Bank</option>
              <option value="cash">Tunai</option>
              <option value="giro">Giro</option>
              <option value="qris">QRIS</option>
            </select>
            <input type="date" bind:value={payForm.payment_date} class="rounded-lg border border-[#D4CFC4] px-3 py-2 text-xs bg-white font-mono" />
            <input type="text" placeholder="No. Referensi Bank" bind:value={payForm.reference_no} class="rounded-lg border border-[#D4CFC4] px-3 py-2 text-xs bg-white" />
          </div>
          <button type="submit" class="px-5 py-2 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-semibold cursor-pointer">
            Simpan Pembayaran
          </button>
        </form>
      {/if}
    </div>
  </div>
{/if}
