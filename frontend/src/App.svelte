<script lang="ts">
  import { onMount } from 'svelte';
  import { api, type CompanySetting, type User } from './lib/api';
  import { navigate, router } from './lib/router.svelte';

  import PublicLayout from './components/PublicLayout.svelte';
  import AdminLayout from './components/AdminLayout.svelte';

  import HomePage from './pages/public/HomePage.svelte';
  import CekTarifPage from './pages/public/CekTarifPage.svelte';
  import TrackingPage from './pages/public/TrackingPage.svelte';

  import LoginPage from './pages/admin/LoginPage.svelte';
  import DashboardPage from './pages/admin/DashboardPage.svelte';
  import OrdersPage from './pages/admin/OrdersPage.svelte';
  import InvoicesPage from './pages/admin/InvoicesPage.svelte';
  import ExpensesPage from './pages/admin/ExpensesPage.svelte';
  import FinancePage from './pages/admin/FinancePage.svelte';
  import TariffsPage from './pages/admin/TariffsPage.svelte';
  import CustomersPage from './pages/admin/CustomersPage.svelte';
  import UsersPage from './pages/admin/UsersPage.svelte';
  import SettingsPage from './pages/admin/SettingsPage.svelte';

  let company = $state<CompanySetting | null>(null);
  let demoMode = $state(false);
  let user = $state<User | null>(null);
  let authChecked = $state(false);

  const isAdminRoute = $derived(router.path === '/admin' || router.path.startsWith('/admin/'));
  const isLoginRoute = $derived(router.path === '/admin/login');
  const trackingResiParam = $derived.by(() => {
    if (router.path.startsWith('/tracking/')) {
      return decodeURIComponent(router.path.slice('/tracking/'.length));
    }
    return '';
  });

  async function checkAuth() {
    try {
      const res = await api.get<{ user: User }>('/api/auth/me');
      user = res.user;
    } catch {
      user = null;
    } finally {
      authChecked = true;
    }
  }

  onMount(async () => {
    checkAuth();
    try {
      const prof = await api.get<{ company: CompanySetting; demo?: boolean }>('/api/public/profile');
      company = prof.company;
      demoMode = Boolean(prof.demo);
    } catch {
      // ignore on boot
    }
  });

  $effect(() => {
    if (typeof document !== 'undefined') {
      const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]');
      if (link) {
        link.href = company?.logo_url || '/favicon.svg';
      }
    }
    if (authChecked && isAdminRoute && !isLoginRoute && !user) {
      navigate('/admin/login', true);
    } else if (authChecked && isLoginRoute && user) {
      navigate('/admin', true);
    }
  });
</script>

{#if isLoginRoute}
  <LoginPage logoUrl={company?.logo_url || ''} onLogin={(u) => (user = u)} />
{:else if isAdminRoute}
  {#if !authChecked}
    <div class="min-h-screen flex items-center justify-center bg-slate-100 text-sm text-slate-500">
      Memeriksa sesi admin...
    </div>
  {:else if user}
    <AdminLayout {user} logoUrl={company?.logo_url || ''} demo={demoMode} onLogout={() => (user = null)}>
      {#if router.path === '/admin'}
        <DashboardPage />
      {:else if router.path === '/admin/orders'}
        <OrdersPage />
      {:else if router.path === '/admin/invoices'}
        <InvoicesPage />
      {:else if router.path === '/admin/expenses'}
        <ExpensesPage />
      {:else if router.path === '/admin/finance'}
        <FinancePage />
      {:else if router.path === '/admin/tariffs'}
        <TariffsPage />
      {:else if router.path === '/admin/customers'}
        <CustomersPage />
      {:else if router.path === '/admin/users'}
        <UsersPage />
      {:else if router.path === '/admin/settings'}
        <SettingsPage onSettingsUpdated={(s) => (company = s)} />
      {:else}
        <DashboardPage />
      {/if}
    </AdminLayout>
  {/if}
{:else}
  <PublicLayout {company} demo={demoMode}>
    {#if router.path === '/cek-tarif'}
      <CekTarifPage {company} />
    {:else if router.path === '/tracking' || router.path.startsWith('/tracking/')}
      <TrackingPage initialResi={trackingResiParam} />
    {:else}
      <HomePage onCompanyLoaded={(c) => (company = c)} />
    {/if}
  </PublicLayout>
{/if}
