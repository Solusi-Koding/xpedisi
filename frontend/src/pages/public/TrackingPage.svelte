<script lang="ts">
  import { onMount } from 'svelte';
  import {
    Search,
    Package,
    MapPin,
    CheckCircle2,
    Truck,
    UserCheck,
    ArrowRight,
    Copy,
    Check,
    Printer,
    Share2,
    X,
  } from '@lucide/svelte';
  import { api } from '../../lib/api';
  import { formatDateTime, formatWeight, PAYMENT_METHOD_LABELS, SHIPMENT_STATUS_MAP } from '../../lib/format';
  import { navigate } from '../../lib/router.svelte';
  import StatusBadge from '../../components/StatusBadge.svelte';
  import BarcodeSvg from '../../components/BarcodeSvg.svelte';
  import QrCodeSvg from '../../components/QrCodeSvg.svelte';
  import PdfPreviewModal from '../../components/PdfPreviewModal.svelte';
  import courierPhoto from '../../assets/photos/courier.jpg';

  let { initialResi = '' }: { initialResi?: string } = $props();

  let resiInput = $state('');
  let searchEl = $state<HTMLInputElement | null>(null);
  let loading = $state(false);
  let errorMsg = $state('');
  let result = $state<{ shipment: any; timeline: any[] } | null>(null);
  let copiedResi = $state(false);
  let copiedLink = $state(false);
  let pdfOpen = $state(false);

  const pdfUrl = $derived(
    result?.shipment?.tracking_number
      ? `/api/public/tracking/${encodeURIComponent(result.shipment.tracking_number)}/pdf`
      : ''
  );

  const todayTag = (() => {
    const d = new Date();
    return `${d.getFullYear()}${String(d.getMonth() + 1).padStart(2, '0')}${String(d.getDate()).padStart(2, '0')}`;
  })();

  let sampleResis = $state<string[]>([]);

  const steps = [
    { key: 'booked', label: 'Order Diterima' },
    { key: 'picked_up', label: 'Siap Dikirim' },
    { key: 'in_transit', label: 'Dalam Perjalanan' },
    { key: 'at_destination_hub', label: 'Tiba di Kota Tujuan' },
    { key: 'out_for_delivery', label: 'Diantar Kurir' },
    { key: 'delivered', label: 'Sudah Diterima' },
  ];

  async function lookup(resi: string) {
    const cleaned = resi.trim().toUpperCase();
    if (!cleaned) return;
    loading = true;
    errorMsg = '';
    result = null;
    pdfOpen = false;
    try {
      result = await api.get(`/api/public/tracking/${encodeURIComponent(cleaned)}`);
    } catch (err: any) {
      errorMsg = err?.message || 'Nomor resi tidak ditemukan.';
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    if (initialResi) {
      resiInput = initialResi;
      lookup(initialResi);
    }
  });

  onMount(() => {
    api
      .get<{ sample_codes?: { code: string; status: string }[] }>('/api/public/profile')
      .then((prof) => {
        if (prof.sample_codes && prof.sample_codes.length > 0) {
          sampleResis = prof.sample_codes.map((s) => s.code);
        }
      })
      .catch(() => {
        // ignore
      });

    function onKey(e: KeyboardEvent) {
      if (e.key === '/' && document.activeElement?.tagName !== 'INPUT' && document.activeElement?.tagName !== 'TEXTAREA') {
        e.preventDefault();
        searchEl?.focus();
      }
    }
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  });

  function handleSubmit(e: Event) {
    e.preventDefault();
    const cleaned = resiInput.trim().toUpperCase();
    if (!cleaned) return;
    navigate(`/tracking/${encodeURIComponent(cleaned)}`);
    lookup(cleaned);
  }

  function trySample(code: string) {
    resiInput = code;
    navigate(`/tracking/${encodeURIComponent(code)}`);
    lookup(code);
  }

  async function copyResi(code: string) {
    try {
      await navigator.clipboard.writeText(code);
      copiedResi = true;
      setTimeout(() => (copiedResi = false), 2000);
    } catch {
      // ignore
    }
  }

  async function copyShareLink(code: string) {
    try {
      await navigator.clipboard.writeText(`${window.location.origin}/tracking/${encodeURIComponent(code)}`);
      copiedLink = true;
      setTimeout(() => (copiedLink = false), 2000);
    } catch {
      // ignore
    }
  }
</script>

<!-- Dark Corporate Sub-Hero with Subtle Photo & Route Telemetry Motif -->
<div class="relative overflow-hidden bg-[#0A1628] text-white border-b border-white/10 no-print">
  <img
    src={courierPhoto}
    alt=""
    aria-hidden="true"
    class="absolute inset-0 w-full h-full object-cover object-center opacity-28 scale-[1.02]"
  />
  <div class="absolute inset-0 bg-gradient-to-r from-[#0A1628]/95 via-[#0A1628]/85 to-[#0A1628]/65"></div>
  <div class="absolute inset-0 bg-gradient-to-t from-[#0A1628] via-transparent to-[#0A1628]/50"></div>
  <div class="absolute inset-0 bg-dark-grid opacity-70 pointer-events-none"></div>

  <!-- Subtle Route Radar / Checkpoint Motif -->
  <svg
    viewBox="0 0 360 160"
    aria-hidden="true"
    class="hidden lg:block absolute right-10 top-1/2 -translate-y-1/2 w-80 h-auto pointer-events-none select-none opacity-25"
  >
    <path
      d="M 24 118 Q 105 35, 185 82 T 336 42"
      fill="none"
      stroke="#FF8C6B"
      stroke-width="1.5"
      stroke-dasharray="5 6"
    />
    <circle cx="24" cy="118" r="5" fill="#FF4D1C" />
    <circle cx="185" cy="82" r="4" fill="#FFFFFF" />
    <circle cx="336" cy="42" r="14" fill="none" stroke="#FF4D1C" stroke-width="1" />
    <circle cx="336" cy="42" r="5" fill="#FF4D1C" />
  </svg>

  <div class="relative z-10 max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 pt-10 pb-16 sm:pt-12 sm:pb-20">
    <div class="space-y-2.5 max-w-2xl">
      <span class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-white/10 backdrop-blur-sm border border-white/15 font-mono text-[11px] uppercase tracking-[0.12em] font-semibold text-[#FF8C6B]">
        Pelacakan Paket Real-Time
      </span>
      <h1 class="text-3xl sm:text-4xl font-bold text-white tracking-[-0.03em]">
        Lacak Status &amp; Posisi Pengiriman
      </h1>
      <p class="text-sm text-slate-200/90">
        Masukkan nomor resi pengiriman untuk memantau checkpoint cabang hingga bukti serah-terima.
      </p>
    </div>
  </div>
</div>

<!-- Floating Search Dock + Results -->
<div class="bg-slate-50 min-h-[60vh]">
  <div class="relative z-20 max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 -mt-8 pb-16">
    <div class="bg-white rounded-2xl border border-slate-200 p-4 sm:p-5 shadow-lg space-y-3 no-print">
      <form onsubmit={handleSubmit} class="flex flex-col sm:flex-row gap-2.5">
        <div class="relative flex-1 flex items-center">
          <Search class="w-5 h-5 text-slate-400 absolute left-3.5 pointer-events-none" />
          <input
            bind:this={searchEl}
            type="text"
            bind:value={resiInput}
            placeholder={`Masukkan nomor resi (mis. ${sampleResis[0] || `XPD-${todayTag}-0001`})`}
            class="w-full pl-11 pr-14 py-3 rounded-xl border border-slate-200 bg-slate-50 text-sm font-mono font-bold uppercase focus:border-[#0A1628] focus:bg-white focus:outline-none"
          />
          {#if resiInput}
            <button
              type="button"
              onclick={() => (resiInput = '')}
              aria-label="Bersihkan input"
              class="absolute right-3 p-1 rounded-md text-slate-400 hover:text-[#0A1628] cursor-pointer"
            >
              <X class="w-4 h-4" />
            </button>
          {:else}
            <kbd class="hidden sm:inline-block absolute right-3 px-2 py-0.5 rounded bg-white border border-slate-200 font-mono text-[10px] text-slate-400">
              /
            </kbd>
          {/if}
        </div>
        <button
          type="submit"
          disabled={loading}
          class="px-7 py-3 rounded-xl bg-[#FF4D1C] hover:bg-[#D9380D] active:scale-[0.99] text-white font-bold text-sm transition-all cursor-pointer shrink-0"
        >
          {loading ? 'Mencari...' : 'Lacak Resi'}
        </button>
      </form>

      {#if sampleResis.length > 0}
        <div class="flex flex-wrap items-center gap-2 text-xs text-slate-500">
          <span>Contoh resi aktif:</span>
          {#each sampleResis as code}
            <button
              type="button"
              onclick={() => trySample(code)}
              class="px-2.5 py-1 rounded-lg bg-slate-100 border border-slate-200 hover:border-[#0A1628] hover:bg-[#0A1628] hover:text-white font-mono font-semibold text-[#0A1628] transition-colors cursor-pointer"
            >
              {code}
            </button>
          {/each}
        </div>
      {/if}
    </div>

    <div class="mt-6">
      {#if errorMsg}
        <div class="rounded-2xl bg-rose-50 border border-rose-200 p-5 text-sm text-rose-700 font-medium">
          {errorMsg}
        </div>
      {/if}

      {#if !result && !errorMsg && !loading}
        <div class="bg-white rounded-2xl border border-slate-200 p-8 sm:p-10 grid sm:grid-cols-3 gap-6 text-sm shadow-2xs">
          <div>
            <div class="font-mono text-[11px] font-bold text-[#FF4D1C] uppercase tracking-wider">01 // Resi Digital</div>
            <div class="font-bold text-[#0A1628] mt-1">Barcode &amp; Detail Muatan</div>
            <p class="text-xs text-slate-600 mt-1 leading-relaxed">Lihat kode cabang asal–tujuan, jumlah koli, berat terhitung, dan metode pembayaran.</p>
          </div>
          <div>
            <div class="font-mono text-[11px] font-bold text-[#FF4D1C] uppercase tracking-wider">02 // Checkpoint Hub</div>
            <div class="font-bold text-[#0A1628] mt-1">Riwayat Perpindahan Cabang</div>
            <p class="text-xs text-slate-600 mt-1 leading-relaxed">Setiap pemindaian di gudang asal, transit, dan pengantaran kurir tercatat kronologis.</p>
          </div>
          <div>
            <div class="font-mono text-[11px] font-bold text-[#FF4D1C] uppercase tracking-wider">03 // Bukti Terima</div>
            <div class="font-bold text-[#0A1628] mt-1">Konfirmasi Nama Penerima</div>
            <p class="text-xs text-slate-600 mt-1 leading-relaxed">Saat paket selesai diantar, nama penerima dan waktu serah-terima tampil otomatis.</p>
          </div>
        </div>
      {/if}

      {#if result}
        {@const s = result.shipment}
        {@const currentStep = SHIPMENT_STATUS_MAP[s.status]?.step ?? 0}

        <div class="space-y-6 animate-fade-up">
          <!-- Digital Airbill Card -->
          <div class="bg-white rounded-2xl border border-slate-200 shadow-sm overflow-hidden">
            <div class="h-1.5 w-full cargo-stripe"></div>

            <div class="px-6 sm:px-7 py-3 bg-slate-50 border-b border-slate-200 flex flex-wrap items-center justify-between gap-3">
              <span class="font-mono text-[11px] uppercase tracking-[0.14em] text-slate-500 font-semibold">
                DOKUMEN PELACAKAN // XPD WAYBILL
              </span>
              <div class="flex flex-wrap items-center gap-2 no-print">
                <button
                  type="button"
                  onclick={() => copyResi(s.tracking_number)}
                  class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-white border border-slate-200 hover:border-[#0A1628] text-[11px] font-semibold text-[#0A1628] cursor-pointer transition-colors"
                >
                  {#if copiedResi}
                    <Check class="w-3.5 h-3.5 text-emerald-600" />
                    <span>Resi Tersalin</span>
                  {:else}
                    <Copy class="w-3.5 h-3.5" />
                    <span>Salin Resi</span>
                  {/if}
                </button>
                <button
                  type="button"
                  onclick={() => copyShareLink(s.tracking_number)}
                  class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-white border border-slate-200 hover:border-[#0A1628] text-[11px] font-semibold text-[#0A1628] cursor-pointer transition-colors"
                >
                  {#if copiedLink}
                    <Check class="w-3.5 h-3.5 text-emerald-600" />
                    <span>Link Tersalin</span>
                  {:else}
                    <Share2 class="w-3.5 h-3.5" />
                    <span>Bagikan</span>
                  {/if}
                </button>
                <button
                  type="button"
                  onclick={() => (pdfOpen = true)}
                  class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-[#0A1628] hover:bg-[#FF4D1C] text-white text-[11px] font-semibold cursor-pointer transition-colors"
                >
                  <Printer class="w-3.5 h-3.5" />
                  <span>Cetak PDF</span>
                </button>
              </div>
            </div>

            <div class="p-6 sm:p-7 space-y-6">
              <div class="flex flex-wrap items-start justify-between gap-6 pb-6 border-b border-dashed border-slate-300">
                <div class="flex flex-wrap items-start gap-4">
                  <QrCodeSvg
                    value={`${typeof window !== 'undefined' ? window.location.origin : ''}/tracking/${encodeURIComponent(s.tracking_number)}`}
                    code={s.tracking_number}
                    sizeClass="h-24 w-24 shrink-0"
                  />
                  <div class="space-y-2.5">
                    <div class="text-[11px] font-mono uppercase tracking-wider text-slate-500">Nomor Resi Pengiriman</div>
                    <div class="text-2xl sm:text-3xl font-extrabold font-mono text-[#0A1628] tracking-tight">
                      {s.tracking_number}
                    </div>
                    <BarcodeSvg code={s.tracking_number} showText={false} />
                  </div>
                </div>

                <div class="flex flex-col sm:items-end gap-3">
                  <StatusBadge value={s.status} />

                  <div class="bg-slate-50 border border-slate-200 rounded-xl px-4 py-3 text-xs flex items-center gap-4">
                    <div>
                      <div class="font-mono text-[10px] uppercase text-slate-500">{s.origin_branch_code || 'ORIG'}</div>
                      <div class="font-bold text-sm text-[#0A1628]">{s.origin_city}</div>
                    </div>
                    <ArrowRight class="w-4 h-4 text-[#FF4D1C] shrink-0" />
                    <div>
                      <div class="font-mono text-[10px] uppercase text-slate-500">{s.destination_branch_code || 'DEST'}</div>
                      <div class="font-bold text-sm text-[#0A1628]">{s.destination_city}</div>
                    </div>
                    <span class="border-l border-slate-200 pl-3 font-bold text-[#B82D08]">{s.service_name}</span>
                  </div>

                  {#if s.current_branch_name}
                    <div class="text-xs text-slate-600">
                      Posisi terkini: <strong class="text-[#0A1628]">{s.current_branch_name}</strong>
                    </div>
                  {/if}
                </div>
              </div>

              {#if s.status !== 'cancelled'}
                <div class="space-y-3">
                  <div class="hidden sm:block px-8">
                    <div class="h-1 bg-slate-100 rounded-full overflow-hidden">
                      <div
                        class="h-full bg-[#FF4D1C] transition-all duration-500"
                        style="width: {Math.max(0, Math.min(100, ((currentStep - 1) / (steps.length - 1)) * 100))}%"
                      ></div>
                    </div>
                  </div>

                  <div class="grid grid-cols-2 sm:grid-cols-6 gap-2">
                    {#each steps as st, idx}
                      {@const done = currentStep >= idx + 1}
                      {@const active = currentStep === idx + 1}
                      <div
                        class="flex items-center gap-2 sm:flex-col sm:text-center p-2.5 rounded-xl border transition-colors {active
                          ? 'bg-[#0A1628] border-[#0A1628] text-white'
                          : done
                            ? 'bg-slate-50 border-slate-300 text-[#0A1628]'
                            : 'bg-slate-50/50 border-slate-200 text-slate-400'}"
                      >
                        <div
                          class="w-6 h-6 rounded-full flex items-center justify-center text-[11px] font-mono font-bold shrink-0 {active
                            ? 'bg-[#FF4D1C] text-white'
                            : done
                              ? 'bg-[#0A1628] text-white'
                              : 'bg-white text-slate-400 border border-slate-200'}"
                        >
                          {#if done && !active}
                            <Check class="w-3.5 h-3.5" />
                          {:else}
                            {idx + 1}
                          {/if}
                        </div>
                        <span class="text-[11px] font-semibold leading-tight">{st.label}</span>
                      </div>
                    {/each}
                  </div>
                </div>
              {/if}

              <div class="grid sm:grid-cols-3 gap-4 pt-2 text-sm">
                <div class="bg-slate-50 rounded-xl p-4 border border-slate-200">
                  <div class="text-[11px] font-mono uppercase tracking-wider text-slate-500">Pengirim</div>
                  <div class="font-bold text-[#0A1628] mt-1">{s.sender_name}</div>
                  <div class="text-xs text-slate-500 mt-0.5">{s.origin_branch_name}</div>
                </div>
                <div class="bg-slate-50 rounded-xl p-4 border border-slate-200">
                  <div class="text-[11px] font-mono uppercase tracking-wider text-slate-500">Penerima</div>
                  <div class="font-bold text-[#0A1628] mt-1">{s.receiver_name}</div>
                  <div class="text-xs text-slate-500 mt-0.5">{s.destination_branch_name}</div>
                </div>
                <div class="bg-slate-50 rounded-xl p-4 border border-slate-200">
                  <div class="text-[11px] font-mono uppercase tracking-wider text-slate-500">Detail Muatan</div>
                  <div class="font-bold text-[#0A1628] mt-1">{s.item_description}</div>
                  <div class="text-xs text-slate-600 mt-0.5 tabular-nums">
                    {s.colly_count} Koli &bull; {formatWeight(s.chargeable_weight_kg)} &bull; {PAYMENT_METHOD_LABELS[s.payment_method] || s.payment_method}
                  </div>
                </div>
              </div>

              {#if s.status === 'delivered' && s.received_by}
                <div class="rounded-xl bg-emerald-50 border border-emerald-200 px-4 py-3.5 flex items-center justify-between gap-3 text-sm text-emerald-900">
                  <div class="flex items-center gap-3">
                    <UserCheck class="w-5 h-5 text-emerald-600 shrink-0" />
                    <div>
                      <span class="font-bold">Diterima oleh {s.received_by}</span>
                      {#if s.delivered_at}
                        <span class="text-xs text-emerald-700 ml-2 font-mono">({formatDateTime(s.delivered_at)})</span>
                      {/if}
                    </div>
                  </div>
                  <span class="hidden sm:inline-block text-[11px] font-mono uppercase font-bold px-3 py-0.5 rounded-full bg-emerald-600 text-white">
                    Selesai
                  </span>
                </div>
              {/if}
            </div>
          </div>

          <!-- Journey Timeline -->
          <div class="bg-white rounded-2xl border border-slate-200 p-6 sm:p-7">
            <div class="flex items-center justify-between gap-2 mb-6">
              <h2 class="text-base font-bold text-[#0A1628] flex items-center gap-2">
                <Truck class="w-4 h-4 text-[#FF4D1C]" />
                Riwayat Checkpoint Perjalanan
              </h2>
              <span class="font-mono text-[11px] text-slate-500">
                {result.timeline.length} LOG TERCATAT
              </span>
            </div>

            <div class="space-y-4">
              {#each result.timeline as item, idx}
                {@const isLatest = idx === 0}
                <div class="flex gap-4">
                  <div class="flex flex-col items-center">
                    <div
                      class="w-8 h-8 rounded-full flex items-center justify-center shrink-0 {isLatest
                        ? 'bg-[#FF4D1C] text-white shadow-xs'
                        : 'bg-slate-100 border border-slate-200 text-slate-500'}"
                    >
                      {#if item.status === 'delivered'}
                        <CheckCircle2 class="w-4 h-4" />
                      {:else if isLatest}
                        <MapPin class="w-4 h-4" />
                      {:else}
                        <Package class="w-4 h-4" />
                      {/if}
                    </div>
                    {#if idx < result.timeline.length - 1}
                      <div class="w-px flex-1 bg-slate-200 my-1.5"></div>
                    {/if}
                  </div>

                  <div class="pb-4 flex-1">
                    <div class="rounded-xl p-3.5 {isLatest ? 'bg-[#FF4D1C]/[0.05] border border-[#FF4D1C]/20' : 'border border-transparent'}">
                      <div class="flex flex-wrap items-center justify-between gap-2">
                        <div class="font-bold text-sm text-[#0A1628]">{item.location}</div>
                        <div class="text-xs font-mono text-slate-500 tabular-nums">{formatDateTime(item.tracked_at)}</div>
                      </div>
                      <p class="text-sm text-slate-600 mt-1">{item.description}</p>
                      <div class="mt-2 flex items-center gap-2">
                        <StatusBadge value={item.status} />
                      </div>
                    </div>
                  </div>
                </div>
              {/each}
            </div>
          </div>
        </div>
      {/if}
    </div>
  </div>
</div>

<PdfPreviewModal
  open={pdfOpen}
  title="Bukti Pelacakan {result?.shipment?.tracking_number || ''}"
  url={pdfUrl}
  onClose={() => (pdfOpen = false)}
/>
