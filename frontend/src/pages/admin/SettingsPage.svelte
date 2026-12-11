<script lang="ts">
  import { onMount } from 'svelte';
  import { Save, UploadCloud, Trash2 } from '@lucide/svelte';
  import { api, type CompanySetting } from '../../lib/api';
  import BrandLogo from '../../components/BrandLogo.svelte';

  let { onSettingsUpdated }: { onSettingsUpdated?: (c: CompanySetting) => void } = $props();

  let form = $state<CompanySetting | null>(null);
  let saving = $state(false);
  let uploadingLogo = $state(false);
  let message = $state('');

  onMount(async () => {
    const res = await api.get<{ settings: CompanySetting }>('/api/admin/settings');
    form = res.settings;
  });

  async function uploadLogo(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;
    uploadingLogo = true;
    message = '';
    try {
      const res = await api.upload<{ settings: CompanySetting }>('/api/admin/settings/logo', file);
      form = res.settings;
      onSettingsUpdated?.(res.settings);
      message = 'Logo kustom berhasil diunggah dan aktif.';
    } catch (err: any) {
      message = err?.message || 'Gagal mengunggah logo.';
    } finally {
      uploadingLogo = false;
      input.value = '';
    }
  }

  async function deleteLogo() {
    uploadingLogo = true;
    message = '';
    try {
      const res = await api.del<{ settings: CompanySetting }>('/api/admin/settings/logo');
      form = res.settings;
      onSettingsUpdated?.(res.settings);
      message = 'Logo dikembalikan ke ikon default Nusantara Xpedisi.';
    } catch (err: any) {
      message = err?.message || 'Gagal menghapus logo.';
    } finally {
      uploadingLogo = false;
    }
  }

  async function toggleLogoInDocs() {
    if (!form) return;
    const next = !form.logo_in_docs;
    form.logo_in_docs = next;
    saving = true;
    message = '';
    try {
      const res = await api.put<{ settings: CompanySetting }>('/api/admin/settings', {
        ...form,
        volumetric_divisor: Number(form.volumetric_divisor),
      });
      form = res.settings;
      onSettingsUpdated?.(res.settings);
      message = res.settings.logo_in_docs
        ? 'Logo diaktifkan pada seluruh dokumen cetak & PDF.'
        : 'Logo disembunyikan dari dokumen cetak & PDF.';
    } catch (err: any) {
      form.logo_in_docs = !next;
      message = err?.message || 'Gagal memperbarui opsi logo dokumen.';
    } finally {
      saving = false;
    }
  }

  async function submit(e: Event) {
    e.preventDefault();
    if (!form) return;
    saving = true;
    message = '';
    try {
      const res = await api.put<{ settings: CompanySetting }>('/api/admin/settings', {
        ...form,
        volumetric_divisor: Number(form.volumetric_divisor),
      });
      form = res.settings;
      onSettingsUpdated?.(res.settings);
      message = 'Pengaturan perusahaan berhasil disimpan.';
    } catch (err: any) {
      message = err?.message || 'Gagal menyimpan pengaturan.';
    } finally {
      saving = false;
    }
  }
</script>

<div class="space-y-6">
  <div>
    <h1 class="text-2xl font-extrabold text-slate-900">Profil Perusahaan & Pengaturan Sistem</h1>
    <p class="text-sm text-slate-500 mt-0.5">Informasi ini tampil di halaman Company Profile publik serta kop dokumen Resi dan Invoice.</p>
  </div>

  {#if form}
    <div class="bg-white rounded-2xl border border-slate-200 shadow-sm p-6 space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div class="flex items-center gap-4">
          <BrandLogo size={56} logoUrl={form.logo_url || ''} />
          <div>
            <div class="font-display font-bold text-base text-[#0D1321]">Logo &amp; Favicon Aplikasi</div>
            <div class="text-xs text-slate-500">
              {form.logo_url ? 'Menggunakan logo kustom yang diunggah.' : 'Menggunakan logo & favicon default Nusantara Xpedisi.'}
            </div>
          </div>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <label class="px-4 py-2 rounded-xl bg-[#0D1321] hover:bg-slate-800 text-white text-xs font-bold inline-flex items-center gap-1.5 cursor-pointer">
            <UploadCloud class="w-4 h-4 text-[#FF4D1C]" />
            <span>{uploadingLogo ? 'Memproses…' : 'Upload Logo Baru'}</span>
            <input type="file" accept="image/png,image/jpeg,image/webp,image/svg+xml" class="hidden" onchange={uploadLogo} />
          </label>
          {#if form.logo_url}
            <button
              type="button"
              disabled={uploadingLogo}
              onclick={deleteLogo}
              class="px-3.5 py-2 rounded-xl border border-red-200 text-red-700 hover:bg-red-50 text-xs font-bold inline-flex items-center gap-1.5 cursor-pointer"
            >
              <Trash2 class="w-4 h-4" /> Hapus (Pakai Default)
            </button>
          {/if}
        </div>
      </div>

      <div class="pt-3 border-t border-slate-100 flex flex-wrap items-center justify-between gap-3">
        <label class="inline-flex items-start gap-2.5 cursor-pointer select-none">
          <input
            type="checkbox"
            checked={Boolean(form.logo_in_docs)}
            disabled={saving}
            onchange={toggleLogoInDocs}
            class="mt-0.5 h-4 w-4 rounded border-slate-300 text-[#FF4D1C] focus:ring-[#FF4D1C]"
          />
          <span>
            <span class="block text-xs font-bold text-[#0D1321]">Terapkan logo di semua dokumen cetak &amp; PDF</span>
            <span class="block text-[11px] text-slate-500">
              Tampilkan logo (upload PNG/JPG disarankan untuk PDF, atau ikon default) di kop Label Thermal, Surat Jalan A5, Invoice, &amp; Laporan.
            </span>
          </span>
        </label>
      </div>
    </div>

    <form onsubmit={submit} class="bg-white rounded-2xl border border-slate-200 shadow-sm p-6 space-y-5">
      <div class="grid sm:grid-cols-2 gap-4">
        <div>
          <label class="block text-xs font-semibold text-slate-700 mb-1" for="s_name">Nama Perusahaan</label>
          <input id="s_name" type="text" required bind:value={form.company_name} class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm" />
        </div>
        <div>
          <label class="block text-xs font-semibold text-slate-700 mb-1" for="s_tag">Tagline Hero</label>
          <input id="s_tag" type="text" required bind:value={form.tagline} class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm" />
        </div>
      </div>

      <div>
        <label class="block text-xs font-semibold text-slate-700 mb-1" for="s_desc">Deskripsi Perusahaan</label>
        <textarea id="s_desc" rows="3" bind:value={form.description} class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm"></textarea>
      </div>

      <div class="grid sm:grid-cols-2 gap-4">
        <div>
          <label class="block text-xs font-semibold text-slate-700 mb-1" for="s_addr">Alamat Kantor Pusat</label>
          <input id="s_addr" type="text" bind:value={form.address} class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm" />
        </div>
        <div>
          <label class="block text-xs font-semibold text-slate-700 mb-1" for="s_city">Kota</label>
          <input id="s_city" type="text" bind:value={form.city} class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm" />
        </div>
      </div>

      <div class="grid sm:grid-cols-3 gap-4">
        <div>
          <label class="block text-xs font-semibold text-slate-700 mb-1" for="s_ph">Telepon</label>
          <input id="s_ph" type="text" bind:value={form.phone} class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm" />
        </div>
        <div>
          <label class="block text-xs font-semibold text-slate-700 mb-1" for="s_wa">WhatsApp CS</label>
          <input id="s_wa" type="text" bind:value={form.whatsapp} class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm" />
        </div>
        <div>
          <label class="block text-xs font-semibold text-slate-700 mb-1" for="s_em">Email</label>
          <input id="s_em" type="email" bind:value={form.email} class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm" />
        </div>
      </div>

      <div class="border-t border-slate-200 pt-4 grid sm:grid-cols-3 gap-4">
        <div>
          <label class="block text-xs font-semibold text-slate-700 mb-1" for="s_bn">Bank Rekening Invoice</label>
          <input id="s_bn" type="text" bind:value={form.bank_name} class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm" />
        </div>
        <div>
          <label class="block text-xs font-semibold text-slate-700 mb-1" for="s_ba">Nomor Rekening</label>
          <input id="s_ba" type="text" bind:value={form.bank_account_number} class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm" />
        </div>
        <div>
          <label class="block text-xs font-semibold text-slate-700 mb-1" for="s_bh">Atas Nama</label>
          <input id="s_bh" type="text" bind:value={form.bank_account_holder} class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm" />
        </div>
      </div>

      <div class="grid sm:grid-cols-3 gap-4">
        <div>
          <label class="block text-xs font-semibold text-slate-700 mb-1" for="s_rp">Prefix No. Resi</label>
          <input id="s_rp" type="text" required bind:value={form.resi_prefix} class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm uppercase" />
        </div>
        <div>
          <label class="block text-xs font-semibold text-slate-700 mb-1" for="s_ip">Prefix Invoice</label>
          <input id="s_ip" type="text" required bind:value={form.invoice_prefix} class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm uppercase" />
        </div>
        <div>
          <label class="block text-xs font-semibold text-slate-700 mb-1" for="s_vd">Pembagi Volumetrik Default</label>
          <input id="s_vd" type="number" min="1000" bind:value={form.volumetric_divisor} class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm" />
        </div>
      </div>

      {#if message}
        <div class="rounded-xl bg-emerald-50 border border-emerald-200 px-4 py-2.5 text-sm text-emerald-800">{message}</div>
      {/if}

      <div class="flex justify-end">
        <button type="submit" disabled={saving} class="inline-flex items-center gap-2 px-6 py-2.5 rounded-xl bg-orange-600 hover:bg-orange-500 text-white text-sm font-semibold cursor-pointer">
          <Save class="w-4 h-4" />
          <span>{saving ? 'Menyimpan...' : 'Simpan Pengaturan'}</span>
        </button>
      </div>
    </form>
  {/if}
</div>
