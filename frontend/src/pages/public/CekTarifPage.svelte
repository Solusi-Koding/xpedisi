<script lang="ts">
  import { onMount } from 'svelte';
  import {
    Calculator,
    Box,
    Clock,
    CheckCircle2,
    Scale,
    Sparkles,
    ArrowUpDown,
    ArrowRight,
    Copy,
    Check,
    MessageCircle,
    Printer,
  } from '@lucide/svelte';
  import { api, type Branch, type CompanySetting, type ServiceType } from '../../lib/api';
  import { formatIDR, formatWeight } from '../../lib/format';
  import { router } from '../../lib/router.svelte';
  import PdfPreviewModal from '../../components/PdfPreviewModal.svelte';
  import containersPhoto from '../../assets/photos/containers.jpg';

  let { company = null }: { company?: CompanySetting | null } = $props();

  interface TariffQuote {
    tariff_id: number;
    service_type_id: number;
    service_code: string;
    service_name: string;
    service_description: string;
    estimated_days: string;
    origin_branch: string;
    destination_branch: string;
    actual_weight_kg: number;
    volumetric_weight_kg: number;
    chargeable_weight_kg: number;
    volumetric_divisor: number;
    min_weight_kg: number;
    base_price: number;
    price_per_kg: number;
    total_shipping_cost: number;
  }

  let branches = $state<Branch[]>([]);
  let services = $state<ServiceType[]>([]);

  let originId = $state<number>(0);
  let destId = $state<number>(0);
  let serviceId = $state<number>(0);
  let weightKg = $state<number>(5);
  let useDimensions = $state(false);
  let lengthCm = $state<number>(40);
  let widthCm = $state<number>(30);
  let heightCm = $state<number>(25);

  let quotes = $state<TariffQuote[]>([]);
  let searched = $state(false);
  let loading = $state(false);
  let errorMsg = $state('');
  let copiedId = $state<number | null>(null);
  let pdfOpen = $state(false);
  let lastPdfUrl = $state('');

  const presets = [
    { label: 'Dokumen (1 kg)', w: 1, dim: false, l: 0, wi: 0, h: 0 },
    { label: 'Kardus Sedang (5 kg)', w: 5, dim: true, l: 40, wi: 30, h: 25 },
    { label: 'Partai Kargo (15 kg)', w: 15, dim: true, l: 80, wi: 60, h: 50 },
  ];

  const quickWeights = [1, 5, 10, 20];

  const activeDivisor = $derived.by(() => {
    if (serviceId > 0) {
      const s = services.find((item) => item.id === Number(serviceId));
      if (s?.volumetric_divisor) return s.volumetric_divisor;
    }
    return company?.volumetric_divisor || 6000;
  });

  const liveVolumetricKg = $derived.by(() => {
    if (!useDimensions) return 0;
    const raw = (Number(lengthCm || 0) * Number(widthCm || 0) * Number(heightCm || 0)) / activeDivisor;
    return Math.round(raw * 100) / 100;
  });

  const cheapestId = $derived.by(() => {
    if (quotes.length <= 1) return null;
    return quotes.reduce((min, q) => (q.total_shipping_cost < min.total_shipping_cost ? q : min), quotes[0]).tariff_id;
  });

  const popularPairs = $derived.by(() => {
    if (branches.length < 2) return [];
    const pairs: { orig: Branch; dest: Branch; weight: number }[] = [];
    const first = branches[0];
    for (let i = 1; i < Math.min(branches.length, 4); i++) {
      pairs.push({ orig: first, dest: branches[i], weight: i === 3 ? 10 : 5 });
    }
    if (branches.length >= 3) {
      pairs.push({ orig: branches[1], dest: branches[2], weight: 5 });
    }
    return pairs;
  });

  const waBaseNumber = $derived.by(() => {
    const raw = (company?.whatsapp || '081190887766').replace(/[^0-9]/g, '');
    return raw.startsWith('0') ? `62${raw.slice(1)}` : raw;
  });

  onMount(async () => {
    const data = await api.get<{ branches: Branch[]; service_types: ServiceType[] }>('/api/public/master');
    branches = data.branches || [];
    services = data.service_types || [];
    const qs = new URLSearchParams(router.search);
    const origParam = Number(qs.get('orig'));
    const destParam = Number(qs.get('dest'));
    const weightParam = Number(qs.get('weight'));

    if (weightParam > 0) {
      weightKg = weightParam;
    }

    if (origParam && destParam && origParam !== destParam) {
      originId = origParam;
      destId = destParam;
      await runQuote();
    } else if (branches.length >= 2) {
      originId = branches[0].id;
      destId = branches[1].id;
    }
  });

  function swapCities() {
    const prev = originId;
    originId = destId;
    destId = prev;
    if (searched) runQuote();
  }

  async function runQuote() {
    errorMsg = '';
    loading = true;
    try {
      const payload: Record<string, unknown> = {
        origin_branch_id: Number(originId),
        destination_branch_id: Number(destId),
        weight_kg: Number(weightKg),
        length_cm: useDimensions ? Number(lengthCm) : 0,
        width_cm: useDimensions ? Number(widthCm) : 0,
        height_cm: useDimensions ? Number(heightCm) : 0,
      };
      if (serviceId > 0) payload.service_type_id = Number(serviceId);
      const res = await api.post<{ quotes: TariffQuote[] }>('/api/public/tariffs/check', payload);
      quotes = res.quotes || [];
      searched = true;
      if (quotes.length > 0) {
        const qs = new URLSearchParams({
          origin_branch_id: String(Number(originId)),
          destination_branch_id: String(Number(destId)),
          weight_kg: String(Number(weightKg)),
          length_cm: String(useDimensions ? Number(lengthCm) : 0),
          width_cm: String(useDimensions ? Number(widthCm) : 0),
          height_cm: String(useDimensions ? Number(heightCm) : 0),
        });
        if (serviceId > 0) qs.set('service_type_id', String(Number(serviceId)));
        lastPdfUrl = `/api/public/tariffs/pdf?${qs.toString()}`;
      } else {
        lastPdfUrl = '';
      }
    } catch (err: any) {
      errorMsg = err?.message || 'Gagal menghitung tarif.';
    } finally {
      loading = false;
    }
  }

  function handleCheck(e: Event) {
    e.preventDefault();
    runQuote();
  }

  function applyPreset(p: (typeof presets)[0]) {
    weightKg = p.w;
    useDimensions = p.dim;
    lengthCm = p.l;
    widthCm = p.wi;
    heightCm = p.h;
    runQuote();
  }

  function runPopularRoute(origId: number, dId: number, w: number) {
    originId = origId;
    destId = dId;
    weightKg = w;
    runQuote();
  }

  async function copyQuote(q: TariffQuote) {
    const summary = `Estimasi Ongkir ${company?.company_name || 'Nusantara Xpedisi'}\nRute: ${q.origin_branch} → ${q.destination_branch}\nLayanan: ${q.service_name} (${q.estimated_days})\nBerat Dihitung: ${formatWeight(q.chargeable_weight_kg)}\nTotal Ongkir: ${formatIDR(q.total_shipping_cost)}`;
    try {
      await navigator.clipboard.writeText(summary);
      copiedId = q.tariff_id;
      setTimeout(() => {
        if (copiedId === q.tariff_id) copiedId = null;
      }, 2000);
    } catch {
      // ignore
    }
  }

  function waQuoteHref(q: TariffQuote): string {
    const msg = `Halo ${company?.company_name || 'Nusantara Xpedisi'}, saya ingin kirim paket:\n• Rute: ${q.origin_branch} → ${q.destination_branch}\n• Layanan: ${q.service_name}\n• Berat terhitung: ${formatWeight(q.chargeable_weight_kg)}\n• Estimasi web: ${formatIDR(q.total_shipping_cost)}\nMohon info jadwal penjemputan.`;
    return `https://wa.me/${waBaseNumber}?text=${encodeURIComponent(msg)}`;
  }
</script>

<!-- Dark Corporate Sub-Hero with Subtle Photo & Technical Motif -->
<div class="relative overflow-hidden bg-[#0A1628] text-white border-b border-white/10">
  <img
    src={containersPhoto}
    alt=""
    aria-hidden="true"
    class="absolute inset-0 w-full h-full object-cover object-center opacity-30 scale-[1.02]"
  />
  <div class="absolute inset-0 bg-gradient-to-r from-[#0A1628]/95 via-[#0A1628]/85 to-[#0A1628]/65"></div>
  <div class="absolute inset-0 bg-gradient-to-t from-[#0A1628] via-transparent to-[#0A1628]/50"></div>
  <div class="absolute inset-0 bg-dark-grid opacity-70 pointer-events-none"></div>

  <!-- Subtle Geometric Volumetric Wireframe Accent -->
  <svg
    viewBox="0 0 320 180"
    aria-hidden="true"
    class="hidden lg:block absolute right-10 top-1/2 -translate-y-1/2 w-72 h-auto text-white/[0.07] pointer-events-none select-none"
  >
    <g fill="none" stroke="currentColor" stroke-width="1.2">
      <polygon points="160,18 250,58 160,98 70,58" />
      <polygon points="70,58 160,98 160,162 70,122" />
      <polygon points="250,58 160,98 160,162 250,122" />
      <line x1="40" y1="58" x2="62" y2="58" stroke-dasharray="3 3" />
      <line x1="258" y1="58" x2="280" y2="58" stroke-dasharray="3 3" />
    </g>
  </svg>

  <div class="relative z-10 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-10 pb-16 sm:pt-12 sm:pb-20">
    <div class="flex flex-col lg:flex-row lg:items-end justify-between gap-6">
      <div class="space-y-2.5 max-w-2xl">
        <span class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-white/10 backdrop-blur-sm border border-white/15 font-mono text-[11px] uppercase tracking-[0.12em] font-semibold text-[#FF8C6B]">
          Kalkulator Tarif &amp; Volumetrik
        </span>
        <h1 class="text-3xl sm:text-4xl font-bold text-white tracking-[-0.03em]">
          Simulasi Ongkos Kirim Transparan
        </h1>
        <p class="text-sm text-slate-200/90 leading-relaxed">
          Bandingkan tarif Reguler, Express, dan Kargo secara langsung. Hitung otomatis antara berat timbangan aktual dan dimensi kemasan.
        </p>
      </div>

      <div class="flex flex-wrap gap-2">
        {#each presets as p}
          <button
            type="button"
            onclick={() => applyPreset(p)}
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-white/10 backdrop-blur-sm hover:bg-white hover:text-[#0A1628] border border-white/15 text-xs font-semibold text-white cursor-pointer transition-colors"
          >
            <Sparkles class="w-3.5 h-3.5 text-[#FF8C6B]" /> {p.label}
          </button>
        {/each}
      </div>
    </div>
  </div>
</div>

<!-- Workbench overlapping Sub-Hero -->
<div class="bg-slate-50 min-h-[60vh]">
  <div class="relative z-20 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 -mt-8 pb-16">
    <div class="grid lg:grid-cols-12 gap-8 items-start">
      <!-- Left Workbench Form -->
      <form
        onsubmit={handleCheck}
        class="lg:col-span-5 bg-white rounded-2xl border border-slate-200 p-6 space-y-5 shadow-lg lg:sticky lg:top-24"
      >
        <div class="space-y-4">
          <div class="relative space-y-3">
            <div>
              <label class="block text-[11px] font-mono uppercase tracking-wider font-semibold text-slate-500 mb-1.5" for="origin">
                Cabang Asal
              </label>
              <select
                id="origin"
                bind:value={originId}
                class="w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2.5 text-sm font-semibold text-[#0A1628] focus:border-[#0A1628] focus:bg-white focus:outline-none"
              >
                {#each branches as b}<option value={b.id}>{b.city} &mdash; {b.name}</option>{/each}
              </select>
            </div>

            <div class="flex justify-end -my-1.5 relative z-10 pr-2">
              <button
                type="button"
                onclick={swapCities}
                title="Tukar asal dan tujuan"
                class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-slate-100 hover:bg-[#0A1628] hover:text-white border border-slate-200 text-[11px] font-mono font-semibold text-[#0A1628] transition-colors cursor-pointer"
              >
                <ArrowUpDown class="w-3 h-3" /> Tukar Rute
              </button>
            </div>

            <div>
              <label class="block text-[11px] font-mono uppercase tracking-wider font-semibold text-slate-500 mb-1.5" for="dest">
                Cabang Tujuan
              </label>
              <select
                id="dest"
                bind:value={destId}
                class="w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2.5 text-sm font-semibold text-[#0A1628] focus:border-[#0A1628] focus:bg-white focus:outline-none"
              >
                {#each branches as b}<option value={b.id}>{b.city} &mdash; {b.name}</option>{/each}
              </select>
            </div>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-1">
            <div>
              <label class="block text-[11px] font-mono uppercase tracking-wider font-semibold text-slate-500 mb-1.5" for="weight">
                Berat Timbangan (kg)
              </label>
              <input
                id="weight"
                type="number"
                min="0.1"
                step="0.1"
                bind:value={weightKg}
                class="w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2.5 text-sm font-bold text-[#0A1628] tabular-nums focus:border-[#0A1628] focus:bg-white focus:outline-none"
              />
            </div>
            <div>
              <label class="block text-[11px] font-mono uppercase tracking-wider font-semibold text-slate-500 mb-1.5" for="svc">
                Filter Layanan
              </label>
              <select
                id="svc"
                bind:value={serviceId}
                class="w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2.5 text-sm font-medium text-[#0A1628] focus:border-[#0A1628] focus:bg-white focus:outline-none"
              >
                <option value={0}>Semua Layanan</option>
                {#each services as s}<option value={s.id}>{s.name}</option>{/each}
              </select>
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-1.5">
            <span class="text-[11px] text-slate-500 mr-1">Cepat:</span>
            {#each quickWeights as qw}
              <button
                type="button"
                onclick={() => (weightKg = qw)}
                class="px-2.5 py-1 rounded-lg text-[11px] font-mono font-semibold border cursor-pointer transition-colors {Number(weightKg) === qw
                  ? 'bg-[#0A1628] border-[#0A1628] text-white'
                  : 'bg-slate-50 border-slate-200 text-slate-700 hover:border-slate-400'}"
              >
                {qw} kg
              </button>
            {/each}
          </div>

          <div class="pt-3 border-t border-slate-200">
            <label class="inline-flex items-center gap-2.5 text-sm font-semibold text-[#0A1628] cursor-pointer select-none">
              <input
                type="checkbox"
                bind:checked={useDimensions}
                class="rounded border-slate-300 text-[#FF4D1C] focus:ring-[#FF4D1C]"
              />
              <Box class="w-4 h-4 text-[#FF4D1C]" />
              <span>Hitung Ukuran Kemasan (P &times; L &times; T)</span>
            </label>

            {#if useDimensions}
              <div class="mt-3 p-3.5 rounded-xl bg-slate-50 border border-slate-200 space-y-3">
                <div class="grid grid-cols-3 gap-2.5">
                  <div>
                    <label class="block text-[11px] font-mono text-slate-500 mb-1" for="dimL">Panjang (cm)</label>
                    <input id="dimL" type="number" min="0" bind:value={lengthCm} class="w-full rounded-lg border border-slate-200 bg-white px-2.5 py-2 text-sm font-semibold tabular-nums" />
                  </div>
                  <div>
                    <label class="block text-[11px] font-mono text-slate-500 mb-1" for="dimW">Lebar (cm)</label>
                    <input id="dimW" type="number" min="0" bind:value={widthCm} class="w-full rounded-lg border border-slate-200 bg-white px-2.5 py-2 text-sm font-semibold tabular-nums" />
                  </div>
                  <div>
                    <label class="block text-[11px] font-mono text-slate-500 mb-1" for="dimH">Tinggi (cm)</label>
                    <input id="dimH" type="number" min="0" bind:value={heightCm} class="w-full rounded-lg border border-slate-200 bg-white px-2.5 py-2 text-sm font-semibold tabular-nums" />
                  </div>
                </div>

                <div class="flex items-center justify-between text-xs pt-1 border-t border-slate-200">
                  <span class="text-slate-600 font-mono">
                    ({lengthCm || 0}&times;{widthCm || 0}&times;{heightCm || 0}) &divide; {activeDivisor.toLocaleString('id-ID')}
                  </span>
                  <span class="font-bold text-[#0A1628] tabular-nums">
                    &approx; {formatWeight(liveVolumetricKg)}
                  </span>
                </div>
              </div>
            {/if}
          </div>
        </div>

        {#if errorMsg}
          <div class="rounded-xl bg-rose-50 border border-rose-200 px-4 py-3 text-sm text-rose-700 font-medium">{errorMsg}</div>
        {/if}

        <button
          type="submit"
          disabled={loading}
          class="w-full inline-flex items-center justify-center gap-2 px-6 py-3.5 rounded-xl bg-[#FF4D1C] hover:bg-[#D9380D] active:scale-[0.99] disabled:opacity-60 text-white font-bold text-sm transition-all cursor-pointer"
        >
          <Calculator class="w-4 h-4" />
          <span>{loading ? 'Menghitung Tarif...' : 'Hitung Biaya Pengiriman'}</span>
        </button>
      </form>

      <!-- Right Result Panel -->
      <div class="lg:col-span-7 space-y-5">
        {#if !searched}
          <div class="bg-white rounded-2xl border border-slate-200 p-7 sm:p-8 space-y-6 shadow-lg">
            <div class="flex items-start gap-4">
              <div class="w-11 h-11 rounded-xl bg-[#FF4D1C]/10 text-[#FF4D1C] flex items-center justify-center shrink-0">
                <Scale class="w-5 h-5" />
              </div>
              <div>
                <h2 class="font-bold text-lg text-[#0A1628]">Bandingkan Tarif Sebelum Mengirim</h2>
                <p class="text-sm text-slate-600 mt-1 leading-relaxed">
                  Pilih rute dan berat paket di panel kiri, atau klik salah satu koridor populer di bawah untuk melihat rincian ongkos kirim.
                </p>
              </div>
            </div>

            {#if popularPairs.length > 0}
              <div class="pt-4 border-t border-slate-200">
                <div class="text-[11px] font-mono uppercase tracking-wider text-slate-500 font-semibold mb-3">
                  Simulasi Koridor Populer
                </div>
                <div class="grid sm:grid-cols-2 gap-2.5">
                  {#each popularPairs as pair}
                    <button
                      type="button"
                      onclick={() => runPopularRoute(pair.orig.id, pair.dest.id, pair.weight)}
                      class="group rounded-xl border border-slate-200 bg-slate-50 hover:bg-[#0A1628] hover:text-white p-3.5 text-left transition-colors cursor-pointer flex items-center justify-between gap-2"
                    >
                      <div>
                        <div class="text-xs font-bold flex items-center gap-1.5">
                          <span>{pair.orig.city}</span>
                          <ArrowRight class="w-3 h-3 text-[#FF4D1C]" />
                          <span>{pair.dest.city}</span>
                        </div>
                        <div class="text-[11px] font-mono text-slate-500 group-hover:text-slate-300 mt-0.5">
                          Simulasi {pair.weight} kg &middot; Semua layanan
                        </div>
                      </div>
                      <ArrowRight class="w-4 h-4 text-slate-400 group-hover:text-[#FF8C6B]" />
                    </button>
                  {/each}
                </div>
              </div>
            {/if}
          </div>
        {:else if quotes.length === 0}
          <div class="bg-white rounded-2xl border border-slate-200 p-8 text-center text-sm text-slate-600 shadow-lg">
            Tarif untuk rute yang dipilih belum tersedia. Hubungi tim CS kami melalui WhatsApp untuk penawaran rute khusus.
          </div>
        {:else}
          <div class="bg-white rounded-2xl border border-slate-200 px-5 py-3.5 flex flex-wrap items-center justify-between gap-3 shadow-sm">
            <div class="text-xs font-mono uppercase tracking-wider font-semibold text-slate-500">
              {quotes.length} Opsi Layanan Tersedia
            </div>
            <div class="flex flex-wrap items-center gap-3">
              <div class="inline-flex items-center gap-2 text-xs font-bold text-[#0A1628]">
                <span>{quotes[0].origin_branch}</span>
                <ArrowRight class="w-3.5 h-3.5 text-[#FF4D1C]" />
                <span>{quotes[0].destination_branch}</span>
              </div>
              <button
                type="button"
                onclick={() => (pdfOpen = true)}
                class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-[#0A1628] hover:bg-[#FF4D1C] text-white text-xs font-semibold cursor-pointer transition-colors"
              >
                <Printer class="w-3.5 h-3.5" />
                <span>Cetak Estimasi PDF</span>
              </button>
            </div>
          </div>

          <div class="space-y-4">
            {#each quotes as q}
              {@const volWins = q.volumetric_weight_kg > q.actual_weight_kg}
              {@const isCheapest = cheapestId === q.tariff_id}
              <div class="bg-white rounded-2xl border p-6 transition-colors shadow-xs {isCheapest ? 'border-[#FF4D1C]/50 shadow-md' : 'border-slate-200 hover:border-slate-300'}">
                <div class="flex flex-col sm:flex-row sm:items-start justify-between gap-4 pb-4 border-b border-slate-100">
                  <div class="min-w-0 flex-1">
                    <div class="flex flex-wrap items-center gap-2">
                      <span class="px-3 py-1 rounded-lg bg-[#0A1628] text-white text-xs font-bold">{q.service_name}</span>
                      <span class="inline-flex items-center gap-1 text-xs font-semibold text-[#B82D08] bg-[#FF4D1C]/10 px-2.5 py-1 rounded-lg">
                        <Clock class="w-3 h-3" /> {q.estimated_days}
                      </span>
                      {#if isCheapest}
                        <span class="px-2.5 py-1 rounded-lg bg-emerald-50 border border-emerald-200 text-emerald-800 text-[11px] font-bold">
                          Paling Hemat
                        </span>
                      {/if}
                    </div>
                    <p class="text-xs text-slate-600 mt-2.5 leading-relaxed">{q.service_description}</p>
                  </div>

                  <div class="text-left sm:text-right shrink-0">
                    <div class="text-[11px] font-mono uppercase tracking-wider text-slate-500">Total Ongkir</div>
                    <div class="text-3xl font-extrabold font-display text-[#0A1628] tabular-nums mt-0.5">
                      {formatIDR(q.total_shipping_cost)}
                    </div>
                  </div>
                </div>

                <div class="grid grid-cols-2 sm:grid-cols-4 gap-3 pt-4 text-xs">
                  <div class="bg-slate-50 rounded-xl p-3">
                    <div class="text-[11px] text-slate-500">Berat Timbangan</div>
                    <div class="font-bold text-sm text-[#0A1628] mt-0.5 tabular-nums">{formatWeight(q.actual_weight_kg)}</div>
                  </div>
                  <div class="bg-slate-50 rounded-xl p-3">
                    <div class="text-[11px] text-slate-500">Hitungan Ukuran</div>
                    <div class="font-bold text-sm text-[#0A1628] mt-0.5 tabular-nums">{formatWeight(q.volumetric_weight_kg)}</div>
                  </div>
                  <div class="rounded-xl p-3 {volWins ? 'bg-[#FF4D1C]/10 border border-[#FF4D1C]/35' : 'bg-[#0A1628] text-white'}">
                    <div class="text-[11px] {volWins ? 'text-[#B82D08] font-semibold' : 'text-slate-300'}">Berat Dihitung</div>
                    <div class="font-bold text-sm mt-0.5 tabular-nums">{formatWeight(q.chargeable_weight_kg)}</div>
                  </div>
                  <div class="bg-slate-50 rounded-xl p-3">
                    <div class="text-[11px] text-slate-500">Skema Tarif</div>
                    <div class="font-semibold text-[#0A1628] mt-0.5 tabular-nums">
                      {formatIDR(q.base_price)} (+{formatIDR(q.price_per_kg)}/kg)
                    </div>
                  </div>
                </div>

                <div class="mt-4 pt-3 border-t border-slate-100 flex flex-wrap items-center justify-between gap-3 text-xs">
                  <div class="flex flex-wrap items-center gap-2 text-slate-500">
                    <span class="inline-flex items-center gap-1.5 text-emerald-700 font-medium">
                      <CheckCircle2 class="w-3.5 h-3.5" /> Min. {q.min_weight_kg} kg
                    </span>
                    {#if volWins}
                      <span class="text-[#B82D08] font-semibold">&bull; Mengikuti berat volumetrik</span>
                    {/if}
                  </div>

                  <div class="flex items-center gap-2">
                    <button
                      type="button"
                      onclick={() => copyQuote(q)}
                      class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-slate-200 hover:border-[#0A1628] text-xs font-semibold text-[#0A1628] cursor-pointer transition-colors"
                    >
                      {#if copiedId === q.tariff_id}
                        <Check class="w-3.5 h-3.5 text-emerald-600" />
                        <span>Tersalin</span>
                      {:else}
                        <Copy class="w-3.5 h-3.5" />
                        <span>Salin</span>
                      {/if}
                    </button>
                    <a
                      href={waQuoteHref(q)}
                      target="_blank"
                      rel="noopener noreferrer"
                      class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-[#0A1628] hover:bg-[#FF4D1C] text-white text-xs font-semibold transition-colors"
                    >
                      <MessageCircle class="w-3.5 h-3.5" />
                      <span>Booking via WA</span>
                    </a>
                  </div>
                </div>
              </div>
            {/each}
          </div>
        {/if}
      </div>
    </div>
  </div>
</div>

<PdfPreviewModal
  open={pdfOpen}
  title="Estimasi Tarif Pengiriman"
  url={lastPdfUrl}
  onClose={() => (pdfOpen = false)}
/>
