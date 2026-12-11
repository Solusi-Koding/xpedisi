<script lang="ts">
  import { onMount } from 'svelte';
  import {
    Search,
    Calculator,
    ArrowRight,
    ArrowUpDown,
    Clock,
    ShieldCheck,
    Scale,
    Truck,
    Zap,
    Boxes,
    Package,
    MapPin,
  } from '@lucide/svelte';
  import { api, type Branch, type CompanySetting, type ServiceType } from '../../lib/api';
  import { formatIDR, SHIPMENT_STATUS_MAP } from '../../lib/format';
  import { link, navigate } from '../../lib/router.svelte';
  import NusantaraRouteVisual from '../../components/NusantaraRouteVisual.svelte';
  import ShippingFlowVisual from '../../components/ShippingFlowVisual.svelte';

  import fleetPhoto from '../../assets/photos/fleet.jpg';
  import courierPhoto from '../../assets/photos/courier.jpg';
  import loadingPhoto from '../../assets/photos/loading.jpg';
  import containersPhoto from '../../assets/photos/containers.jpg';
  import warehousePhoto from '../../assets/photos/warehouse.jpg';

  let { onCompanyLoaded }: { onCompanyLoaded?: (c: CompanySetting) => void } = $props();

  let company = $state<CompanySetting | null>(null);
  let branches = $state<Branch[]>([]);
  let services = $state<ServiceType[]>([]);
  let sampleCodes = $state<{ code: string; status: string }[]>([]);
  let loading = $state(true);

  let consoleTab = $state<'track' | 'tariff'>('track');
  let resiInput = $state('');
  let quickOrig = $state(0);
  let quickDest = $state(0);
  let quickWeight = $state(5);
  let quickQuotes = $state<any[]>([]);
  let quickError = $state('');
  let quickLoading = $state(false);

  const todayTag = (() => {
    const d = new Date();
    return `${d.getFullYear()}${String(d.getMonth() + 1).padStart(2, '0')}${String(d.getDate()).padStart(2, '0')}`;
  })();

  const serviceSpecs: Record<string, { badge: string; ideal: string; highlight?: boolean }> = {
    REG: {
      badge: 'Ekonomis',
      ideal: 'Paket harian toko online, dokumen tebal, dan barang ritel.',
    },
    EXP: {
      badge: 'Prioritas',
      ideal: 'Kiriman mendesak dengan jadwal muat prioritas di setiap hub.',
      highlight: true,
    },
    CARGO: {
      badge: 'Partai Besar',
      ideal: 'Stok gudang, grosir, dan kargo berat dengan tarif per-kg hemat.',
    },
  };

  const popularCorridors = $derived.by(() => {
    if (branches.length < 2) return [];
    const jkt = branches.find((b) => b.code === 'JKT') || branches[0];
    return branches
      .filter((b) => b.id !== jkt.id)
      .slice(0, 4)
      .map((dest) => ({ orig: jkt, dest }));
  });

  onMount(async () => {
    try {
      const data = await api.get<{
        company: CompanySetting;
        branches: Branch[];
        service_types: ServiceType[];
        delivered_count: number;
        sample_codes?: { code: string; status: string }[];
      }>('/api/public/profile');
      company = data.company;
      branches = data.branches || [];
      services = data.service_types || [];
      sampleCodes = data.sample_codes || [];
      if (branches.length >= 2) {
        quickOrig = branches[0].id;
        quickDest = branches[1].id;
      }
      if (data.company && onCompanyLoaded) onCompanyLoaded(data.company);
    } finally {
      loading = false;
    }
  });

  function submitTracking(e: Event) {
    e.preventDefault();
    const cleaned = resiInput.trim().toUpperCase();
    navigate(cleaned ? `/tracking/${encodeURIComponent(cleaned)}` : '/tracking');
  }

  function swapQuickRoute() {
    const prevOrig = quickOrig;
    quickOrig = quickDest;
    quickDest = prevOrig;
    quickQuotes = [];
    quickError = '';
  }

  async function submitQuickTariff(e: Event) {
    e.preventDefault();
    quickError = '';
    if (!quickOrig || !quickDest) return;
    if (Number(quickOrig) === Number(quickDest)) {
      quickQuotes = [];
      quickError = 'Pilih kota tujuan yang berbeda dengan kota asal.';
      return;
    }
    quickLoading = true;
    try {
      const res = await api.post<{ quotes: any[] }>('/api/public/tariffs/check', {
        origin_branch_id: Number(quickOrig),
        destination_branch_id: Number(quickDest),
        weight_kg: Number(quickWeight),
      });
      quickQuotes = res.quotes || [];
      if (quickQuotes.length === 0) {
        quickError = 'Tarif untuk rute ini belum tersedia.';
      }
    } catch (err: any) {
      quickError = err?.message || 'Gagal menghitung ongkir.';
    } finally {
      quickLoading = false;
    }
  }

  function openFullCalculator() {
    if (quickOrig && quickDest && Number(quickOrig) !== Number(quickDest)) {
      navigate(`/cek-tarif?orig=${quickOrig}&dest=${quickDest}&weight=${quickWeight || 5}`);
    } else {
      navigate('/cek-tarif');
    }
  }
</script>

<!-- Section 1: Full-Bleed Cinematic Corporate Hero -->
<section class="relative bg-[#0A1628] overflow-hidden">
  <img
    src={fleetPhoto}
    alt="Armada truk ekspedisi Nusantara Xpedisi siap berangkat"
    class="absolute inset-0 w-full h-full object-cover object-center"
  />
  <div class="absolute inset-0 bg-gradient-to-r from-[#0A1628]/95 via-[#0A1628]/82 to-[#0A1628]/45"></div>
  <div class="absolute inset-0 bg-gradient-to-t from-[#0A1628] via-transparent to-[#0A1628]/40"></div>

  <div class="relative z-10 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-14 pb-28 sm:pt-20 sm:pb-32 lg:pt-24 lg:pb-36">
    <div class="max-w-3xl space-y-6 animate-fade-up">
      <div class="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full bg-white/10 backdrop-blur-md border border-white/15 text-[11px] font-mono uppercase tracking-[0.1em] font-semibold text-white">
        <span class="w-2 h-2 rounded-full bg-[#FF4D1C] shrink-0"></span>
        <span>Jawa &amp; Sumatera &bull; {branches.length || 6} Cabang Aktif</span>
      </div>

      <h1 class="text-4xl sm:text-5xl lg:text-[58px] font-bold tracking-[-0.035em] leading-[1.04] text-white">
        {company?.tagline || 'Kirim Cepat, Terpantau Akurat ke Seluruh Nusantara'}
      </h1>

      <p class="text-base sm:text-lg text-slate-200/90 leading-relaxed max-w-2xl">
        Solusi pengiriman paket harian hingga kargo antar kota dengan tarif transparan, jadwal berangkat pasti setiap hari, dan pelacakan resi real-time.
      </p>

      <!-- Hero Corporate KPI Strip -->
      <div class="pt-2 flex flex-wrap items-center gap-x-8 gap-y-4 text-white">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-xl bg-white/10 border border-white/15 flex items-center justify-center text-[#FF8C6B]">
            <MapPin class="w-5 h-5" />
          </div>
          <div>
            <div class="text-xl font-bold font-display tabular-nums leading-none">{branches.length || 6} Cabang</div>
            <div class="text-xs text-slate-300 mt-1">Hub Jawa–Sumatera</div>
          </div>
        </div>

        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-xl bg-white/10 border border-white/15 flex items-center justify-center text-[#FF8C6B]">
            <Clock class="w-5 h-5" />
          </div>
          <div>
            <div class="text-xl font-bold font-display leading-none">Tiap Hari</div>
            <div class="text-xs text-slate-300 mt-1">Armada Berangkat</div>
          </div>
        </div>

        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-xl bg-white/10 border border-white/15 flex items-center justify-center text-[#FF8C6B]">
            <ShieldCheck class="w-5 h-5" />
          </div>
          <div>
            <div class="text-xl font-bold font-display leading-none">99,2% SLA</div>
            <div class="text-xs text-slate-300 mt-1">Timbangan &amp; POD Digital</div>
          </div>
        </div>
      </div>
    </div>
  </div>
</section>

<!-- Section 2: Floating Horizontal Command Bar -->
<section class="relative z-20 -mt-16 sm:-mt-20 px-4 sm:px-6 lg:px-8">
  <div class="max-w-6xl mx-auto bg-white rounded-2xl border border-slate-200/90 shadow-2xl overflow-hidden">
    <div class="flex flex-wrap items-center justify-between border-b border-slate-200 bg-slate-50/80 px-3 sm:px-5">
      <div class="flex items-center gap-1">
        <button
          type="button"
          onclick={() => (consoleTab = 'track')}
          class="relative py-4 px-4 sm:px-5 text-xs sm:text-sm font-bold flex items-center gap-2 transition-colors cursor-pointer {consoleTab === 'track'
            ? 'text-[#0A1628]'
            : 'text-slate-500 hover:text-[#0A1628]'}"
        >
          <Search class="w-4 h-4 {consoleTab === 'track' ? 'text-[#FF4D1C]' : 'text-slate-400'}" />
          <span>Lacak Resi Pengiriman</span>
          {#if consoleTab === 'track'}
            <span class="absolute left-0 right-0 bottom-0 h-[3px] bg-[#FF4D1C]"></span>
          {/if}
        </button>

        <button
          type="button"
          onclick={() => (consoleTab = 'tariff')}
          class="relative py-4 px-4 sm:px-5 text-xs sm:text-sm font-bold flex items-center gap-2 transition-colors cursor-pointer {consoleTab === 'tariff'
            ? 'text-[#0A1628]'
            : 'text-slate-500 hover:text-[#0A1628]'}"
        >
          <Calculator class="w-4 h-4 {consoleTab === 'tariff' ? 'text-[#FF4D1C]' : 'text-slate-400'}" />
          <span>Cek Ongkir Instan</span>
          {#if consoleTab === 'tariff'}
            <span class="absolute left-0 right-0 bottom-0 h-[3px] bg-[#FF4D1C]"></span>
          {/if}
        </button>
      </div>

      <span class="hidden md:inline-block font-mono text-[11px] text-slate-500 uppercase tracking-wider">
        Data Langsung Sistem Operasional
      </span>
    </div>

    {#if consoleTab === 'track'}
      <form onsubmit={submitTracking} class="p-5 sm:p-6 space-y-3.5">
        <div class="flex flex-col md:flex-row gap-3">
          <div class="relative flex-1">
            <Search class="w-5 h-5 text-slate-400 absolute left-4 top-1/2 -translate-y-1/2" />
            <input
              type="text"
              bind:value={resiInput}
              placeholder={`Masukkan no. resi (mis. ${sampleCodes[0]?.code || 'XPD-...'})`}
              class="w-full pl-12 pr-4 py-3.5 rounded-xl bg-slate-50 border border-slate-200 text-sm sm:text-base font-mono font-semibold uppercase focus:border-[#0A1628] focus:bg-white focus:outline-none"
            />
          </div>
          <button
            type="submit"
            class="px-8 py-3.5 rounded-xl bg-[#FF4D1C] hover:bg-[#D9380D] active:scale-[0.99] text-white font-bold text-sm flex items-center justify-center gap-2 transition-all cursor-pointer shrink-0 shadow-sm"
          >
            <span>Lacak Sekarang</span>
            <ArrowRight class="w-4 h-4" />
          </button>
        </div>

        {#if sampleCodes.length > 0}
          <div class="flex flex-wrap items-center gap-2 text-xs text-slate-500">
            <span>Contoh resi aktif:</span>
            {#each sampleCodes as sample}
              {@const stLabel = SHIPMENT_STATUS_MAP[sample.status]?.label || sample.status}
              <button
                type="button"
                onclick={() => navigate(`/tracking/${encodeURIComponent(sample.code)}`)}
                class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-slate-100 hover:bg-[#0A1628] hover:text-white border border-slate-200 font-mono text-[11px] font-semibold text-[#0A1628] cursor-pointer transition-colors group"
              >
                <span>{sample.code}</span>
                <span class="text-[10px] text-slate-500 group-hover:text-[#FF8C6B] font-sans font-bold">&bull; {stLabel}</span>
              </button>
            {/each}
          </div>
        {/if}
      </form>
    {:else}
      <form onsubmit={submitQuickTariff} class="p-5 sm:p-6 space-y-4">
        <div class="grid grid-cols-1 lg:grid-cols-12 gap-3 items-end">
          <div class="lg:col-span-3">
            <label class="block text-[11px] font-mono uppercase tracking-wider font-semibold text-slate-500 mb-1.5" for="h_orig">
              Kota Asal
            </label>
            <select
              id="h_orig"
              bind:value={quickOrig}
              class="w-full px-3.5 py-3 rounded-xl bg-slate-50 border border-slate-200 text-sm font-semibold text-[#0A1628] focus:border-[#0A1628] focus:bg-white focus:outline-none"
            >
              {#each branches as b}<option value={b.id}>{b.city}</option>{/each}
            </select>
          </div>

          <div class="lg:col-span-1 flex justify-center">
            <button
              type="button"
              onclick={swapQuickRoute}
              title="Tukar kota asal dan tujuan"
              aria-label="Tukar kota asal dan tujuan"
              class="w-11 h-11 rounded-xl border border-slate-200 bg-slate-50 hover:bg-[#0A1628] hover:text-white flex items-center justify-center transition-colors cursor-pointer"
            >
              <ArrowUpDown class="w-4 h-4" />
            </button>
          </div>

          <div class="lg:col-span-3">
            <label class="block text-[11px] font-mono uppercase tracking-wider font-semibold text-slate-500 mb-1.5" for="h_dest">
              Kota Tujuan
            </label>
            <select
              id="h_dest"
              bind:value={quickDest}
              class="w-full px-3.5 py-3 rounded-xl bg-slate-50 border border-slate-200 text-sm font-semibold text-[#0A1628] focus:border-[#0A1628] focus:bg-white focus:outline-none"
            >
              {#each branches as b}<option value={b.id}>{b.city}</option>{/each}
            </select>
          </div>

          <div class="lg:col-span-2">
            <label class="block text-[11px] font-mono uppercase tracking-wider font-semibold text-slate-500 mb-1.5" for="h_weight">
              Berat (kg)
            </label>
            <div class="flex items-center rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-3 focus-within:border-[#0A1628] focus-within:bg-white">
              <input
                id="h_weight"
                type="number"
                min="0.5"
                step="0.5"
                bind:value={quickWeight}
                class="w-full bg-transparent text-sm font-bold text-[#0A1628] focus:outline-none tabular-nums"
              />
              <span class="text-xs font-mono font-semibold text-slate-400">KG</span>
            </div>
          </div>

          <div class="lg:col-span-3">
            <button
              type="submit"
              disabled={quickLoading}
              class="w-full py-3.5 px-6 rounded-xl bg-[#FF4D1C] hover:bg-[#D9380D] text-white font-bold text-sm cursor-pointer transition-colors flex items-center justify-center gap-2"
            >
              <Calculator class="w-4 h-4" />
              <span>{quickLoading ? 'Menghitung...' : 'Cek Tarif'}</span>
            </button>
          </div>
        </div>

        {#if quickError}
          <div class="text-xs text-rose-700 bg-rose-50 border border-rose-200 rounded-xl px-4 py-2.5">{quickError}</div>
        {/if}

        {#if quickQuotes.length > 0}
          <div class="grid sm:grid-cols-3 gap-3 pt-1">
            {#each quickQuotes as q}
              <button
                type="button"
                onclick={openFullCalculator}
                class="text-left rounded-xl bg-slate-50 hover:bg-slate-100 border border-slate-200 px-4 py-3 flex items-center justify-between gap-3 cursor-pointer transition-colors"
              >
                <div>
                  <div class="text-xs font-bold text-[#0A1628]">{q.service_name}</div>
                  <div class="text-[11px] text-slate-500">{q.estimated_days}</div>
                </div>
                <div class="text-base font-extrabold text-[#FF4D1C] tabular-nums">{formatIDR(q.total_shipping_cost)}</div>
              </button>
            {/each}
          </div>
        {/if}

        <div class="pt-1 flex flex-wrap items-center justify-between gap-2 text-xs text-slate-500">
          <span>Butuh hitung volume dimensi kemasan (P &times; L &times; T) atau booking WhatsApp?</span>
          <button
            type="button"
            onclick={openFullCalculator}
            class="font-bold text-[#0A1628] hover:text-[#FF4D1C] inline-flex items-center gap-1 cursor-pointer"
          >
            Buka Kalkulator Lengkap <ArrowRight class="w-3.5 h-3.5" />
          </button>
        </div>
      </form>
    {/if}
  </div>
</section>

<!-- Section 3: Pilihan Layanan Korporat -->
<section class="py-16 lg:py-20 bg-white">
  <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
    <div class="flex flex-wrap items-end justify-between gap-4 mb-10">
      <div>
        <span class="font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF4D1C] font-semibold">
          Pilihan Layanan
        </span>
        <h2 class="text-2xl sm:text-3xl font-bold text-[#0A1628] tracking-[-0.025em] mt-1">
          Tiga Tingkat Kecepatan Sesuai Kebutuhan Muatan
        </h2>
      </div>
      <a
        href="/cek-tarif"
        onclick={(e) => link(e, '/cek-tarif')}
        class="inline-flex items-center gap-1.5 text-sm font-bold text-[#0A1628] hover:text-[#FF4D1C] transition-colors"
      >
        Simulasi Kalkulator Ongkir <ArrowRight class="w-4 h-4" />
      </a>
    </div>

    {#if !loading}
      <div class="grid md:grid-cols-3 gap-6">
        {#each services as svc}
          {@const spec = serviceSpecs[svc.code] || { badge: 'Andalan', ideal: svc.description }}
          <div
            class="group relative rounded-2xl border p-6 sm:p-7 flex flex-col justify-between transition-all duration-200 {spec.highlight
              ? 'bg-[#0A1628] text-white border-[#0A1628] shadow-xl'
              : 'bg-slate-50/70 text-[#0A1628] border-slate-200 hover:bg-white hover:border-slate-300'}"
          >
            <div>
              <div class="flex items-center justify-between gap-2 mb-6">
                <span
                  class="px-2.5 py-1 rounded-md font-mono text-[11px] font-bold tracking-wider uppercase {spec.highlight
                    ? 'bg-[#FF4D1C] text-white'
                    : 'bg-[#0A1628] text-white'}"
                >
                  {svc.code} &middot; {spec.badge}
                </span>

                <div
                  class="w-9 h-9 rounded-xl flex items-center justify-center {spec.highlight
                    ? 'bg-white/10 text-[#FF8C6B]'
                    : 'bg-white border border-slate-200 text-[#0A1628]'}"
                >
                  {#if svc.code === 'EXP'}
                    <Zap class="w-4 h-4" />
                  {:else if svc.code === 'CARGO'}
                    <Boxes class="w-4 h-4" />
                  {:else}
                    <Package class="w-4 h-4" />
                  {/if}
                </div>
              </div>

              <h3 class="text-xl font-bold tracking-tight">{svc.name}</h3>
              <p class="text-sm mt-2 leading-relaxed {spec.highlight ? 'text-slate-300' : 'text-slate-600'}">
                {spec.ideal}
              </p>

              <div class="mt-6 pt-5 border-t {spec.highlight ? 'border-white/10' : 'border-slate-200'} grid grid-cols-2 gap-4">
                <div>
                  <div class="text-[10px] font-mono uppercase tracking-wider {spec.highlight ? 'text-slate-400' : 'text-slate-500'}">
                    Estimasi SLA
                  </div>
                  <div class="text-base font-bold font-display mt-0.5 tabular-nums">
                    {svc.sla_days_min}–{svc.sla_days_max} Hari
                  </div>
                </div>
                <div>
                  <div class="text-[10px] font-mono uppercase tracking-wider {spec.highlight ? 'text-slate-400' : 'text-slate-500'}">
                    Pembagi Volume
                  </div>
                  <div class="text-base font-bold font-display mt-0.5 tabular-nums">
                    &divide; {svc.volumetric_divisor.toLocaleString('id-ID')}
                  </div>
                </div>
              </div>
            </div>

            <div class="mt-6">
              <a
                href="/cek-tarif"
                onclick={(e) => link(e, '/cek-tarif')}
                class="w-full py-2.5 px-4 rounded-xl text-xs font-bold inline-flex items-center justify-center gap-2 transition-colors {spec.highlight
                  ? 'bg-[#FF4D1C] hover:bg-[#D9380D] text-white'
                  : 'bg-white border border-slate-200 hover:border-[#0A1628] text-[#0A1628]'}"
              >
                <span>Cek Tarif {svc.name}</span>
                <ArrowRight class="w-3.5 h-3.5 group-hover:translate-x-0.5 transition-transform" />
              </a>
            </div>
          </div>
        {/each}
      </div>

      {#if popularCorridors.length > 0}
        <div class="mt-8 rounded-2xl bg-slate-50 border border-slate-200 p-4 sm:p-5 flex flex-col lg:flex-row lg:items-center justify-between gap-4">
          <div class="text-xs font-semibold text-[#0A1628] flex items-center gap-2">
            <Scale class="w-4 h-4 text-[#FF4D1C] shrink-0" />
            <span>Simulasi cepat rute populer (5 kg):</span>
          </div>
          <div class="flex flex-wrap gap-2">
            {#each popularCorridors as pair}
              <button
                type="button"
                onclick={() => navigate(`/cek-tarif?orig=${pair.orig.id}&dest=${pair.dest.id}&weight=5`)}
                class="px-3 py-1.5 rounded-xl bg-white hover:bg-[#0A1628] hover:text-white border border-slate-200 text-xs font-semibold text-[#0A1628] transition-colors cursor-pointer"
              >
                {pair.orig.city} &rarr; {pair.dest.city}
              </button>
            {/each}
          </div>
        </div>
      {/if}
    {/if}
  </div>
</section>

<!-- Section 4: Wide Dedicated Network Map Showcase -->
<section class="bg-[#0A1628] bg-dark-grid py-16 lg:py-20 border-y border-white/10">
  <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
    <NusantaraRouteVisual {branches} />
  </div>
</section>

<!-- Section 5: 4 Tahap Pengiriman -->
<section class="bg-slate-50 py-16 border-b border-slate-200">
  <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
    <ShippingFlowVisual />
  </div>
</section>

<!-- Section 6: Operasional Lapangan (Unique Photos, Zero Duplication with Hero) -->
<section class="bg-white py-16 lg:py-20">
  <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
    <div class="flex flex-wrap items-end justify-between gap-4 mb-8">
      <div>
        <span class="font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF4D1C] font-semibold">
          Operasional Lapangan
        </span>
        <h2 class="text-2xl sm:text-3xl font-bold text-[#0A1628] tracking-[-0.025em] mt-1">
          Standar Penanganan dari Penjemputan hingga Gudang Tujuan
        </h2>
      </div>
      <span class="text-xs font-mono text-slate-500 uppercase tracking-wider">
        ARMADA &amp; SORTIR IN-HOUSE
      </span>
    </div>

    <div class="grid md:grid-cols-3 gap-5">
      <div class="relative rounded-2xl overflow-hidden h-64 group border border-slate-200">
        <img
          src={courierPhoto}
          alt="Kurir pengantaran paket ke alamat penerima"
          class="w-full h-full object-cover group-hover:scale-[1.03] transition-transform duration-700"
        />
        <div class="absolute inset-0 bg-gradient-to-t from-[#0A1628]/90 via-[#0A1628]/25 to-transparent"></div>
        <div class="absolute top-4 left-4 font-mono text-[10px] px-2.5 py-1 rounded-md bg-[#0A1628]/80 text-white border border-white/15">
          01 // LAST-MILE DELIVERY
        </div>
        <div class="absolute bottom-5 left-5 right-5 text-white">
          <h3 class="font-bold text-lg">Antar Sampai Pintu</h3>
          <p class="text-xs text-slate-300 mt-1">Kurir cabang mengantarkan langsung dengan bukti penerima tercatat.</p>
        </div>
      </div>

      <div class="relative rounded-2xl overflow-hidden h-64 group border border-slate-200">
        <img
          src={loadingPhoto}
          alt="Penataan dan muat paket di kendaraan"
          class="w-full h-full object-cover group-hover:scale-[1.03] transition-transform duration-700"
        />
        <div class="absolute inset-0 bg-gradient-to-t from-[#0A1628]/90 via-[#0A1628]/25 to-transparent"></div>
        <div class="absolute top-4 left-4 font-mono text-[10px] px-2.5 py-1 rounded-md bg-[#0A1628]/80 text-white border border-white/15">
          02 // HANDLING &amp; STOWAGE
        </div>
        <div class="absolute bottom-5 left-5 right-5 text-white">
          <h3 class="font-bold text-lg">Kemas &amp; Muat Rapi</h3>
          <p class="text-xs text-slate-300 mt-1">Pemisahan paket fragile, dokumen, dan koli besar di dalam boks armada.</p>
        </div>
      </div>

      <div class="relative rounded-2xl overflow-hidden h-64 group border border-slate-200">
        <img
          src={containersPhoto}
          alt="Area sortir dan kontainer kargo"
          class="w-full h-full object-cover group-hover:scale-[1.03] transition-transform duration-700"
        />
        <div class="absolute inset-0 bg-gradient-to-t from-[#0A1628]/90 via-[#0A1628]/25 to-transparent"></div>
        <div class="absolute top-4 left-4 font-mono text-[10px] px-2.5 py-1 rounded-md bg-[#0A1628]/80 text-white border border-white/15">
          03 // HUB SORTATION
        </div>
        <div class="absolute bottom-5 left-5 right-5 text-white">
          <h3 class="font-bold text-lg">Sortir Hub &amp; Kontainer</h3>
          <p class="text-xs text-slate-300 mt-1">Konsolidasi kargo antar kota dengan pemindaian manifest di setiap transit.</p>
        </div>
      </div>
    </div>
  </div>
</section>

<!-- Section 7: Panduan Kirim Ringkas & Closing CTA -->
<section class="border-t border-slate-200 bg-slate-50 py-14 lg:py-18">
  <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 space-y-12">
    <div>
      <div class="mb-7">
        <span class="font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF4D1C] font-semibold">
          Panduan Pengirim
        </span>
        <h2 class="text-2xl sm:text-3xl font-bold text-[#0A1628] tracking-[-0.025em] mt-1">
          Ketentuan Berat, Pick-Up &amp; Keamanan Muatan
        </h2>
      </div>

      <div class="grid md:grid-cols-3 gap-4">
        <div class="rounded-2xl border border-slate-200 bg-white p-5 space-y-2">
          <div class="font-mono text-[11px] font-bold text-[#FF4D1C]">01 // RUMUS VOLUMETRIK</div>
          <h3 class="font-bold text-base text-[#0A1628]">Berat Aktual vs Dimensi</h3>
          <p class="text-xs text-slate-600 leading-relaxed">
            Untuk kemasan ringan berukuran besar, berat terhitung memakai rumus (P &times; L &times; T) &divide; pembagi layanan (6.000 untuk REG/EXP, 4.000 untuk Kargo).
          </p>
        </div>

        <div class="rounded-2xl border border-slate-200 bg-white p-5 space-y-2">
          <div class="font-mono text-[11px] font-bold text-[#FF4D1C]">02 // PICK-UP &amp; DROP-OFF</div>
          <h3 class="font-bold text-base text-[#0A1628]">Jemput Gratis Area Cabang</h3>
          <p class="text-xs text-slate-600 leading-relaxed">
            Konfirmasi jadwal penjemputan sebelum 15.00 WIB agar paket langsung masuk kloter keberangkatan sore atau malam di hari yang sama.
          </p>
        </div>

        <div class="rounded-2xl border border-slate-200 bg-white p-5 space-y-2">
          <div class="font-mono text-[11px] font-bold text-[#FF4D1C]">03 // BUKTI SERAH TERIMA</div>
          <h3 class="font-bold text-base text-[#0A1628]">Transparan Hingga Penerima</h3>
          <p class="text-xs text-slate-600 leading-relaxed">
            Setiap paket mendapat barcode resi, nota ongkos transparan, serta pencatatan nama penerima &amp; waktu serah-terima di halaman Lacak Resi.
          </p>
        </div>
      </div>
    </div>

    <!-- Visual Photo CTA Banner -->
    <div class="relative rounded-2xl overflow-hidden border border-[#0A1628] min-h-[256px] flex items-center">
      <img src={warehousePhoto} alt="Gudang logistik dan ekspedisi" class="absolute inset-0 w-full h-full object-cover" />
      <div class="absolute inset-0 bg-[#0A1628]/85"></div>
      <div class="relative z-10 w-full p-6 sm:p-10 flex flex-col md:flex-row md:items-center justify-between gap-6 text-white">
        <div class="space-y-2.5 max-w-xl">
          <span class="font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF8C6B] font-semibold">
            Siap Berangkat Hari Ini
          </span>
          <h2 class="text-2xl sm:text-3xl font-bold tracking-tight">
            Kirim Paket Satuan maupun Rutin Bisnis dengan Tarif Terbuka
          </h2>
          <p class="text-sm text-slate-300">
            Cek simulasi ongkir dalam hitungan detik atau pantau status paket yang sedang dalam perjalanan.
          </p>
        </div>
        <div class="flex flex-wrap gap-3 shrink-0">
          <a
            href="/cek-tarif"
            onclick={(e) => link(e, '/cek-tarif')}
            class="px-5 py-3 rounded-xl bg-[#FF4D1C] hover:bg-[#D9380D] text-white font-bold text-sm inline-flex items-center gap-2 transition-colors"
          >
            <Calculator class="w-4 h-4" />
            Hitung Ongkir
          </a>
          <a
            href="/tracking"
            onclick={(e) => link(e, '/tracking')}
            class="px-5 py-3 rounded-xl bg-white/10 hover:bg-white/20 border border-white/25 text-white font-semibold text-sm inline-flex items-center gap-2 transition-colors"
          >
            <Truck class="w-4 h-4" />
            Lacak Paket
          </a>
        </div>
      </div>
    </div>
  </div>
</section>
