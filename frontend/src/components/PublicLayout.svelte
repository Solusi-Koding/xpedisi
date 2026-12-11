<script lang="ts">
  import type { Snippet } from 'svelte';
  import {
    Package,
    Calculator,
    Search,
    ShieldCheck,
    Menu,
    X,
    Phone,
    Mail,
    MapPin,
    ArrowUpRight,
    Clock,
  } from '@lucide/svelte';
  import { link, router } from '../lib/router.svelte';
  import type { CompanySetting } from '../lib/api';
  import BrandLogo from './BrandLogo.svelte';

  let {
    company = null,
    demo = false,
    children,
  }: {
    company?: CompanySetting | null;
    demo?: boolean;
    children: Snippet;
  } = $props();
  let mobileOpen = $state(false);

  const navItems = [
    { href: '/', label: 'Beranda' },
    { href: '/cek-tarif', label: 'Cek Tarif' },
    { href: '/tracking', label: 'Lacak Paket' },
  ];

  const popularRoutes = [
    { label: 'Jakarta → Surabaya', orig: 'JKT', dest: 'SBY' },
    { label: 'Jakarta → Bandung', orig: 'JKT', dest: 'BDG' },
    { label: 'Jakarta → Medan', orig: 'JKT', dest: 'MDN' },
    { label: 'Bandung → Yogyakarta', orig: 'BDG', dest: 'YOG' },
  ];

  const waHref = $derived.by(() => {
    const raw = (company?.whatsapp || '081190887766').replace(/[^0-9]/g, '');
    const intl = raw.startsWith('0') ? `62${raw.slice(1)}` : raw;
    return `https://wa.me/${intl}`;
  });
</script>

<div class="min-h-screen flex flex-col bg-white text-[#0A1628]">
  {#if demo}
    <div class="bg-[#FF4D1C] text-white text-center text-[11px] sm:text-xs font-semibold px-4 py-1.5 border-b border-black/10 no-print">
      Mode Demo — Data direset otomatis setiap pukul 00:00 WIB. Jangan unggah dokumen atau data asli.
    </div>
  {/if}
  <!-- Top Corporate Utility Bar (Desktop/Tablet only) -->
  <div class="hidden sm:block bg-[#0A1628] text-slate-300 text-[11px] border-b border-white/10 no-print">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 h-8 flex items-center justify-between gap-4">
      <div class="flex items-center gap-2.5 truncate">
        <span class="inline-flex items-center gap-1.5 font-mono uppercase tracking-[0.12em] text-emerald-400 font-semibold shrink-0">
          <span class="w-1.5 h-1.5 rounded-full bg-emerald-400"></span>
          Layanan Aktif
        </span>
        <span class="text-white/20 hidden sm:inline">|</span>
        <span class="truncate text-slate-300 hidden sm:inline">
          Pengiriman Kargo &amp; Paket Harian Jawa – Sumatera
        </span>
      </div>

      <div class="flex items-center gap-5 shrink-0">
        <span class="hidden md:inline-flex items-center gap-1.5 text-slate-400">
          <Clock class="w-3 h-3 text-[#FF8C6B]" />
          Senin–Sabtu 08.00–20.00 WIB
        </span>
        <a
          href={waHref}
          target="_blank"
          rel="noopener noreferrer"
          class="inline-flex items-center gap-1 font-mono font-semibold text-white hover:text-[#FF8C6B] transition-colors"
        >
          <span>CS WA: {company?.whatsapp || '0811-9088-7766'}</span>
          <ArrowUpRight class="w-3 h-3 text-[#FF4D1C]" />
        </a>
      </div>
    </div>
  </div>

  <!-- Crisp White Corporate Header -->
  <header class="sticky top-0 z-40 border-b border-slate-200/90 bg-white/95 backdrop-blur-md no-print">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 h-16 flex items-center justify-between gap-6">
      <a
        href="/"
        onclick={(e) => {
          mobileOpen = false;
          link(e, '/');
        }}
        class="flex items-center gap-3 group shrink-0"
      >
        <BrandLogo size={40} logoUrl={company?.logo_url || ''} />
        <div>
          <div class="text-[15px] font-bold tracking-tight text-[#0A1628] leading-none font-display">
            {company?.company_name || 'Nusantara Xpedisi'}
          </div>
          <div class="text-[10px] font-mono uppercase tracking-[0.14em] text-slate-500 mt-1">
            Logistics &amp; Cargo Network
          </div>
        </div>
      </a>

      <nav class="hidden md:flex items-center gap-8" aria-label="Navigasi utama">
        {#each navItems as item}
          {@const active = router.path === item.href || (item.href !== '/' && router.path.startsWith(item.href))}
          <a
            href={item.href}
            onclick={(e) => link(e, item.href)}
            class="relative py-5 text-sm font-semibold transition-colors {active
              ? 'text-[#0A1628]'
              : 'text-slate-500 hover:text-[#0A1628]'}"
          >
            {item.label}
            {#if active}
              <span class="absolute left-0 right-0 bottom-0 h-[2.5px] bg-[#FF4D1C]"></span>
            {/if}
          </a>
        {/each}
      </nav>

      <div class="hidden md:flex items-center gap-2.5 shrink-0">
        <a
          href="/tracking"
          onclick={(e) => link(e, '/tracking')}
          class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl text-xs font-semibold text-slate-700 hover:text-[#0A1628] border border-slate-200 hover:border-slate-400 bg-white transition-colors"
        >
          <Search class="w-3.5 h-3.5 text-[#FF4D1C]" />
          Lacak Paket
        </a>
        <a
          href="/cek-tarif"
          onclick={(e) => link(e, '/cek-tarif')}
          class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl text-xs font-bold bg-[#FF4D1C] text-white hover:bg-[#D9380D] active:scale-[0.99] transition-all shadow-xs"
        >
          <Calculator class="w-3.5 h-3.5" />
          Hitung Ongkir
        </a>
      </div>

      <button
        type="button"
        class="md:hidden p-2 rounded-xl text-[#0A1628] hover:bg-slate-100 transition-colors"
        onclick={() => (mobileOpen = !mobileOpen)}
        aria-label="Menu"
      >
        {#if mobileOpen}
          <X class="w-5 h-5" />
        {:else}
          <Menu class="w-5 h-5" />
        {/if}
      </button>
    </div>

    {#if mobileOpen}
      <div class="md:hidden border-t border-slate-200 bg-white px-4 py-4 space-y-1.5 shadow-lg">
        {#each navItems as item}
          {@const active = router.path === item.href || (item.href !== '/' && router.path.startsWith(item.href))}
          <a
            href={item.href}
            onclick={(e) => {
              mobileOpen = false;
              link(e, item.href);
            }}
            class="flex items-center justify-between px-3.5 py-2.5 rounded-xl text-sm font-semibold {active
              ? 'bg-[#0A1628] text-white'
              : 'text-slate-700 hover:bg-slate-50'}"
          >
            <span>{item.label}</span>
            {#if active}
              <span class="w-1.5 h-1.5 rounded-full bg-[#FF4D1C]"></span>
            {/if}
          </a>
        {/each}
        <div class="pt-2 border-t border-slate-100 grid grid-cols-2 gap-2">
          <a
            href="/cek-tarif"
            onclick={(e) => {
              mobileOpen = false;
              link(e, '/cek-tarif');
            }}
            class="px-3 py-2.5 rounded-xl text-xs font-bold bg-[#FF4D1C] text-white text-center"
          >
            Hitung Ongkir
          </a>
          <a
            href="/admin"
            onclick={(e) => {
              mobileOpen = false;
              link(e, '/admin');
            }}
            class="px-3 py-2.5 rounded-xl text-xs font-semibold border border-slate-200 text-[#0A1628] text-center"
          >
            Portal Staf
          </a>
        </div>
      </div>
    {/if}
  </header>

  <main class="flex-1">
    {@render children()}
  </main>

  <footer class="bg-[#0A1628] text-slate-300 no-print">
    <div class="h-1 w-full bg-[#FF4D1C]"></div>
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-14 grid grid-cols-1 md:grid-cols-12 gap-10">
      <div class="md:col-span-4 space-y-4">
        <div class="flex items-center gap-3">
          <BrandLogo size={40} logoUrl={company?.logo_url || ''} />
          <div>
            <span class="text-lg font-bold text-white font-display block leading-tight">
              {company?.company_name || 'Nusantara Xpedisi'}
            </span>
            <span class="text-[10px] font-mono uppercase tracking-[0.14em] text-slate-400">
              Corporate Freight &amp; Cargo
            </span>
          </div>
        </div>
        <p class="text-sm text-slate-400 leading-relaxed max-w-sm">
          {company?.description || 'Sahabat pengiriman Anda untuk paket harian hingga kargo antar kota dengan tarif jujur, aman, dan terpantau.'}
        </p>
      </div>

      <div class="md:col-span-2">
        <h3 class="text-[11px] font-mono font-semibold text-slate-400 uppercase tracking-[0.14em] mb-4">
          Navigasi
        </h3>
        <ul class="space-y-2.5 text-sm">
          <li>
            <a href="/" onclick={(e) => link(e, '/')} class="hover:text-white transition-colors">
              Beranda &amp; Jaringan
            </a>
          </li>
          <li>
            <a
              href="/cek-tarif"
              onclick={(e) => link(e, '/cek-tarif')}
              class="hover:text-white transition-colors inline-flex items-center gap-1.5"
            >
              <Calculator class="w-3.5 h-3.5 text-[#FF8C6B]" /> Cek Ongkir
            </a>
          </li>
          <li>
            <a
              href="/tracking"
              onclick={(e) => link(e, '/tracking')}
              class="hover:text-white transition-colors inline-flex items-center gap-1.5"
            >
              <Search class="w-3.5 h-3.5 text-[#FF8C6B]" /> Lacak Resi
            </a>
          </li>
          <li>
            <a href="/admin" onclick={(e) => link(e, '/admin')} class="hover:text-white transition-colors text-slate-400">
              Portal Staf
            </a>
          </li>
        </ul>
      </div>

      <div class="md:col-span-3">
        <h3 class="text-[11px] font-mono font-semibold text-slate-400 uppercase tracking-[0.14em] mb-4">
          Koridor Populer
        </h3>
        <ul class="space-y-2.5 text-sm">
          {#each popularRoutes as route}
            <li>
              <a
                href="/cek-tarif"
                onclick={(e) => link(e, '/cek-tarif')}
                class="group inline-flex items-center gap-2 text-slate-300 hover:text-[#FF8C6B] transition-colors"
              >
                <span class="font-mono text-[10px] px-1.5 py-0.5 rounded bg-white/5 border border-white/10 text-slate-400 group-hover:border-[#FF4D1C]/40 group-hover:text-[#FF8C6B]">
                  {route.orig}–{route.dest}
                </span>
                <span>{route.label}</span>
              </a>
            </li>
          {/each}
        </ul>
      </div>

      <div class="md:col-span-3">
        <h3 class="text-[11px] font-mono font-semibold text-slate-400 uppercase tracking-[0.14em] mb-4">
          Kantor Pusat
        </h3>
        <ul class="space-y-3 text-sm text-slate-400">
          <li class="flex items-start gap-2.5">
            <MapPin class="w-4 h-4 text-[#FF8C6B] shrink-0 mt-0.5" />
            <span>{company?.address || 'Jl. Logistik Raya No. 88, Jakarta Timur'}</span>
          </li>
          <li class="flex items-center gap-2.5">
            <Phone class="w-4 h-4 text-[#FF8C6B] shrink-0" />
            <span>{company?.phone || '(021) 5088-9900'} &bull; WA {company?.whatsapp || '0811-9088-7766'}</span>
          </li>
          <li class="flex items-center gap-2.5">
            <Mail class="w-4 h-4 text-[#FF8C6B] shrink-0" />
            <span>{company?.email || 'cs@nusantaraxpedisi.id'}</span>
          </li>
        </ul>
      </div>
    </div>

    <div class="border-t border-white/10">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-5 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs text-slate-500">
        <span>
          &copy; {new Date().getFullYear()} {company?.company_name || 'PT Nusantara Xpedisi Mandiri'}. Seluruh hak cipta dilindungi.
        </span>
        <span class="font-mono text-[10px] uppercase tracking-[0.14em] text-slate-500">
          XPEDISI // IDN FREIGHT NETWORK
        </span>
      </div>
    </div>
  </footer>
</div>
