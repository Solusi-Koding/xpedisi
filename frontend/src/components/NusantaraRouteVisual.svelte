<script lang="ts">
  import { MapPin, ArrowRight, Truck } from '@lucide/svelte';
  import type { Branch } from '../lib/api';
  import { navigate } from '../lib/router.svelte';
  import {
    HUB_COORDS,
    IDN_PATH,
    NEIGHBOR_PATH,
    ROUTE_JAVA_NORTH,
    ROUTE_JAVA_SOUTH,
    ROUTE_SMG_YOG,
    ROUTE_SUMATRA,
  } from '../lib/indonesiaMapData';

  let { branches = [] }: { branches: Branch[] } = $props();

  interface HubNode {
    code: keyof typeof HUB_COORDS;
    city: string;
    dx: number;
    dy: number;
    anchor: 'start' | 'middle' | 'end';
    schedule: string;
    highlight: string;
  }

  const nodes: HubNode[] = [
    { code: 'MDN', city: 'Medan', dx: 11, dy: 4, anchor: 'start', schedule: 'Berangkat tiap hari 17.00 WIB', highlight: 'Jalur Trans-Sumatera menuju Jakarta & Jawa' },
    { code: 'JKT', city: 'Jakarta', dx: -10, dy: -11, anchor: 'end', schedule: 'Keberangkatan tiap 6 jam & malam', highlight: 'Pusat sortir utama seluruh Jawa & Sumatera' },
    { code: 'BDG', city: 'Bandung', dx: -11, dy: 14, anchor: 'end', schedule: 'Shuttle harian pagi & malam', highlight: 'Melayani konveksi, UMKM, & industri Jabar' },
    { code: 'SMG', city: 'Semarang', dx: 0, dy: -13, anchor: 'middle', schedule: 'Transit & distribusi Pantura harian', highlight: 'Penghubung jalur cepat Jabar ke Jatim' },
    { code: 'YOG', city: 'Yogyakarta', dx: 0, dy: 18, anchor: 'middle', schedule: 'Berangkat harian pagi & sore', highlight: 'Jangkauan DIY, Solo, & Jateng selatan' },
    { code: 'SBY', city: 'Surabaya', dx: 11, dy: -7, anchor: 'start', schedule: 'Berangkat tiap hari 19.00 WIB', highlight: 'Pusat distribusi Jatim & kargo antar pulau' },
  ];

  let activeCode = $state<keyof typeof HUB_COORDS>('JKT');
  const activeNode = $derived(nodes.find((n) => n.code === activeCode) || nodes[1]);
  const activeBranch = $derived(branches.find((b) => b.code === activeCode));

  function checkFromCity() {
    const orig = branches.find((b) => b.code === activeCode);
    const dest = branches.find((b) => b.code !== activeCode);
    if (orig && dest) {
      navigate(`/cek-tarif?orig=${orig.id}&dest=${dest.id}`);
    } else {
      navigate('/cek-tarif');
    }
  }
</script>

<div class="grid lg:grid-cols-12 gap-8 lg:gap-10 items-center text-white">
  <!-- Left: Editorial Hub Selector -->
  <div class="lg:col-span-5 space-y-6">
    <div>
      <div class="inline-flex items-center gap-2 font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF8C6B] font-semibold">
        <span class="w-2 h-2 rounded-full bg-emerald-400"></span>
        <span>Jaringan Jalur Nusantara</span>
      </div>
      <h2 class="text-3xl sm:text-4xl font-bold tracking-[-0.03em] text-white mt-2">
        Koneksi Langsung Antar {branches.length || 6} Cabang Utama
      </h2>
      <p class="text-sm text-slate-300 mt-2.5 leading-relaxed">
        Pilih kota di daftar atau langsung pada peta untuk melihat jadwal keberangkatan harian dan simulasi tarif.
      </p>
    </div>

    <!-- Interactive Hub List -->
    <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-2 gap-2">
      {#each nodes as node}
        {@const selected = node.code === activeCode}
        <button
          type="button"
          onclick={() => (activeCode = node.code)}
          class="text-left px-3.5 py-2.5 rounded-xl border transition-all cursor-pointer flex items-center justify-between gap-2 {selected
            ? 'bg-[#FF4D1C] border-[#FF4D1C] text-white shadow-md'
            : 'bg-white/[0.04] border-white/10 text-slate-200 hover:bg-white/[0.08] hover:border-white/25'}"
        >
          <div class="min-w-0">
            <div class="font-mono text-[10px] font-bold opacity-80">{node.code}</div>
            <div class="font-bold text-sm truncate">{node.city}</div>
          </div>
          <span class="w-2 h-2 rounded-full shrink-0 {selected ? 'bg-white' : 'bg-white/25'}"></span>
        </button>
      {/each}
    </div>

    <!-- Active Hub Detail Card -->
    <div class="rounded-2xl bg-white/[0.05] border border-white/12 p-4 sm:p-5 space-y-3">
      <div class="flex items-start justify-between gap-3">
        <div>
          <div class="flex items-center gap-2">
            <MapPin class="w-4 h-4 text-[#FF4D1C] shrink-0" />
            <span class="font-bold text-base text-white">
              {activeBranch?.name || `Cabang ${activeNode.city}`}
            </span>
          </div>
          {#if activeBranch?.address}
            <div class="text-xs text-slate-400 mt-1">{activeBranch.address}</div>
          {/if}
        </div>
        {#if activeBranch?.is_hub}
          <span class="px-2 py-0.5 rounded bg-[#FF4D1C]/20 text-[#FF8C6B] font-mono text-[10px] font-bold uppercase shrink-0">
            Hub Utama
          </span>
        {/if}
      </div>

      <div class="text-xs text-slate-300">{activeNode.highlight}</div>

      <div class="pt-3 border-t border-white/10 flex flex-wrap items-center justify-between gap-3">
        <div class="text-xs text-emerald-400 font-medium flex items-center gap-1.5">
          <Truck class="w-3.5 h-3.5" /> {activeNode.schedule}
        </div>
        <button
          type="button"
          onclick={checkFromCity}
          class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-white text-[#0A1628] hover:bg-[#FF4D1C] hover:text-white text-xs font-bold cursor-pointer transition-colors"
        >
          <span>Ongkir dari {activeNode.city}</span>
          <ArrowRight class="w-3.5 h-3.5" />
        </button>
      </div>
    </div>
  </div>

  <!-- Right: Large Integrated Map Canvas -->
  <div class="lg:col-span-7">
    <div class="rounded-2xl bg-[#07101F] border border-white/12 p-3 sm:p-4 shadow-2xl">
      <div class="flex items-center justify-between px-2 pb-2.5 text-[11px] font-mono text-slate-400">
        <span>CORRIDOR MAP // SUMATERA – JAWA</span>
        <span class="text-[#FF8C6B] font-semibold">ACTIVE HUB: {activeCode}</span>
      </div>

      <svg viewBox="0 0 640 350" class="w-full h-auto select-none rounded-xl bg-[#050C18] border border-white/10">
        <defs>
          <radialGradient id="oceanGlow" cx="50%" cy="62%" r="60%">
            <stop offset="0%" stop-color="#172A4E" stop-opacity="0.55" />
            <stop offset="100%" stop-color="#050C18" stop-opacity="0" />
          </radialGradient>
          <radialGradient id="hubGlow" cx="50%" cy="50%" r="50%">
            <stop offset="0%" stop-color="#FF4D1C" stop-opacity="0.6" />
            <stop offset="100%" stop-color="#FF4D1C" stop-opacity="0" />
          </radialGradient>
          <path id="pathSumatra" d={ROUTE_SUMATRA} />
          <path id="pathJavaN" d={ROUTE_JAVA_NORTH} />
          <path id="pathJavaS" d={ROUTE_JAVA_SOUTH} />
          <path id="pathSmgYog" d={ROUTE_SMG_YOG} />
        </defs>

        <rect x="0" y="0" width="640" height="350" fill="url(#oceanGlow)" />
        <g stroke="#13203B" stroke-width="0.8" stroke-dasharray="2 4">
          <line x1="141" y1="0" x2="141" y2="350" />
          <line x1="269" y1="0" x2="269" y2="350" />
          <line x1="397" y1="0" x2="397" y2="350" />
          <line x1="525" y1="0" x2="525" y2="350" />
          <line x1="0" y1="141" x2="640" y2="141" />
          <line x1="0" y1="272" x2="640" y2="272" />
        </g>

        <path d={NEIGHBOR_PATH} fill="#0D1629" stroke="#1E2C4A" stroke-width="0.9" />
        <path d={IDN_PATH} fill="#182848" stroke="#375182" stroke-width="1.2" stroke-linejoin="round" />

        <g class="fill-slate-400/75 text-[8px] font-mono" style="font-family: var(--font-mono)">
          <text x="145" y="13">100° BT</text>
          <text x="273" y="13">105° BT</text>
          <text x="401" y="13">110° BT</text>
          <text x="529" y="13">115° BT</text>
          <text x="8" y="137">0° Khatulistiwa</text>
        </g>

        <!-- Base Corridors -->
        <use href="#pathSumatra" fill="none" stroke="#334155" stroke-width="2.4" stroke-linecap="round" />
        <use href="#pathJavaN" fill="none" stroke="#334155" stroke-width="2.4" stroke-linecap="round" />
        <use href="#pathJavaS" fill="none" stroke="#334155" stroke-width="2" stroke-linecap="round" />
        <use href="#pathSmgYog" fill="none" stroke="#334155" stroke-width="2" stroke-linecap="round" />

        <!-- Animated Corridors -->
        <use
          href="#pathSumatra"
          fill="none"
          stroke="#FF6B42"
          stroke-width="2.2"
          stroke-dasharray="6 10"
          stroke-linecap="round"
          class="animate-route-dash"
        />
        <use
          href="#pathJavaN"
          fill="none"
          stroke="#FF4D1C"
          stroke-width="2.5"
          stroke-dasharray="6 10"
          stroke-linecap="round"
          class="animate-route-dash"
        />
        <use
          href="#pathJavaS"
          fill="none"
          stroke="#38BDF8"
          stroke-width="2"
          stroke-dasharray="5 9"
          stroke-linecap="round"
          class="animate-route-dash"
        />
        <use
          href="#pathSmgYog"
          fill="none"
          stroke="#34D399"
          stroke-width="2"
          stroke-dasharray="4 8"
          stroke-linecap="round"
          class="animate-route-dash"
        />

        <!-- Moving Cargo Dots -->
        <g>
          <circle r="4.5" fill="#FF4D1C" opacity="0.35">
            <animateMotion dur="7s" repeatCount="indefinite" rotate="auto">
              <mpath href="#pathSumatra" />
            </animateMotion>
          </circle>
          <circle r="3.2" fill="#FFF" stroke="#FF4D1C" stroke-width="1.5">
            <animateMotion dur="7s" repeatCount="indefinite" rotate="auto">
              <mpath href="#pathSumatra" />
            </animateMotion>
          </circle>
        </g>

        <g>
          <circle r="4.5" fill="#FF4D1C" opacity="0.35">
            <animateMotion dur="4.5s" repeatCount="indefinite" rotate="auto">
              <mpath href="#pathJavaN" />
            </animateMotion>
          </circle>
          <circle r="3.2" fill="#FFF" stroke="#FF4D1C" stroke-width="1.5">
            <animateMotion dur="4.5s" repeatCount="indefinite" rotate="auto">
              <mpath href="#pathJavaN" />
            </animateMotion>
          </circle>
        </g>

        <g>
          <circle r="3" fill="#38BDF8" stroke="#050C18" stroke-width="1">
            <animateMotion dur="5.2s" repeatCount="indefinite" rotate="auto">
              <mpath href="#pathJavaS" />
            </animateMotion>
          </circle>
        </g>

        <!-- City Hubs -->
        {#each nodes as node}
          {@const [x, y] = HUB_COORDS[node.code]}
          {@const selected = node.code === activeCode}
          <g
            role="button"
            tabindex="0"
            onclick={() => (activeCode = node.code)}
            onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && (activeCode = node.code)}
            class="cursor-pointer"
          >
            {#if selected}
              <circle cx={x} cy={y} r="22" fill="url(#hubGlow)" />
              <circle cx={x} cy={y} r="10" fill="none" stroke="#FF4D1C" stroke-width="1.5" class="animate-pulse-ring" />
            {/if}
            <circle
              cx={x}
              cy={y}
              r={selected ? 6.8 : 4.8}
              fill={selected ? '#FF4D1C' : '#F8FAFC'}
              stroke="#050C18"
              stroke-width="2"
            />
            <text
              x={x + node.dx}
              y={y + node.dy}
              text-anchor={node.anchor}
              class="text-[11px] font-bold {selected ? 'fill-[#FF8C6B]' : 'fill-slate-100'}"
              style="font-family: var(--font-sans); paint-order: stroke; stroke: #050C18; stroke-width: 3px;"
            >
              {node.city}
            </text>
          </g>
        {/each}
      </svg>
    </div>
  </div>
</div>
