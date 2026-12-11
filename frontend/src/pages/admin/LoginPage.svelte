<script lang="ts">
  import { Lock, Mail, ArrowLeft } from '@lucide/svelte';
  import { api, type User } from '../../lib/api';
  import { link, navigate } from '../../lib/router.svelte';
  import BrandLogo from '../../components/BrandLogo.svelte';

  let { logoUrl = '', onLogin }: { logoUrl?: string; onLogin: (u: User) => void } = $props();

  let email = $state('admin@xpedisi.id');
  let password = $state('password');
  let loading = $state(false);
  let errorMsg = $state('');

  async function submit(e: Event) {
    e.preventDefault();
    loading = true;
    errorMsg = '';
    try {
      const res = await api.post<{ user: User }>('/api/auth/login', {
        email,
        password,
        remember: true,
      });
      onLogin(res.user);
      navigate('/admin');
    } catch (err: any) {
      errorMsg = err?.message || 'Login gagal. Periksa email dan kata sandi.';
    } finally {
      loading = false;
    }
  }
</script>

<div class="min-h-screen bg-[#0D1321] bg-dark-grid flex items-center justify-center p-4">
  <div class="w-full max-w-md bg-[#F6F4EF] rounded-2xl shadow-2xl border border-slate-700 overflow-hidden">
    <div class="h-1.5 w-full cargo-stripe"></div>

    <div class="p-8 space-y-6">
      <div class="flex items-center gap-3">
        <BrandLogo size={44} {logoUrl} />
        <div>
          <h1 class="text-xl font-bold text-[#0D1321] font-display">Portal Admin Xpedisi</h1>
          <p class="text-xs font-mono text-slate-500">OPERASIONAL &bull; INVOICE &bull; KEUANGAN</p>
        </div>
      </div>

      <form onsubmit={submit} class="space-y-4">
        <div>
          <label class="block text-xs font-mono font-semibold text-slate-700 mb-1.5" for="email">EMAIL PETUGAS</label>
          <div class="relative">
            <Mail class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
            <input
              id="email"
              type="email"
              required
              bind:value={email}
              class="w-full pl-10 pr-4 py-2.5 rounded-xl bg-white border border-[#D4CFC4] text-sm focus:border-[#0D1321] focus:outline-none"
            />
          </div>
        </div>

        <div>
          <label class="block text-xs font-mono font-semibold text-slate-700 mb-1.5" for="pass">KATA SANDI</label>
          <div class="relative">
            <Lock class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
            <input
              id="pass"
              type="password"
              required
              bind:value={password}
              class="w-full pl-10 pr-4 py-2.5 rounded-xl bg-white border border-[#D4CFC4] text-sm focus:border-[#0D1321] focus:outline-none"
            />
          </div>
        </div>

        {#if errorMsg}
          <div class="rounded-xl bg-rose-50 border border-rose-200 px-3.5 py-2.5 text-xs font-medium text-rose-700">
            {errorMsg}
          </div>
        {/if}

        <button
          type="submit"
          disabled={loading}
          class="w-full py-3 rounded-xl bg-[#0D1321] hover:bg-slate-800 disabled:opacity-60 text-white font-semibold text-sm transition-colors cursor-pointer"
        >
          {loading ? 'Memverifikasi...' : 'Masuk ke Dashboard'}
        </button>
      </form>

      <div class="rounded-xl bg-white border border-[#DDD8CE] p-3.5 text-xs text-slate-600 space-y-1 font-mono">
        <div class="font-bold text-[#0D1321]">AKUN DEMO:</div>
        <div>Admin &nbsp;&nbsp;: admin@xpedisi.id / password</div>
        <div>Keuangan: finance@xpedisi.id / password</div>
      </div>

      <div class="pt-1 text-center">
        <a href="/" onclick={(e) => link(e, '/')} class="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-600 hover:text-[#FF4D1C]">
          <ArrowLeft class="w-3.5 h-3.5" /> Kembali ke Halaman Publik
        </a>
      </div>
    </div>
  </div>
</div>
