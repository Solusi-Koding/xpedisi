<script lang="ts">
  import { onMount } from 'svelte';
  import { Package, Truck, TrendingUp, Wallet, AlertCircle, ArrowRight, Plus } from '@lucide/svelte';
  import { api } from '../../lib/api';
  import { formatIDR, SHIPMENT_STATUS_MAP } from '../../lib/format';
  import { link } from '../../lib/router.svelte';
  import StatusBadge from '../../components/StatusBadge.svelte';
  import CashflowChart from '../../components/CashflowChart.svelte';

  let loading = $state(true);
  let data = $state<any>(null);

  onMount(async () => {
    try {
      data = await api.get('/api/admin/dashboard');
    } finally {
      loading = false;
    }
  });
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <div class="text-xs font-semibold uppercase tracking-wider text-[#FF4D1C]">Ringkasan Utama</div>
      <h1 class="text-2xl sm:text-3xl font-bold text-[#0D1321] mt-0.5">Ringkasan Operasional & Keuangan</h1>
    </div>
    <div class="flex items-center gap-2.5">
      <a
        href="/admin/finance"
        onclick={(e) => link(e, '/admin/finance')}
        class="px-4 py-2 rounded-xl border border-[#DDD8CE] bg-white hover:border-[#0D1321] text-sm font-semibold text-[#0D1321]"
      >
        Laporan Keuangan
      </a>
      <a
        href="/admin/orders"
        onclick={(e) => link(e, '/admin/orders')}
        class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-[#FF4D1C] hover:bg-[#E03D10] text-white text-sm font-semibold shadow-xs"
      >
        <Plus class="w-4 h-4" /> Buat Order Baru
      </a>
    </div>
  </div>

  {#if loading}
    <div class="bg-white rounded-2xl border border-[#DDD8CE] p-8 text-sm text-slate-500">Memuat ringkasan dashboard...</div>
  {:else if data}
    {@const kpi = data.kpi}
    <div class="grid sm:grid-cols-2 lg:grid-cols-4 gap-4">
      <div class="bg-[#0D1321] text-white rounded-2xl border border-slate-800 p-5">
        <div class="flex items-center justify-between">
          <span class="text-[11px] font-mono text-slate-400 uppercase">Omzet Bulan Ini</span>
          <TrendingUp class="w-4 h-4 text-emerald-400" />
        </div>
        <div class="text-2xl font-extrabold font-display mt-2 tabular-nums">{formatIDR(kpi.month_revenue)}</div>
        <div class="text-xs font-mono text-slate-400 mt-1.5">Kas masuk: <span class="text-emerald-400 font-semibold">{formatIDR(kpi.month_cash_in)}</span></div>
      </div>

      <div class="bg-white rounded-2xl border border-[#DDD8CE] p-5">
        <div class="flex items-center justify-between">
          <span class="text-[11px] font-mono text-slate-500 uppercase">Laba Bersih</span>
          <Wallet class="w-4 h-4 text-[#FF4D1C]" />
        </div>
        <div class="text-2xl font-extrabold font-display tabular-nums {kpi.month_net_profit >= 0 ? 'text-emerald-700' : 'text-rose-700'} mt-2">
          {formatIDR(kpi.month_net_profit)}
        </div>
        <div class="text-xs font-mono text-slate-500 mt-1.5">
          Margin {kpi.profit_margin}% &bull; Biaya {formatIDR(kpi.month_expenses)}
        </div>
      </div>

      <div class="bg-white rounded-2xl border border-[#DDD8CE] p-5">
        <div class="flex items-center justify-between">
          <span class="text-[11px] font-mono text-slate-500 uppercase">Piutang Berjalan</span>
          <AlertCircle class="w-4 h-4 text-amber-600" />
        </div>
        <div class="text-2xl font-extrabold font-display text-[#0D1321] tabular-nums mt-2">{formatIDR(kpi.total_receivables)}</div>
        <div class="text-xs font-mono text-rose-600 mt-1.5 font-semibold">
          Jatuh Tempo: {formatIDR(kpi.overdue_receivables)}
        </div>
      </div>

      <div class="bg-white rounded-2xl border border-[#DDD8CE] p-5">
        <div class="flex items-center justify-between">
          <span class="text-[11px] font-mono text-slate-500 uppercase">Paket Aktif</span>
          <Truck class="w-4 h-4 text-[#FF4D1C]" />
        </div>
        <div class="text-2xl font-extrabold font-display text-[#0D1321] tabular-nums mt-2">{kpi.active_shipments} Resi</div>
        <div class="text-xs font-mono text-slate-500 mt-1.5">
          Hari ini: {kpi.today_orders} &bull; Selesai: {kpi.delivered_month}
        </div>
      </div>
    </div>

    <!-- Chart + Breakdown -->
    <div class="grid lg:grid-cols-12 gap-6">
      <div class="lg:col-span-8 bg-white rounded-2xl border border-[#DDD8CE] p-6">
        <div class="flex items-center justify-between mb-4">
          <h2 class="font-bold text-[#0D1321]">Arus Kas Harian (Kas Masuk vs Biaya)</h2>
          <a href="/admin/finance" onclick={(e) => link(e, '/admin/finance')} class="text-xs font-mono font-semibold text-[#FF4D1C] hover:underline">
            Detail Laporan &rarr;
          </a>
        </div>
        <CashflowChart points={data.cashflow_timeline || []} />
      </div>

      <div class="lg:col-span-4 space-y-5">
        <div class="bg-white rounded-2xl border border-[#DDD8CE] p-5">
          <h2 class="font-bold text-[#0D1321] text-sm mb-3">Status Pengiriman</h2>
          <div class="space-y-2">
            {#each data.status_breakdown || [] as st}
              <div class="flex items-center justify-between text-xs py-1 border-b border-[#EFECE6] last:border-0">
                <span class="text-slate-600 font-medium">{SHIPMENT_STATUS_MAP[st.status]?.label || st.status}</span>
                <span class="font-mono font-bold text-[#0D1321] bg-[#F6F4EF] px-2.5 py-0.5 rounded">{st.total}</span>
              </div>
            {/each}
          </div>
        </div>

        <div class="bg-white rounded-2xl border border-[#DDD8CE] p-5">
          <h2 class="font-bold text-[#0D1321] text-sm mb-3">Omzet per Layanan</h2>
          <div class="space-y-2">
            {#each data.revenue_by_service || [] as item}
              <div class="flex items-center justify-between text-xs py-1 border-b border-[#EFECE6] last:border-0">
                <span class="text-slate-600 font-medium">{item.label} ({item.count})</span>
                <span class="font-mono font-bold text-[#0D1321] tabular-nums">{formatIDR(item.total)}</span>
              </div>
            {/each}
          </div>
        </div>
      </div>
    </div>

    <!-- Recent Shipments -->
    <div class="bg-white rounded-2xl border border-[#DDD8CE] overflow-hidden">
      <div class="px-5 py-4 border-b border-[#EFECE6] flex items-center justify-between">
        <h2 class="font-bold text-[#0D1321] flex items-center gap-2">
          <Package class="w-4 h-4 text-[#FF4D1C]" /> Order Pengiriman Terbaru
        </h2>
        <a href="/admin/orders" onclick={(e) => link(e, '/admin/orders')} class="text-xs font-mono font-semibold text-[#FF4D1C] hover:underline inline-flex items-center gap-1">
          SEMUA ORDER <ArrowRight class="w-3.5 h-3.5" />
        </a>
      </div>
      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="bg-[#F6F4EF] text-[11px] font-mono text-slate-500 uppercase border-b border-[#DDD8CE]">
            <tr>
              <th class="text-left px-4 py-3">Resi</th>
              <th class="text-left px-4 py-3">Rute & Layanan</th>
              <th class="text-left px-4 py-3">Status</th>
              <th class="text-right px-4 py-3">Total</th>
              <th class="text-left px-4 py-3">Bayar</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[#EFECE6]">
            {#each data.recent_shipments || [] as s}
              <tr class="hover:bg-[#F6F4EF]/60">
                <td class="px-4 py-3 font-mono font-bold text-[#0D1321]">{s.tracking_number}</td>
                <td class="px-4 py-3 text-xs text-slate-700 font-medium">{s.origin_branch_code} &rarr; {s.destination_branch_code} <span class="font-mono text-slate-500">({s.service_code})</span></td>
                <td class="px-4 py-3"><StatusBadge value={s.status} /></td>
                <td class="px-4 py-3 text-right font-mono font-bold text-[#0D1321] tabular-nums">{formatIDR(s.total_cost)}</td>
                <td class="px-4 py-3"><StatusBadge kind="payment" value={s.payment_status} /></td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </div>
  {/if}
</div>
