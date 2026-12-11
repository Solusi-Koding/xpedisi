<script lang="ts">
  import { onMount } from 'svelte';
  import { Plus, Search, Trash2, X } from '@lucide/svelte';
  import { api, type Branch, type ServiceType } from '../../lib/api';
  import { formatIDR } from '../../lib/format';
  import Pagination, { type PageMeta } from '../../components/Pagination.svelte';

  let tab = $state<'tariffs' | 'branches' | 'services'>('tariffs');
  let tariffs = $state<any[]>([]);
  let tariffMeta = $state<PageMeta>({ page: 1, per_page: 15, total: 0, last_page: 1 });
  let tariffSearch = $state('');
  let filterOrig = $state('');
  let filterDest = $state('');
  let branches = $state<Branch[]>([]);
  let services = $state<ServiceType[]>([]);
  let loading = $state(true);

  // Tariff modal
  let showTariffModal = $state(false);
  let editingTariffId = $state<number | null>(null);
  let tariffForm = $state({ origin_branch_id: 0, destination_branch_id: 0, service_type_id: 0, base_price: 15000, price_per_kg: 12000, min_weight_kg: 1, estimated_days: '2-3 Hari', is_active: true });

  // Branch modal
  let showBranchModal = $state(false);
  let editingBranchId = $state<number | null>(null);
  let branchForm = $state({ code: '', name: '', city: '', province: '', address: '', phone: '', is_hub: false, is_active: true });

  // Service modal
  let showServiceModal = $state(false);
  let editingServiceId = $state<number | null>(null);
  let serviceForm = $state({ code: '', name: '', description: '', sla_days_min: 1, sla_days_max: 3, volumetric_divisor: 6000, is_active: true });

  let errMsg = $state('');

  async function loadAll(page = 1, perPage = tariffMeta.per_page) {
    loading = true;
    try {
      const params = new URLSearchParams({ page: String(page), per_page: String(perPage) });
      if (tariffSearch.trim()) params.set('search', tariffSearch.trim());
      if (filterOrig) params.set('origin_branch_id', filterOrig);
      if (filterDest) params.set('destination_branch_id', filterDest);
      const [tRes, bRes, sRes] = await Promise.all([
        api.get<{ tariffs: any[]; meta: PageMeta }>(`/api/admin/tariffs?${params.toString()}`),
        api.get<{ branches: Branch[] }>('/api/admin/branches'),
        api.get<{ services: ServiceType[] }>('/api/admin/services'),
      ]);
      tariffs = tRes.tariffs || [];
      tariffMeta = tRes.meta || tariffMeta;
      branches = bRes.branches || [];
      services = sRes.services || [];
    } finally {
      loading = false;
    }
  }

  onMount(() => loadAll(1));

  function openNewTariff() {
    editingTariffId = null;
    errMsg = '';
    tariffForm = {
      origin_branch_id: branches[0]?.id || 0,
      destination_branch_id: branches[1]?.id || 0,
      service_type_id: services[0]?.id || 0,
      base_price: 15000,
      price_per_kg: 12000,
      min_weight_kg: 1,
      estimated_days: '2-3 Hari',
      is_active: true,
    };
    showTariffModal = true;
  }

  function openEditTariff(t: any) {
    editingTariffId = t.id;
    errMsg = '';
    tariffForm = { ...t };
    showTariffModal = true;
  }

  async function saveTariff(e: Event) {
    e.preventDefault();
    errMsg = '';
    try {
      const payload = {
        ...tariffForm,
        origin_branch_id: Number(tariffForm.origin_branch_id),
        destination_branch_id: Number(tariffForm.destination_branch_id),
        service_type_id: Number(tariffForm.service_type_id),
        base_price: Number(tariffForm.base_price),
        price_per_kg: Number(tariffForm.price_per_kg),
        min_weight_kg: Number(tariffForm.min_weight_kg),
      };
      if (editingTariffId) await api.put(`/api/admin/tariffs/${editingTariffId}`, payload);
      else await api.post('/api/admin/tariffs', payload);
      showTariffModal = false;
      await loadAll();
    } catch (err: any) {
      errMsg = err?.message || 'Gagal menyimpan tarif.';
    }
  }

  async function deleteTariff(id: number) {
    if (!confirm('Hapus tarif rute ini?')) return;
    await api.del(`/api/admin/tariffs/${id}`);
    await loadAll();
  }

  function openNewBranch() {
    editingBranchId = null;
    errMsg = '';
    branchForm = { code: '', name: '', city: '', province: '', address: '', phone: '', is_hub: false, is_active: true };
    showBranchModal = true;
  }

  function openEditBranch(b: Branch) {
    editingBranchId = b.id;
    errMsg = '';
    branchForm = { ...b };
    showBranchModal = true;
  }

  async function saveBranch(e: Event) {
    e.preventDefault();
    errMsg = '';
    try {
      if (editingBranchId) await api.put(`/api/admin/branches/${editingBranchId}`, branchForm);
      else await api.post('/api/admin/branches', branchForm);
      showBranchModal = false;
      await loadAll();
    } catch (err: any) {
      errMsg = err?.message || 'Gagal menyimpan cabang.';
    }
  }

  async function deleteBranch(b: Branch) {
    if (!confirm(`Hapus cabang ${b.name}?`)) return;
    try {
      await api.del(`/api/admin/branches/${b.id}`);
      await loadAll(tariffMeta.page);
    } catch (err: any) {
      alert(err?.message || 'Gagal menghapus cabang.');
    }
  }

  function openNewService() {
    editingServiceId = null;
    errMsg = '';
    serviceForm = { code: '', name: '', description: '', sla_days_min: 1, sla_days_max: 3, volumetric_divisor: 6000, is_active: true };
    showServiceModal = true;
  }

  function openEditService(s: ServiceType) {
    editingServiceId = s.id;
    errMsg = '';
    serviceForm = { ...s };
    showServiceModal = true;
  }

  async function saveService(e: Event) {
    e.preventDefault();
    errMsg = '';
    try {
      const payload = {
        ...serviceForm,
        sla_days_min: Number(serviceForm.sla_days_min),
        sla_days_max: Number(serviceForm.sla_days_max),
        volumetric_divisor: Number(serviceForm.volumetric_divisor),
      };
      if (editingServiceId) await api.put(`/api/admin/services/${editingServiceId}`, payload);
      else await api.post('/api/admin/services', payload);
      showServiceModal = false;
      await loadAll();
    } catch (err: any) {
      errMsg = err?.message || 'Gagal menyimpan layanan.';
    }
  }
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <h1 class="text-2xl font-extrabold text-slate-900">Tarif, Cabang & Layanan</h1>
      <p class="text-sm text-slate-500 mt-0.5">Master data rute tarif yang digunakan pada halaman Cek Tarif publik dan pembuatan Order.</p>
    </div>
    <div>
      {#if tab === 'tariffs'}
        <button type="button" onclick={openNewTariff} class="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-xl bg-orange-600 text-white text-sm font-semibold cursor-pointer">
          <Plus class="w-4 h-4" /> Tambah Tarif Rute
        </button>
      {:else if tab === 'branches'}
        <button type="button" onclick={openNewBranch} class="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-xl bg-orange-600 text-white text-sm font-semibold cursor-pointer">
          <Plus class="w-4 h-4" /> Tambah Cabang
        </button>
      {:else}
        <button type="button" onclick={openNewService} class="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-xl bg-orange-600 text-white text-sm font-semibold cursor-pointer">
          <Plus class="w-4 h-4" /> Tambah Layanan
        </button>
      {/if}
    </div>
  </div>

  <div class="flex gap-2 border-b border-slate-200 pb-2">
    <button type="button" onclick={() => (tab = 'tariffs')} class="px-4 py-2 rounded-xl text-sm font-semibold cursor-pointer {tab === 'tariffs' ? 'bg-[#0D1321] text-white' : 'bg-white border border-[#DDD8CE] text-slate-600'}">
      Matriks Tarif ({tariffMeta.total})
    </button>
    <button type="button" onclick={() => (tab = 'branches')} class="px-4 py-2 rounded-xl text-sm font-semibold cursor-pointer {tab === 'branches' ? 'bg-slate-900 text-white' : 'bg-white border border-slate-200 text-slate-600'}">
      Cabang & Hub ({branches.length})
    </button>
    <button type="button" onclick={() => (tab = 'services')} class="px-4 py-2 rounded-xl text-sm font-semibold cursor-pointer {tab === 'services' ? 'bg-slate-900 text-white' : 'bg-white border border-slate-200 text-slate-600'}">
      Jenis Layanan ({services.length})
    </button>
  </div>

  {#if loading}
    <div class="bg-white rounded-2xl border border-slate-200 p-8 text-sm text-slate-500">Memuat master data...</div>
  {:else if tab === 'tariffs'}
    <div class="bg-white rounded-2xl border border-[#DDD8CE] p-4 flex flex-wrap gap-3 items-center">
      <div class="relative flex-1 min-w-[200px]">
        <Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
        <input type="text" bind:value={tariffSearch} onkeydown={(e) => e.key === 'Enter' && loadAll(1)} placeholder="Cari kota, kode cabang, layanan..." class="w-full pl-9 pr-3 py-2 rounded-xl border border-[#D4CFC4] text-sm" />
      </div>
      <select bind:value={filterOrig} onchange={() => loadAll(1)} class="rounded-xl border border-[#D4CFC4] px-3 py-2 text-xs bg-white">
        <option value="">Semua Asal</option>
        {#each branches as b}<option value={String(b.id)}>{b.city} ({b.code})</option>{/each}
      </select>
      <select bind:value={filterDest} onchange={() => loadAll(1)} class="rounded-xl border border-[#D4CFC4] px-3 py-2 text-xs bg-white">
        <option value="">Semua Tujuan</option>
        {#each branches as b}<option value={String(b.id)}>{b.city} ({b.code})</option>{/each}
      </select>
      <button type="button" onclick={() => loadAll(1)} class="px-4 py-2 rounded-xl bg-[#0D1321] text-white text-xs font-semibold cursor-pointer">Filter</button>
    </div>

    <div class="bg-white rounded-2xl border border-[#DDD8CE] shadow-xs overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="bg-[#F6F4EF] text-[11px] font-mono text-slate-500 uppercase border-b border-[#DDD8CE]">
            <tr>
              <th class="text-left px-4 py-3">Rute Asal &rarr; Tujuan</th>
              <th class="text-left px-4 py-3">Layanan</th>
              <th class="text-right px-4 py-3">Min. Berat</th>
              <th class="text-right px-4 py-3">Harga Dasar</th>
              <th class="text-right px-4 py-3">Per Kg Berikutnya</th>
              <th class="text-left px-4 py-3">SLA</th>
              <th class="text-right px-4 py-3">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[#EFECE6]">
            {#each tariffs as t}
              <tr class="hover:bg-[#F6F4EF]/50">
                <td class="px-4 py-3 font-semibold text-[#0D1321]">{t.origin_city} ({t.origin_branch_code}) &rarr; {t.destination_city} ({t.destination_branch_code})</td>
                <td class="px-4 py-3"><span class="px-2 py-0.5 rounded bg-[#0D1321] text-white font-mono text-xs font-bold">{t.service_code}</span> {t.service_name}</td>
                <td class="px-4 py-3 text-right font-mono">{t.min_weight_kg} kg</td>
                <td class="px-4 py-3 text-right font-mono font-semibold">{formatIDR(t.base_price)}</td>
                <td class="px-4 py-3 text-right font-mono font-semibold">{formatIDR(t.price_per_kg)}</td>
                <td class="px-4 py-3 text-xs font-mono text-slate-600">{t.estimated_days}</td>
                <td class="px-4 py-3 text-right space-x-2">
                  <button type="button" onclick={() => openEditTariff(t)} class="text-xs font-semibold text-[#FF4D1C] cursor-pointer">Edit</button>
                  <button type="button" onclick={() => deleteTariff(t.id)} class="p-1 text-rose-600 cursor-pointer"><Trash2 class="w-4 h-4 inline" /></button>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
      <Pagination meta={tariffMeta} onChange={(p, pp) => loadAll(p, pp)} />
    </div>
  {:else if tab === 'branches'}
    <div class="grid sm:grid-cols-2 lg:grid-cols-3 gap-4">
      {#each branches as b}
        <div class="bg-white rounded-2xl border border-slate-200 p-5 flex flex-col justify-between">
          <div>
            <div class="flex items-center justify-between">
              <span class="px-2.5 py-0.5 rounded bg-slate-900 text-white text-xs font-bold">{b.code}</span>
              <span class="text-xs font-semibold {b.is_active ? 'text-emerald-700' : 'text-slate-400'}">{b.is_active ? 'Aktif' : 'Nonaktif'}</span>
            </div>
            <h3 class="font-bold text-slate-900 mt-2">{b.name}</h3>
            <div class="text-xs text-slate-500">{b.city}, {b.province}</div>
            <p class="text-xs text-slate-600 mt-2">{b.address}</p>
          </div>
          <div class="mt-4 pt-3 border-t border-slate-100 flex justify-between items-center text-xs">
            <span class="text-slate-500">{b.phone}</span>
            <div class="space-x-3">
              <button type="button" onclick={() => openEditBranch(b)} class="font-semibold text-orange-600 cursor-pointer">Edit</button>
              <button type="button" onclick={() => deleteBranch(b)} class="font-semibold text-rose-600 cursor-pointer">Hapus</button>
            </div>
          </div>
        </div>
      {/each}
    </div>
  {:else}
    <div class="grid md:grid-cols-3 gap-4">
      {#each services as s}
        <div class="bg-white rounded-2xl border border-slate-200 p-5 flex flex-col justify-between">
          <div>
            <div class="flex justify-between items-center">
              <span class="px-2.5 py-0.5 rounded bg-slate-900 text-white text-xs font-bold">{s.code}</span>
              <span class="text-xs text-slate-500">SLA {s.sla_days_min}-{s.sla_days_max} Hari</span>
            </div>
            <h3 class="font-bold text-slate-900 mt-2">{s.name}</h3>
            <p class="text-xs text-slate-600 mt-1">{s.description}</p>
          </div>
          <div class="mt-4 pt-3 border-t border-slate-100 flex justify-between items-center text-xs">
            <span>Divisor: /{s.volumetric_divisor}</span>
            <button type="button" onclick={() => openEditService(s)} class="font-semibold text-orange-600 cursor-pointer">Edit</button>
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>

{#if showTariffModal}
  <div class="fixed inset-0 z-50 bg-slate-950/60 flex items-center justify-center p-4">
    <div class="bg-white rounded-2xl shadow-2xl w-full max-w-lg p-6 space-y-4">
      <div class="flex justify-between items-center border-b border-slate-200 pb-3">
        <h2 class="font-bold text-lg">{editingTariffId ? 'Edit Tarif Rute' : 'Tambah Tarif Rute'}</h2>
        <button type="button" onclick={() => (showTariffModal = false)} class="cursor-pointer"><X class="w-5 h-5" /></button>
      </div>
      <form onsubmit={saveTariff} class="space-y-3 text-sm">
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-semibold mb-1" for="tf_o">Asal</label>
            <select id="tf_o" bind:value={tariffForm.origin_branch_id} class="w-full rounded-xl border border-slate-300 px-3 py-2">
              {#each branches as b}<option value={b.id}>{b.city} ({b.code})</option>{/each}
            </select>
          </div>
          <div>
            <label class="block text-xs font-semibold mb-1" for="tf_d">Tujuan</label>
            <select id="tf_d" bind:value={tariffForm.destination_branch_id} class="w-full rounded-xl border border-slate-300 px-3 py-2">
              {#each branches as b}<option value={b.id}>{b.city} ({b.code})</option>{/each}
            </select>
          </div>
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-semibold mb-1" for="tf_s">Layanan</label>
            <select id="tf_s" bind:value={tariffForm.service_type_id} class="w-full rounded-xl border border-slate-300 px-3 py-2">
              {#each services as s}<option value={s.id}>{s.name}</option>{/each}
            </select>
          </div>
          <div>
            <label class="block text-xs font-semibold mb-1" for="tf_sla">Estimasi SLA</label>
            <input id="tf_sla" type="text" required bind:value={tariffForm.estimated_days} class="w-full rounded-xl border border-slate-300 px-3 py-2" />
          </div>
        </div>
        <div class="grid grid-cols-3 gap-3">
          <div>
            <label class="block text-xs font-semibold mb-1" for="tf_min">Min Kg</label>
            <input id="tf_min" type="number" min="1" bind:value={tariffForm.min_weight_kg} class="w-full rounded-xl border border-slate-300 px-3 py-2" />
          </div>
          <div>
            <label class="block text-xs font-semibold mb-1" for="tf_base">Harga Dasar</label>
            <input id="tf_base" type="number" min="0" bind:value={tariffForm.base_price} class="w-full rounded-xl border border-slate-300 px-3 py-2" />
          </div>
          <div>
            <label class="block text-xs font-semibold mb-1" for="tf_kg">Per Kg Tambah</label>
            <input id="tf_kg" type="number" min="0" bind:value={tariffForm.price_per_kg} class="w-full rounded-xl border border-slate-300 px-3 py-2" />
          </div>
        </div>
        {#if errMsg}<div class="text-xs text-rose-700">{errMsg}</div>{/if}
        <div class="flex justify-end gap-2 pt-2">
          <button type="button" onclick={() => (showTariffModal = false)} class="px-4 py-2 rounded-xl border border-slate-300 cursor-pointer">Batal</button>
          <button type="submit" class="px-5 py-2 rounded-xl bg-orange-600 text-white font-semibold cursor-pointer">Simpan</button>
        </div>
      </form>
    </div>
  </div>
{/if}

{#if showBranchModal}
  <div class="fixed inset-0 z-50 bg-slate-950/60 flex items-center justify-center p-4">
    <div class="bg-white rounded-2xl shadow-2xl w-full max-w-lg p-6 space-y-4">
      <div class="flex justify-between items-center border-b border-slate-200 pb-3">
        <h2 class="font-bold text-lg">{editingBranchId ? 'Edit Cabang' : 'Tambah Cabang'}</h2>
        <button type="button" onclick={() => (showBranchModal = false)} class="cursor-pointer"><X class="w-5 h-5" /></button>
      </div>
      <form onsubmit={saveBranch} class="space-y-3 text-sm">
        <div class="grid grid-cols-3 gap-3">
          <input type="text" required placeholder="Kode (JKT)" bind:value={branchForm.code} class="rounded-xl border border-slate-300 px-3 py-2 uppercase" />
          <input type="text" required placeholder="Nama Cabang" bind:value={branchForm.name} class="col-span-2 rounded-xl border border-slate-300 px-3 py-2" />
        </div>
        <div class="grid grid-cols-2 gap-3">
          <input type="text" required placeholder="Kota" bind:value={branchForm.city} class="rounded-xl border border-slate-300 px-3 py-2" />
          <input type="text" required placeholder="Provinsi" bind:value={branchForm.province} class="rounded-xl border border-slate-300 px-3 py-2" />
        </div>
        <input type="text" placeholder="Alamat Lengkap" bind:value={branchForm.address} class="w-full rounded-xl border border-slate-300 px-3 py-2" />
        <input type="text" placeholder="Telepon" bind:value={branchForm.phone} class="w-full rounded-xl border border-slate-300 px-3 py-2" />
        <div class="flex gap-5 text-xs">
          <label class="inline-flex items-center gap-1.5"><input type="checkbox" bind:checked={branchForm.is_hub} /> Hub Utama</label>
          <label class="inline-flex items-center gap-1.5"><input type="checkbox" bind:checked={branchForm.is_active} /> Aktif</label>
        </div>
        {#if errMsg}<div class="text-xs text-rose-700">{errMsg}</div>{/if}
        <div class="flex justify-end gap-2 pt-2">
          <button type="button" onclick={() => (showBranchModal = false)} class="px-4 py-2 rounded-xl border border-slate-300 cursor-pointer">Batal</button>
          <button type="submit" class="px-5 py-2 rounded-xl bg-orange-600 text-white font-semibold cursor-pointer">Simpan</button>
        </div>
      </form>
    </div>
  </div>
{/if}

{#if showServiceModal}
  <div class="fixed inset-0 z-50 bg-slate-950/60 flex items-center justify-center p-4">
    <div class="bg-white rounded-2xl shadow-2xl w-full max-w-lg p-6 space-y-4">
      <div class="flex justify-between items-center border-b border-slate-200 pb-3">
        <h2 class="font-bold text-lg">{editingServiceId ? 'Edit Layanan' : 'Tambah Layanan'}</h2>
        <button type="button" onclick={() => (showServiceModal = false)} class="cursor-pointer"><X class="w-5 h-5" /></button>
      </div>
      <form onsubmit={saveService} class="space-y-3 text-sm">
        <div class="grid grid-cols-3 gap-3">
          <input type="text" required placeholder="Kode (REG)" bind:value={serviceForm.code} class="rounded-xl border border-slate-300 px-3 py-2 uppercase" />
          <input type="text" required placeholder="Nama Layanan" bind:value={serviceForm.name} class="col-span-2 rounded-xl border border-slate-300 px-3 py-2" />
        </div>
        <textarea rows="2" placeholder="Deskripsi layanan" bind:value={serviceForm.description} class="w-full rounded-xl border border-slate-300 px-3 py-2"></textarea>
        <div class="grid grid-cols-3 gap-3">
          <div><label class="text-xs" for="sv_min">SLA Min (Hari)</label><input id="sv_min" type="number" min="1" bind:value={serviceForm.sla_days_min} class="w-full rounded-xl border border-slate-300 px-3 py-2" /></div>
          <div><label class="text-xs" for="sv_max">SLA Max (Hari)</label><input id="sv_max" type="number" min="1" bind:value={serviceForm.sla_days_max} class="w-full rounded-xl border border-slate-300 px-3 py-2" /></div>
          <div><label class="text-xs" for="sv_div">Divisor Vol</label><input id="sv_div" type="number" min="1000" bind:value={serviceForm.volumetric_divisor} class="w-full rounded-xl border border-slate-300 px-3 py-2" /></div>
        </div>
        {#if errMsg}<div class="text-xs text-rose-700">{errMsg}</div>{/if}
        <div class="flex justify-end gap-2 pt-2">
          <button type="button" onclick={() => (showServiceModal = false)} class="px-4 py-2 rounded-xl border border-slate-300 cursor-pointer">Batal</button>
          <button type="submit" class="px-5 py-2 rounded-xl bg-orange-600 text-white font-semibold cursor-pointer">Simpan</button>
        </div>
      </form>
    </div>
  </div>
{/if}
