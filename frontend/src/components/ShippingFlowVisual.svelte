<script lang="ts">
  import { PackageCheck, ShieldCheck, Truck, Home, ArrowRight } from '@lucide/svelte';

  const stages = [
    {
      num: '01',
      title: 'Jemput / Antar Paket',
      short: 'Kurir jemput ke lokasi Anda atau drop-off langsung di cabang terdekat.',
      detail: 'Gratis jemput untuk area kota cabang dengan konfirmasi jadwal sebelum 15.00 WIB.',
      icon: Home,
    },
    {
      num: '02',
      title: 'Timbang & Terbit Resi',
      short: 'Timbangan digital terkalibrasi, cek dimensi jujur, dan resi langsung aktif.',
      detail: 'Pelanggan menerima nomor resi berbarcode yang bisa langsung dilacak secara real-time.',
      icon: ShieldCheck,
    },
    {
      num: '03',
      title: 'Berangkat Terjadwal',
      short: 'Armada berangkat setiap hari melintasi koridor utama Jawa & Sumatera.',
      detail: 'Setiap perpindahan cabang tercatat otomatis oleh tim sortir hingga kota tujuan.',
      icon: Truck,
    },
    {
      num: '04',
      title: 'Tiba & Bukti Terima',
      short: 'Kurir mengantar ke alamat penerima lengkap dengan pencatatan nama penerima.',
      detail: 'Status berubah menjadi Terkirim beserta jam serah-terima di halaman lacak resi.',
      icon: PackageCheck,
    },
  ];

  let active = $state(0);
  const current = $derived(stages[active]);
</script>

<div
  class="bg-white rounded-2xl border border-slate-200 p-6 sm:p-8 shadow-xs"
  role="region"
  aria-label="Alur pengiriman barang"
>
  <div class="flex flex-col sm:flex-row sm:items-end justify-between gap-4 mb-8">
    <div>
      <span class="font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF4D1C] font-semibold">
        Standar Operasional
      </span>
      <h2 class="text-2xl sm:text-3xl font-bold text-[#0A1628] tracking-[-0.025em] mt-1">
        4 Tahap Pengiriman Terukur
      </h2>
    </div>
    <div class="inline-flex items-center gap-2 px-3 py-1.5 rounded-lg bg-slate-50 border border-slate-200 text-xs font-mono font-semibold text-[#0A1628]">
      <span>TAHAP {current.num}</span>
      <span class="text-slate-400">/</span>
      <span class="text-slate-500">04</span>
    </div>
  </div>

  <!-- Connected Progress Rail (Desktop) -->
  <div class="hidden md:block relative mb-6 px-10">
    <div class="h-[2px] bg-slate-200 relative">
      <div
        class="h-full bg-[#FF4D1C] transition-all duration-300"
        style="width: {(active / (stages.length - 1)) * 100}%"
      ></div>
    </div>
  </div>

  <div class="grid sm:grid-cols-2 md:grid-cols-4 gap-3.5">
    {#each stages as st, i}
      {@const isCurrent = i === active}
      {@const passed = i <= active}
      <button
        type="button"
        onclick={() => (active = i)}
        class="group text-left rounded-xl p-4 sm:p-5 border transition-all duration-200 cursor-pointer flex flex-col justify-between {isCurrent
          ? 'bg-[#0A1628] text-white border-[#0A1628] shadow-md'
          : 'bg-slate-50/70 text-[#0A1628] border-slate-200 hover:bg-white hover:border-slate-300'}"
      >
        <div>
          <div class="flex items-center justify-between mb-4">
            <div
              class="w-9 h-9 rounded-lg flex items-center justify-center transition-colors {isCurrent
                ? 'bg-[#FF4D1C] text-white'
                : passed
                  ? 'bg-[#0A1628] text-white'
                  : 'bg-white text-[#0A1628] border border-slate-200'}"
            >
              <st.icon class="w-4 h-4" />
            </div>
            <span
              class="text-xs font-mono font-bold {isCurrent ? 'text-[#FF8C6B]' : 'text-slate-400'}"
            >
              {st.num}
            </span>
          </div>
          <h3 class="font-bold text-[15px] leading-snug">{st.title}</h3>
          <p class="text-xs mt-1.5 leading-relaxed {isCurrent ? 'text-slate-300' : 'text-slate-600'}">
            {st.short}
          </p>
        </div>

        <div class="mt-4 pt-3 border-t {isCurrent ? 'border-white/10' : 'border-slate-200'} flex items-center justify-between text-[11px] font-semibold">
          <span class={isCurrent ? 'text-[#FF8C6B]' : 'text-slate-500 group-hover:text-[#0A1628]'}>
            {isCurrent ? 'Sedang dipilih' : 'Lihat detail'}
          </span>
          <ArrowRight class="w-3.5 h-3.5 {isCurrent ? 'text-[#FF8C6B]' : 'text-slate-400'}" />
        </div>
      </button>
    {/each}
  </div>

  <!-- Active Stage Detail Strip -->
  <div class="mt-4 rounded-xl bg-slate-50 border border-slate-200 px-4 py-3 flex flex-col sm:flex-row sm:items-center justify-between gap-2">
    <div class="flex items-center gap-2.5 text-xs sm:text-sm text-[#0A1628]">
      <span class="px-2 py-0.5 rounded bg-[#FF4D1C] text-white font-mono text-[11px] font-bold shrink-0">
        {current.num}
      </span>
      <span class="font-medium">{current.detail}</span>
    </div>
  </div>
</div>
