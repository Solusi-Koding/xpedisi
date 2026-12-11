<script lang="ts">
  import { onMount } from 'svelte';
  import { Download, TrendingUp, Wallet, ArrowDownUp, AlertTriangle, Printer } from '@lucide/svelte';
  import { api, type Branch } from '../../lib/api';
  import { formatDate, formatIDR, formatWeight, PAYMENT_METHOD_LABELS } from '../../lib/format';
  import StatusBadge from '../../components/StatusBadge.svelte';
  import CashflowChart from '../../components/CashflowChart.svelte';
  import Pagination, { type PageMeta } from '../../components/Pagination.svelte';
  import PdfPreviewModal from '../../components/PdfPreviewModal.svelte';

  const today = new Date().toISOString().slice(0, 10);
  const monthStart = `${today.slice(0, 7)}-01`;

  let fromDate = $state(monthStart);
  let toDate = $state(today);
  let branchId = $state(0);
  let branches = $state<Branch[]>([]);
  let report = $state<any>(null);
  let payments = $state<any[]>([]);
  let payMeta = $state<PageMeta>({ page: 1, per_page: 15, total: 0, last_page: 1 });
  let activeTab = $state<'pnl' | 'cashflow' | 'ar' | 'ledger'>('pnl');
  let loading = $state(true);
  let pdfOpen = $state(false);

  async function loadReport(payPage = 1, payPerPage = payMeta.per_page) {
    loading = true;
    try {
      const params = new URLSearchParams({ from_date: fromDate, to_date: toDate });
      if (branchId > 0) params.set('branch_id', String(branchId));
      const payParams = new URLSearchParams({
        page: String(payPage),
        per_page: String(payPerPage),
        from_date: fromDate,
        to_date: toDate,
      });

      const [repRes, payRes, brRes] = await Promise.all([
        api.get<{ report: any }>(`/api/admin/finance/report?${params.toString()}`),
        api.get<{ payments: any[]; meta: PageMeta }>(`/api/admin/payments?${payParams.toString()}`),
        branches.length === 0 ? api.get<{ branches: Branch[] }>('/api/admin/branches') : Promise.resolve({ branches }),
      ]);
      report = repRes.report;
      payments = payRes.payments || [];
      payMeta = payRes.meta || payMeta;
      if (branches.length === 0) branches = brRes.branches || [];
    } finally {
      loading = false;
    }
  }

  onMount(() => loadReport(1));

  const pdfUrl = $derived.by(() => {
    const params = new URLSearchParams({ from_date: fromDate, to_date: toDate });
    if (branchId > 0) params.set('branch_id', String(branchId));
    return `/api/admin/finance/pdf?${params.toString()}`;
  });

  function downloadCSV() {
    const params = new URLSearchParams({ from_date: fromDate, to_date: toDate });
    if (branchId > 0) params.set('branch_id', String(branchId));
    window.location.href = `/api/admin/finance/export?${params.toString()}`;
  }
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-4 no-print">
    <div>
      <div class="text-xs font-semibold uppercase tracking-wider text-[#FF4D1C]">Laporan &amp; Pembukuan</div>
      <h1 class="text-2xl sm:text-3xl font-bold text-[#0D1321] mt-0.5">Laporan Keuangan Utama</h1>
    </div>
    <div class="flex items-center gap-2">
      <button type="button" onclick={() => (pdfOpen = true)} class="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-xl bg-[#FF4D1C] hover:bg-[#E03D10] text-white text-sm font-semibold cursor-pointer">
        <Printer class="w-4 h-4" /> Cetak Laporan PDF
      </button>
      <button type="button" onclick={downloadCSV} class="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-xl bg-[#0D1321] hover:bg-slate-800 text-white text-sm font-semibold cursor-pointer">
        <Download class="w-4 h-4 text-[#FF6B42]" /> Export CSV
      </button>
    </div>
  </div>

  <!-- Filter Bar -->
  <div class="bg-white rounded-2xl border border-[#DDD8CE] p-4 flex flex-wrap gap-3 items-end no-print">
    <div>
      <label class="block text-[11px] font-mono font-semibold text-slate-500 mb-1" for="f_from">DARI TANGGAL</label>
      <input id="f_from" type="date" bind:value={fromDate} class="rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm font-mono" />
    </div>
    <div>
      <label class="block text-[11px] font-mono font-semibold text-slate-500 mb-1" for="f_to">SAMPAI TANGGAL</label>
      <input id="f_to" type="date" bind:value={toDate} class="rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm font-mono" />
    </div>
    <div>
      <label class="block text-[11px] font-mono font-semibold text-slate-500 mb-1" for="f_br">CABANG ASAL</label>
      <select id="f_br" bind:value={branchId} class="rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm bg-white">
        <option value={0}>Semua Cabang</option>
        {#each branches as b}<option value={b.id}>{b.name}</option>{/each}
      </select>
    </div>
    <button type="button" onclick={() => loadReport(1)} class="px-5 py-2.5 rounded-xl bg-[#FF4D1C] hover:bg-[#E03D10] text-white text-sm font-semibold cursor-pointer">
      Terapkan Periode
    </button>
  </div>

  {#if loading}
    <div class="bg-white rounded-2xl border border-[#DDD8CE] p-8 text-sm font-mono text-slate-500">Menghitung laporan keuangan...</div>
  {:else if report}
    <!-- Top Summary Cards -->
    <div class="grid sm:grid-cols-2 lg:grid-cols-4 gap-4">
      <div class="bg-[#0D1321] text-white rounded-2xl border border-slate-800 p-5">
        <div class="flex justify-between items-center text-[11px] font-mono text-slate-400 uppercase">
          <span>Omzet Pendapatan</span>
          <TrendingUp class="w-4 h-4 text-emerald-400" />
        </div>
        <div class="text-2xl font-extrabold font-display mt-2 tabular-nums">{formatIDR(report.total_revenue)}</div>
        <div class="text-xs font-mono text-slate-400 mt-1">{report.total_orders} Order &bull; {formatWeight(report.total_weight_kg)}</div>
      </div>

      <div class="bg-white rounded-2xl border border-[#DDD8CE] p-5">
        <div class="flex justify-between items-center text-[11px] font-mono text-slate-500 uppercase">
          <span>Laba / Rugi Bersih</span>
          <Wallet class="w-4 h-4 text-[#FF4D1C]" />
        </div>
        <div class="text-2xl font-extrabold font-display tabular-nums mt-2 {report.net_profit >= 0 ? 'text-emerald-700' : 'text-rose-700'}">
          {formatIDR(report.net_profit)}
        </div>
        <div class="text-xs font-mono text-slate-500 mt-1">Margin: {report.profit_margin_percent}% &bull; Biaya: {formatIDR(report.total_expenses)}</div>
      </div>

      <div class="bg-white rounded-2xl border border-[#DDD8CE] p-5">
        <div class="flex justify-between items-center text-[11px] font-mono text-slate-500 uppercase">
          <span>Arus Kas Bersih</span>
          <ArrowDownUp class="w-4 h-4 text-sky-600" />
        </div>
        <div class="text-2xl font-extrabold font-display tabular-nums mt-2 {report.net_cash_flow >= 0 ? 'text-sky-700' : 'text-rose-700'}">
          {formatIDR(report.net_cash_flow)}
        </div>
        <div class="text-xs font-mono text-slate-500 mt-1">Kas Masuk: {formatIDR(report.total_cash_in)}</div>
      </div>

      <div class="bg-white rounded-2xl border border-[#DDD8CE] p-5">
        <div class="flex justify-between items-center text-[11px] font-mono text-slate-500 uppercase">
          <span>Total Piutang</span>
          <AlertTriangle class="w-4 h-4 text-amber-600" />
        </div>
        <div class="text-2xl font-extrabold font-display text-[#0D1321] tabular-nums mt-2">{formatIDR(report.total_receivables)}</div>
        <div class="text-xs font-mono text-rose-600 font-semibold mt-1">Jatuh tempo: {formatIDR(report.overdue_receivables)}</div>
      </div>
    </div>

    <!-- Tabs -->
    <div class="flex flex-wrap gap-2 border-b border-[#DDD8CE] pb-3 no-print">
      <button type="button" onclick={() => (activeTab = 'pnl')} class="px-4 py-2 rounded-xl text-sm font-semibold cursor-pointer {activeTab === 'pnl' ? 'bg-[#0D1321] text-white' : 'bg-white text-slate-600 border border-[#DDD8CE]'}">
        Laporan Laba Rugi
      </button>
      <button type="button" onclick={() => (activeTab = 'cashflow')} class="px-4 py-2 rounded-xl text-sm font-semibold cursor-pointer {activeTab === 'cashflow' ? 'bg-[#0D1321] text-white' : 'bg-white text-slate-600 border border-[#DDD8CE]'}">
        Laporan Arus Kas
      </button>
      <button type="button" onclick={() => (activeTab = 'ar')} class="px-4 py-2 rounded-xl text-sm font-semibold cursor-pointer {activeTab === 'ar' ? 'bg-[#0D1321] text-white' : 'bg-white text-slate-600 border border-[#DDD8CE]'}">
        Daftar Piutang ({report.receivables.length})
      </button>
      <button type="button" onclick={() => (activeTab = 'ledger')} class="px-4 py-2 rounded-xl text-sm font-semibold cursor-pointer {activeTab === 'ledger' ? 'bg-[#0D1321] text-white' : 'bg-white text-slate-600 border border-[#DDD8CE]'}">
        Buku Kas Masuk ({payments.length})
      </button>
    </div>

    {#if activeTab === 'pnl'}
      <div class="grid lg:grid-cols-2 gap-6">
        <div class="bg-white rounded-2xl border border-[#DDD8CE] p-6 space-y-5">
          <h2 class="font-bold text-[#0D1321]">Rincian Pendapatan (Omzet Order)</h2>
          <div>
            <div class="text-[11px] font-mono font-semibold uppercase text-slate-500 mb-2">Per Jenis Layanan</div>
            <div class="space-y-2">
              {#each report.revenue_by_service as item}
                <div class="flex justify-between text-sm py-1.5 border-b border-[#EFECE6]">
                  <span>{item.label} <span class="text-xs font-mono text-slate-400">({item.count} order)</span></span>
                  <strong class="font-mono text-[#0D1321] tabular-nums">{formatIDR(item.total)}</strong>
                </div>
              {/each}
            </div>
          </div>

          <div>
            <div class="text-[11px] font-mono font-semibold uppercase text-slate-500 mb-2">Per Cabang Asal</div>
            <div class="space-y-2">
              {#each report.revenue_by_branch as item}
                <div class="flex justify-between text-sm py-1.5 border-b border-[#EFECE6]">
                  <span>{item.label} <span class="text-xs font-mono text-slate-400">({item.count} order)</span></span>
                  <strong class="font-mono text-[#0D1321] tabular-nums">{formatIDR(item.total)}</strong>
                </div>
              {/each}
            </div>
          </div>
        </div>

        <div class="bg-white rounded-2xl border border-[#DDD8CE] p-6 space-y-5">
          <h2 class="font-bold text-[#0D1321]">Rincian Biaya Operasional & Laba</h2>
          <div class="space-y-2">
            {#if report.expenses_by_category.length === 0}
              <div class="text-sm text-slate-500">Belum ada biaya operasional pada periode ini.</div>
            {:else}
              {#each report.expenses_by_category as item}
                <div class="flex justify-between text-sm py-1.5 border-b border-[#EFECE6]">
                  <span>{item.label} <span class="text-xs font-mono text-slate-400">({item.count}x)</span></span>
                  <strong class="font-mono text-[#B82D08] tabular-nums">-{formatIDR(item.total)}</strong>
                </div>
              {/each}
            {/if}
          </div>

          <div class="bg-[#0D1321] text-white rounded-xl p-4 space-y-2 text-sm font-mono">
            <div class="flex justify-between text-slate-300">
              <span>Total Pendapatan</span>
              <span>{formatIDR(report.total_revenue)}</span>
            </div>
            <div class="flex justify-between text-[#FF6B42]">
              <span>Total Biaya Operasional</span>
              <span>-{formatIDR(report.total_expenses)}</span>
            </div>
            <div class="flex justify-between font-bold text-base pt-2 border-t border-slate-700">
              <span>Laba / Rugi Bersih</span>
              <span class={report.net_profit >= 0 ? 'text-emerald-400' : 'text-rose-400'}>{formatIDR(report.net_profit)}</span>
            </div>
          </div>
        </div>
      </div>
    {:else if activeTab === 'cashflow'}
      <div class="grid lg:grid-cols-3 gap-6">
        <div class="bg-white rounded-2xl border border-[#DDD8CE] p-6 space-y-4">
          <h2 class="font-bold text-[#0D1321]">Kas Masuk per Metode</h2>
          <div class="space-y-2">
            {#each report.cash_in_by_method as item}
              <div class="flex justify-between text-sm py-1.5 border-b border-[#EFECE6]">
                <span>{PAYMENT_METHOD_LABELS[item.key] || item.label} ({item.count})</span>
                <strong class="font-mono text-emerald-700 tabular-nums">{formatIDR(item.total)}</strong>
              </div>
            {/each}
          </div>
          <div class="pt-2 border-t border-[#DDD8CE] flex justify-between font-bold text-sm font-mono">
            <span>Total Kas Masuk</span>
            <span class="text-emerald-700">{formatIDR(report.total_cash_in)}</span>
          </div>
        </div>

        <div class="lg:col-span-2 bg-white rounded-2xl border border-[#DDD8CE] p-6 space-y-5">
          <h2 class="font-bold text-[#0D1321]">Grafik & Tabel Arus Kas Harian</h2>
          <CashflowChart points={report.cashflow_timeline || []} />
        </div>
      </div>
    {:else if activeTab === 'ar'}
      <div class="bg-white rounded-2xl border border-[#DDD8CE] overflow-hidden">
        <div class="overflow-x-auto">
          <table class="w-full text-sm">
            <thead class="bg-[#F6F4EF] text-[11px] font-mono text-slate-500 uppercase border-b border-[#DDD8CE]">
              <tr>
                <th class="text-left px-4 py-3">Dokumen</th>
                <th class="text-left px-4 py-3">Tipe</th>
                <th class="text-left px-4 py-3">Pelanggan / Pihak</th>
                <th class="text-left px-4 py-3">Jatuh Tempo</th>
                <th class="text-right px-4 py-3">Total</th>
                <th class="text-right px-4 py-3">Sisa Piutang</th>
                <th class="text-left px-4 py-3">Status</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-[#EFECE6]">
              {#each report.receivables as ar}
                <tr>
                  <td class="px-4 py-3 font-mono font-bold text-[#0D1321]">{ar.document_number}</td>
                  <td class="px-4 py-3 text-xs font-mono uppercase font-semibold text-slate-500">{ar.type}</td>
                  <td class="px-4 py-3 font-semibold text-slate-800">{ar.party_name}</td>
                  <td class="px-4 py-3 text-xs font-mono {ar.is_overdue ? 'text-rose-700 font-bold' : 'text-slate-600'}">
                    {formatDate(ar.due_date)} {ar.is_overdue ? '(Lewat Tempo)' : ''}
                  </td>
                  <td class="px-4 py-3 text-right font-mono tabular-nums">{formatIDR(ar.total_amount)}</td>
                  <td class="px-4 py-3 text-right font-mono font-bold text-rose-700 tabular-nums">{formatIDR(ar.remaining_amount)}</td>
                  <td class="px-4 py-3"><StatusBadge kind="payment" value={ar.is_overdue ? 'overdue' : ar.status} /></td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      </div>
    {:else}
      <div class="bg-white rounded-2xl border border-[#DDD8CE] overflow-hidden">
        <div class="overflow-x-auto">
          <table class="w-full text-sm">
            <thead class="bg-[#F6F4EF] text-[11px] font-mono text-slate-500 uppercase border-b border-[#DDD8CE]">
              <tr>
                <th class="text-left px-4 py-3">Tanggal & No. Bayar</th>
                <th class="text-left px-4 py-3">Sumber</th>
                <th class="text-left px-4 py-3">Metode & Ref</th>
                <th class="text-right px-4 py-3">Nominal</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-[#EFECE6]">
              {#each payments as p}
                <tr>
                  <td class="px-4 py-3">
                    <div class="font-semibold">{formatDate(p.payment_date)}</div>
                    <div class="text-xs font-mono text-slate-500">{p.payment_number}</div>
                  </td>
                  <td class="px-4 py-3 text-xs">
                    {#if p.invoice_number}
                      <span class="font-mono font-bold text-indigo-700">{p.invoice_number}</span>
                    {:else if p.tracking_number}
                      <span class="font-mono font-bold text-[#0D1321]">{p.tracking_number}</span>
                    {/if}
                    <div class="text-slate-500">{p.customer_name || p.notes}</div>
                  </td>
                  <td class="px-4 py-3 text-xs">
                    <span class="font-semibold">{PAYMENT_METHOD_LABELS[p.method] || p.method}</span>
                    {#if p.reference_no}<div class="font-mono text-slate-400">{p.reference_no}</div>{/if}
                  </td>
                  <td class="px-4 py-3 text-right font-mono font-bold text-emerald-700 tabular-nums">{formatIDR(p.amount)}</td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
        <Pagination meta={payMeta} onChange={(p, pp) => loadReport(p, pp)} />
      </div>
    {/if}
  {/if}
</div>

<PdfPreviewModal open={pdfOpen} title="Laporan Keuangan Ekspedisi ({fromDate} s/d {toDate})" url={pdfUrl} onClose={() => (pdfOpen = false)} />
