<script lang="ts">
  import { onMount, type Snippet } from 'svelte';
  import {
    LayoutDashboard,
    Package,
    FileSpreadsheet,
    Wallet,
    BarChart3,
    MapPinned,
    Users,
    UserCog,
    Settings,
    LogOut,
    ExternalLink,
    Menu,
    X,
    ChevronDown,
    PanelLeftClose,
    PanelLeftOpen,
  } from '@lucide/svelte';
  import { api, type User } from '../lib/api';
  import { link, navigate, router } from '../lib/router.svelte';
  import BrandLogo from './BrandLogo.svelte';

  let {
    user,
    logoUrl = '',
    demo = false,
    onLogout,
    children,
  }: {
    user: User;
    logoUrl?: string;
    demo?: boolean;
    onLogout: () => void;
    children: Snippet;
  } = $props();
  let mobileMenu = $state(false);
  let collapsed = $state(false);
  let closedGroups = $state<Record<string, boolean>>({});

  const menuGroups = [
    {
      id: 'ops',
      label: 'Operasional',
      items: [
        { href: '/admin', label: 'Dashboard', icon: LayoutDashboard, exact: true, roles: ['admin', 'finance', 'operator'] },
        { href: '/admin/orders', label: 'Order & Resi', icon: Package, exact: false, roles: ['admin', 'finance', 'operator'] },
        { href: '/admin/customers', label: 'Pelanggan & Limit', icon: Users, exact: false, roles: ['admin', 'finance', 'operator'] },
      ],
    },
    {
      id: 'finance',
      label: 'Keuangan',
      items: [
        { href: '/admin/finance', label: 'Laporan Keuangan', icon: BarChart3, exact: false, roles: ['admin', 'finance'] },
        { href: '/admin/invoices', label: 'Invoice & Piutang', icon: FileSpreadsheet, exact: false, roles: ['admin', 'finance'] },
        { href: '/admin/expenses', label: 'Biaya Operasional', icon: Wallet, exact: false, roles: ['admin', 'finance'] },
      ],
    },
    {
      id: 'network',
      label: 'Jaringan & Tarif',
      items: [
        { href: '/admin/tariffs', label: 'Tarif, Cabang & Layanan', icon: MapPinned, exact: false, roles: ['admin'] },
      ],
    },
    {
      id: 'system',
      label: 'Sistem',
      items: [
        { href: '/admin/users', label: 'Pengguna & Staf', icon: UserCog, exact: false, roles: ['admin'] },
        { href: '/admin/settings', label: 'Profil Perusahaan', icon: Settings, exact: false, roles: ['admin'] },
      ],
    },
  ];

  const visibleGroups = $derived(
    menuGroups
      .map((g) => ({
        ...g,
        items: g.items.filter((i) => i.roles.includes(user.role)),
      }))
      .filter((g) => g.items.length > 0),
  );

  const activeTitle = $derived.by(() => {
    for (const g of visibleGroups) {
      for (const it of g.items) {
        if (isActive(it.href, it.exact)) return `${g.label} / ${it.label}`;
      }
    }
    return 'Admin Xpedisi';
  });

  function isActive(href: string, exact = false): boolean {
    if (exact) return router.path === href;
    return router.path === href || router.path.startsWith(href + '/');
  }

  function toggleGroup(id: string) {
    closedGroups = { ...closedGroups, [id]: !closedGroups[id] };
  }

  function toggleCollapse() {
    collapsed = !collapsed;
    try {
      localStorage.setItem('xpedisi_sidebar_collapsed', collapsed ? '1' : '0');
    } catch {
      // ignore
    }
  }

  async function handleLogout() {
    await api.post('/api/auth/logout');
    onLogout();
    navigate('/admin/login');
  }

  onMount(() => {
    try {
      collapsed = localStorage.getItem('xpedisi_sidebar_collapsed') === '1';
    } catch {
      // ignore
    }
  });
</script>

<div class="min-h-screen flex bg-[#F6F4EF] text-[#0D1321]">
  <!-- Obsidian Control Sidebar -->
  <aside
    class={`hidden lg:flex lg:flex-col lg:sticky lg:top-0 lg:h-screen bg-[#0D1321] text-slate-200 border-r border-slate-800 shrink-0 transition-all duration-200 no-print ${
      collapsed ? 'w-[76px]' : 'w-64'
    }`}
  >
    <div class="h-1.5 w-full cargo-stripe shrink-0"></div>
    <div class="h-16 px-4 flex items-center justify-between border-b border-slate-800/80 shrink-0">
      <div class="flex items-center gap-2.5 min-w-0">
        <BrandLogo size={36} {logoUrl} />
        {#if !collapsed}
          <div class="min-w-0">
            <div class="font-bold text-sm text-white font-display leading-tight truncate">Admin Xpedisi</div>
            <div class="text-[11px] text-slate-400 truncate">Operasional &amp; Keuangan</div>
          </div>
        {/if}
      </div>
      <button
        type="button"
        onclick={toggleCollapse}
        title={collapsed ? 'Perluas Sidebar' : 'Ciutkan Sidebar'}
        aria-label={collapsed ? 'Perluas Sidebar' : 'Ciutkan Sidebar'}
        class="p-1.5 rounded-lg text-slate-400 hover:bg-slate-800 hover:text-white shrink-0"
      >
        {#if collapsed}
          <PanelLeftOpen class="w-4 h-4" />
        {:else}
          <PanelLeftClose class="w-4 h-4" />
        {/if}
      </button>
    </div>

    <nav class="flex-1 px-2.5 py-4 space-y-4 overflow-y-auto no-scrollbar" aria-label="Menu Admin">
      {#each visibleGroups as group}
        <div class="space-y-1">
          {#if !collapsed}
            <button
              type="button"
              onclick={() => toggleGroup(group.id)}
              class="w-full px-2.5 py-1 flex items-center justify-between text-[10px] font-mono font-semibold uppercase tracking-widest text-slate-400 hover:text-white cursor-pointer"
            >
              <span>{group.label}</span>
              <ChevronDown class={`w-3 h-3 transition-transform ${closedGroups[group.id] ? '-rotate-90' : ''}`} />
            </button>
          {:else}
            <div class="mx-2 border-t border-slate-800 my-1"></div>
          {/if}

          {#if collapsed || !closedGroups[group.id]}
            <div class="space-y-0.5">
              {#each group.items as item}
                {@const active = isActive(item.href, item.exact)}
                <a
                  href={item.href}
                  onclick={(e) => link(e, item.href)}
                  title={collapsed ? item.label : undefined}
                  class={`flex items-center gap-2.5 px-3 py-2.5 rounded-xl text-xs font-semibold transition-all ${
                    collapsed ? 'justify-center px-0' : ''
                  } ${
                    active
                      ? 'bg-[#FF4D1C] text-white shadow-xs'
                      : 'text-slate-300 hover:bg-slate-900 hover:text-white'
                  }`}
                >
                  <item.icon class="w-4 h-4 shrink-0" />
                  {#if !collapsed}
                    <span class="truncate">{item.label}</span>
                  {/if}
                </a>
              {/each}
            </div>
          {/if}
        </div>
      {/each}
    </nav>

    <div class="p-3 border-t border-slate-800 space-y-2 shrink-0">
      <a
        href="/"
        onclick={(e) => link(e, '/')}
        title={collapsed ? 'Portal Publik' : undefined}
        class={`flex items-center px-3 py-2 rounded-xl text-xs font-mono font-medium text-slate-300 bg-slate-900 hover:bg-slate-800 ${
          collapsed ? 'justify-center px-0' : 'justify-between'
        }`}
      >
        {#if !collapsed}<span>PORTAL PUBLIK</span>{/if}
        <ExternalLink class="w-3.5 h-3.5 shrink-0" />
      </a>
      <button
        type="button"
        onclick={handleLogout}
        title={collapsed ? `Keluar (${user.name})` : undefined}
        class={`w-full flex items-center gap-2 px-3 py-2 rounded-xl text-xs font-medium text-rose-300 hover:bg-rose-950/50 transition-colors cursor-pointer ${
          collapsed ? 'justify-center px-0' : ''
        }`}
      >
        <LogOut class="w-4 h-4 shrink-0" />
        {#if !collapsed}<span class="truncate">Keluar ({user.name})</span>{/if}
      </button>
    </div>
  </aside>

  <!-- Main Workspace -->
  <div class="flex-1 flex flex-col min-w-0">
    <header class="sticky top-0 z-30 h-16 bg-white/95 backdrop-blur border-b border-[#DDD8CE] px-4 sm:px-6 flex items-center justify-between gap-4 no-print">
      <div class="flex items-center gap-3 min-w-0">
        <button
          type="button"
          class="lg:hidden p-2 rounded-lg text-[#0D1321] hover:bg-[#F6F4EF]"
          onclick={() => (mobileMenu = true)}
          aria-label="Menu"
        >
          <Menu class="w-5 h-5" />
        </button>
        <span class="text-xs font-mono font-semibold uppercase tracking-wider text-slate-500 truncate">
          {activeTitle}
        </span>
        {#if demo}
          <span class="hidden md:inline-flex px-2 py-0.5 rounded-full bg-amber-100 text-amber-900 border border-amber-300 text-[10px] font-mono font-bold uppercase">
            Demo • Reset 00:00 WIB
          </span>
        {/if}
      </div>

      <div class="flex items-center gap-3 shrink-0">
        <div class="text-right hidden sm:block">
          <div class="text-sm font-bold text-[#0D1321]">{user.name}</div>
          <div class="text-[10px] font-mono text-[#FF4D1C] font-semibold uppercase tracking-wider">{user.role}</div>
        </div>
        <button
          type="button"
          onclick={handleLogout}
          class="lg:hidden px-3 py-1.5 rounded-lg text-xs font-semibold bg-[#0D1321] text-white"
        >
          Keluar
        </button>
      </div>
    </header>

    <main class="flex-1 p-4 sm:p-6 lg:p-8 max-w-7xl w-full mx-auto">
      {@render children()}
    </main>
  </div>
</div>

<!-- Mobile Slide-Over Drawer -->
{#if mobileMenu}
  <div class="fixed inset-0 z-50 lg:hidden flex no-print">
    <button
      type="button"
      aria-label="Tutup Menu"
      onclick={() => (mobileMenu = false)}
      class="fixed inset-0 bg-black/50 backdrop-blur-xs"
    ></button>
    <aside class="relative w-72 max-w-[85vw] bg-[#0D1321] text-slate-200 flex flex-col h-full shadow-2xl">
      <div class="h-1.5 w-full cargo-stripe shrink-0"></div>
      <div class="h-16 px-4 flex items-center justify-between border-b border-slate-800">
        <div class="flex items-center gap-2.5">
          <BrandLogo size={34} {logoUrl} />
          <div>
            <div class="font-bold text-sm text-white font-display">Admin Xpedisi</div>
            <div class="text-[10px] font-mono text-[#FF4D1C] uppercase">{user.role}</div>
          </div>
        </div>
        <button type="button" onclick={() => (mobileMenu = false)} class="p-2 rounded-lg text-slate-400" aria-label="Tutup">
          <X class="w-5 h-5" />
        </button>
      </div>
      <nav class="flex-1 p-3 space-y-4 overflow-y-auto">
        {#each visibleGroups as group}
          <div class="space-y-1">
            <div class="px-2.5 text-[10px] font-mono font-semibold uppercase tracking-widest text-slate-400">
              {group.label}
            </div>
            {#each group.items as item}
              <a
                href={item.href}
                onclick={(e) => {
                  mobileMenu = false;
                  link(e, item.href);
                }}
                class={`flex items-center gap-2.5 px-3 py-2.5 rounded-xl text-xs font-semibold ${
                  isActive(item.href, item.exact) ? 'bg-[#FF4D1C] text-white' : 'text-slate-300 hover:bg-slate-900'
                }`}
              >
                <item.icon class="w-4 h-4 shrink-0" />
                <span>{item.label}</span>
              </a>
            {/each}
          </div>
        {/each}
      </nav>
    </aside>
  </div>
{/if}
