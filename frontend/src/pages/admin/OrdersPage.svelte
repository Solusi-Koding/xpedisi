<script lang="ts">
  import { onMount } from 'svelte';
  import { Plus, Search, Eye, Printer, Truck, CreditCard, Trash2, Edit3, CheckSquare, X } from '@lucide/svelte';
  import { api, type Branch, type ServiceType } from '../../lib/api';
  import { formatDateTime, formatIDR, formatWeight, PAYMENT_METHOD_LABELS } from '../../lib/format';
  import StatusBadge from '../../components/StatusBadge.svelte';
  import Pagination, { type PageMeta } from '../../components/Pagination.svelte';
  import PdfPreviewModal from '../../components/PdfPreviewModal.svelte';

  let shipments = $state<any[]>([]);
  let meta = $state<PageMeta>({ page: 1, per_page: 15, total: 0, last_page: 1 });
  let branches = $state<Branch[]>([]);
  let services = $state<ServiceType[]>([]);
  let customers = $state<any[]>([]);

  let search = $state('');
  let statusFilter = $state('');
  let paymentFilter = $state('');
  let originFilter = $state('');
  let dateFrom = $state('');
  let dateTo = $state('');
  let loading = $state(true);

  // Bulk selection & actions
  let selectedIds = $state<number[]>([]);
  let showBulkModal = $state(false);
  let bulkForm = $state({ branch_id: 0, status: 'in_transit', location: '', description: '' });
  let bulkSaving = $state(false);
  let bulkError = $state('');

  // Create Modal
  let showCreate = $state(false);
  let creating = $state(false);
  let createError = $state('');
  let quoteInfo = $state('');
  let form = $state({
    customer_id: 0,
    origin_branch_id: 0,
    destination_branch_id: 0,
    service_type_id: 0,
    sender_name: '',
    sender_phone: '',
    sender_address: '',
    receiver_name: '',
    receiver_phone: '',
    receiver_address: '',
    item_description: '',
    colly_count: 1,
    actual_weight_kg: 1,
    length_cm: 0,
    width_cm: 0,
    height_cm: 0,
    shipping_cost: 0,
    insurance_cost: 0,
    packing_cost: 0,
    discount_amount: 0,
    payment_method: 'cash',
    mark_paid: true,
    reference_no: '',
    notes: '',
  });

  // Edit Modal
  let showEdit = $state(false);
  let editId = $state<number | null>(null);
  let editLockedPricing = $state(false);
  let editForm = $state({
    sender_name: '',
    sender_phone: '',
    sender_address: '',
    receiver_name: '',
    receiver_phone: '',
    receiver_address: '',
    item_description: '',
    colly_count: 1,
    insurance_cost: 0,
    packing_cost: 0,
    discount_amount: 0,
    notes: '',
  });
  let editError = $state('');

  // Detail Drawer/Modal
  let selectedDetail = $state<{ shipment: any; trackings: any[]; payments: any[] } | null>(null);
  let trackingForm = $state({ branch_id: 0, status: 'in_transit', location: '', description: '', received_by: '' });
  let payForm = $state({ amount: 0, method: 'cash', reference_no: '', notes: '' });
  let detailBusy = $state(false);
  let detailMsg = $state('');

  // Dedicated PDF Modal
  let pdfOpen = $state(false);
  let pdfTitle = $state('');
  let pdfShipmentId = $state<number | null>(null);
  let pdfFormat = $state<'label' | 'a5'>('label');
  let pdfBatchUrl = $state('');

  const pdfUrl = $derived.by(() => {
    if (pdfBatchUrl) return pdfBatchUrl;
    if (pdfShipmentId) return `/api/admin/shipments/${pdfShipmentId}/pdf?format=${pdfFormat}`;
    return '';
  });

  async function loadMaster() {
    const [bRes, sRes, cRes] = await Promise.all([
      api.get<{ branches: Branch[] }>('/api/admin/branches'),
      api.get<{ services: ServiceType[] }>('/api/admin/services'),
      api.get<{ customers: any[] }>('/api/admin/customers?all=1'),
    ]);
    branches = bRes.branches || [];
    services = sRes.services || [];
    customers = cRes.customers || [];

    if (branches.length >= 2) {
      form.origin_branch_id = branches[0].id;
      form.destination_branch_id = branches[1].id;
      bulkForm.branch_id = branches[0].id;
      bulkForm.location = branches[0].name;
    }
    if (services.length > 0) {
      form.service_type_id = services[0].id;
    }
  }

  async function loadShipments(page = 1, perPage = meta.per_page) {
    loading = true;
    try {
      const params = new URLSearchParams({ page: String(page), per_page: String(perPage) });
      if (search.trim()) params.set('search', search.trim());
      if (statusFilter) params.set('status', statusFilter);
      if (paymentFilter) params.set('payment_status', paymentFilter);
      if (originFilter) params.set('origin_branch_id', originFilter);
      if (dateFrom) params.set('date_from', dateFrom);
      if (dateTo) params.set('date_to', dateTo);
      const res = await api.get<{ shipments: any[]; meta: PageMeta }>(`/api/admin/shipments?${params.toString()}`);
      shipments = res.shipments || [];
      meta = res.meta || meta;
      selectedIds = [];
    } finally {
      loading = false;
    }
  }

  onMount(async () => {
    await Promise.all([loadMaster(), loadShipments(1)]);
  });

  function toggleSelect(id: number) {
    if (selectedIds.includes(id)) selectedIds = selectedIds.filter((x) => x !== id);
    else selectedIds = [...selectedIds, id];
  }

  function toggleSelectAll() {
    if (selectedIds.length === shipments.length && shipments.length > 0) {
      selectedIds = [];
    } else {
      selectedIds = shipments.map((s) => s.id);
    }
  }

  function openSinglePdf(s: any, format: 'label' | 'a5' = 'label') {
    pdfBatchUrl = '';
    pdfShipmentId = s.id;
    pdfFormat = format;
    pdfTitle = `Cetak Resi ${s.tracking_number}`;
    pdfOpen = true;
  }

  function openBatchLabelsPdf() {
    if (selectedIds.length === 0) return;
    pdfShipmentId = null;
    pdfBatchUrl = `/api/admin/shipments/labels-pdf?ids=${selectedIds.join(',')}&format=label`;
    pdfTitle = `Cetak Label Thermal Massal (${selectedIds.length} Resi)`;
    pdfOpen = true;
  }

  async function submitBulkTracking(e: Event) {
    e.preventDefault();
    bulkSaving = true;
    bulkError = '';
    try {
      await api.post('/api/admin/shipments/bulk-tracking', {
        shipment_ids: selectedIds,
        branch_id: bulkForm.branch_id > 0 ? Number(bulkForm.branch_id) : null,
        status: bulkForm.status,
        location: bulkForm.location,
        description: bulkForm.description,
      });
      showBulkModal = false;
      await loadShipments(meta.page);
    } catch (err: any) {
      bulkError = err?.message || 'Gagal memperbarui status massal.';
    } finally {
      bulkSaving = false;
    }
  }

  async function recalcTariff() {
    if (!form.origin_branch_id || !form.destination_branch_id || form.origin_branch_id === form.destination_branch_id || !form.service_type_id || form.actual_weight_kg <= 0) {
      return;
    }
    try {
      const res = await api.post<{ quotes: any[] }>('/api/public/tariffs/check', {
        origin_branch_id: Number(form.origin_branch_id),
        destination_branch_id: Number(form.destination_branch_id),
        service_type_id: Number(form.service_type_id),
        weight_kg: Number(form.actual_weight_kg),
        length_cm: Number(form.length_cm),
        width_cm: Number(form.width_cm),
        height_cm: Number(form.height_cm),
      });
      if (res.quotes?.length > 0) {
        const q = res.quotes[0];
        form.shipping_cost = q.total_shipping_cost;
        quoteInfo = `Berat ditagih: ${q.chargeable_weight_kg} kg (Vol: ${q.volumetric_weight_kg} kg) • SLA ${q.estimated_days}`;
      } else {
        quoteInfo = 'Tarif rute belum tersedia, isi ongkir manual.';
      }
    } catch {
      quoteInfo = '';
    }
  }

  function onCustomerChange() {
    const cust = customers.find((c) => c.id === Number(form.customer_id));
    if (cust && cust.type === 'corporate') {
      form.sender_name = cust.name;
      form.sender_phone = cust.phone;
      form.sender_address = cust.address || cust.city;
      form.payment_method = 'invoice';
      form.mark_paid = false;
    }
  }

  function resetCreateForm() {
    form = {
      customer_id: 0,
      origin_branch_id: branches[0]?.id || 0,
      destination_branch_id: branches[1]?.id || 0,
      service_type_id: services[0]?.id || 0,
      sender_name: '',
      sender_phone: '',
      sender_address: '',
      receiver_name: '',
      receiver_phone: '',
      receiver_address: '',
      item_description: '',
      colly_count: 1,
      actual_weight_kg: 1,
      length_cm: 0,
      width_cm: 0,
      height_cm: 0,
      shipping_cost: 0,
      insurance_cost: 0,
      packing_cost: 0,
      discount_amount: 0,
      payment_method: 'cash',
      mark_paid: true,
      reference_no: '',
      notes: '',
    };
    quoteInfo = '';
  }

  function openCreate() {
    createError = '';
    resetCreateForm();
    showCreate = true;
    recalcTariff();
  }

  function resetFilters() {
    search = '';
    statusFilter = '';
    paymentFilter = '';
    originFilter = '';
    dateFrom = '';
    dateTo = '';
    loadShipments(1);
  }

  const grandTotal = $derived(
    Math.max(0, Number(form.shipping_cost || 0) + Number(form.insurance_cost || 0) + Number(form.packing_cost || 0) - Number(form.discount_amount || 0))
  );

  async function submitCreate(e: Event) {
    e.preventDefault();
    creating = true;
    createError = '';
    try {
      await api.post('/api/admin/shipments', {
        ...form,
        customer_id: form.customer_id > 0 ? Number(form.customer_id) : null,
        origin_branch_id: Number(form.origin_branch_id),
        destination_branch_id: Number(form.destination_branch_id),
        service_type_id: Number(form.service_type_id),
        colly_count: Number(form.colly_count),
        actual_weight_kg: Number(form.actual_weight_kg),
        length_cm: Number(form.length_cm),
        width_cm: Number(form.width_cm),
        height_cm: Number(form.height_cm),
        shipping_cost: Number(form.shipping_cost) > 0 ? Number(form.shipping_cost) : null,
        insurance_cost: Number(form.insurance_cost),
        packing_cost: Number(form.packing_cost),
        discount_amount: Number(form.discount_amount),
      });
      showCreate = false;
      await loadShipments(1);
    } catch (err: any) {
      createError = err?.message || 'Gagal membuat order.';
    } finally {
      creating = false;
    }
  }

  function openEdit(s: any) {
    editId = s.id;
    editLockedPricing = Boolean(s.invoice_id || s.paid_amount > 0);
    editError = '';
    editForm = {
      sender_name: s.sender_name,
      sender_phone: s.sender_phone,
      sender_address: s.sender_address,
      receiver_name: s.receiver_name,
      receiver_phone: s.receiver_phone,
      receiver_address: s.receiver_address,
      item_description: s.item_description,
      colly_count: s.colly_count,
      insurance_cost: s.insurance_cost,
      packing_cost: s.packing_cost,
      discount_amount: s.discount_amount,
      notes: s.notes || '',
    };
    showEdit = true;
  }

  async function submitEdit(e: Event) {
    e.preventDefault();
    if (!editId) return;
    editError = '';
    try {
      await api.put(`/api/admin/shipments/${editId}`, {
        ...editForm,
        colly_count: Number(editForm.colly_count),
        insurance_cost: Number(editForm.insurance_cost),
        packing_cost: Number(editForm.packing_cost),
        discount_amount: Number(editForm.discount_amount),
      });
      showEdit = false;
      await loadShipments(meta.page);
    } catch (err: any) {
      editError = err?.message || 'Gagal menyimpan perubahan.';
    }
  }

  async function openDetail(id: number) {
    detailMsg = '';
    const res = await api.get<{ shipment: any; trackings: any[]; payments: any[] }>(`/api/admin/shipments/${id}`);
    selectedDetail = res;
    const s = res.shipment;
    trackingForm = {
      branch_id: s.current_branch_id || s.origin_branch_id,
      status: s.status === 'booked' ? 'picked_up' : s.status === 'picked_up' ? 'in_transit' : 'delivered',
      location: branches.find((b) => b.id === (s.current_branch_id || s.origin_branch_id))?.name || '',
      description: '',
      received_by: s.received_by || '',
    };
    payForm = {
      amount: Math.max(0, s.total_cost - s.paid_amount),
      method: s.payment_method === 'invoice' ? 'transfer' : s.payment_method,
      reference_no: '',
      notes: '',
    };
  }

  async function submitTracking(e: Event) {
    e.preventDefault();
    if (!selectedDetail) return;
    detailBusy = true;
    detailMsg = '';
    try {
      const res = await api.post<{ shipment: any; trackings: any[] }>(`/api/admin/shipments/${selectedDetail.shipment.id}/tracking`, {
        ...trackingForm,
        branch_id: trackingForm.branch_id > 0 ? Number(trackingForm.branch_id) : null,
      });
      selectedDetail = { ...selectedDetail, shipment: res.shipment, trackings: res.trackings };
      detailMsg = 'Status tracking berhasil diperbarui.';
      await loadShipments(meta.page);
    } catch (err: any) {
      detailMsg = err?.message || 'Gagal update tracking.';
    } finally {
      detailBusy = false;
    }
  }

  async function submitPayment(e: Event) {
    e.preventDefault();
    if (!selectedDetail) return;
    detailBusy = true;
    detailMsg = '';
    try {
      await api.post(`/api/admin/shipments/${selectedDetail.shipment.id}/payments`, {
        ...payForm,
        amount: Number(payForm.amount),
      });
      await openDetail(selectedDetail.shipment.id);
      detailMsg = 'Pembayaran berhasil dicatat.';
      await loadShipments(meta.page);
    } catch (err: any) {
      detailMsg = err?.message || 'Gagal mencatat pembayaran.';
    } finally {
      detailBusy = false;
    }
  }

  async function deleteOrder(id: number, resi: string) {
    if (!confirm(`Hapus order ${resi}?`)) return;
    try {
      await api.del(`/api/admin/shipments/${id}`);
      await loadShipments(meta.page);
    } catch (err: any) {
      alert(err?.message || 'Gagal menghapus order.');
    }
  }
</script>

<div class="space-y-5">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <div class="text-xs font-semibold uppercase tracking-wider text-[#FF4D1C]">Operasional Pengiriman</div>
      <h1 class="text-2xl font-bold text-[#0D1321] mt-0.5">Manajemen Order &amp; Resi</h1>
    </div>
    <button
      type="button"
      onclick={openCreate}
      class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-[#FF4D1C] hover:bg-[#E03D10] text-white text-sm font-semibold shadow-xs cursor-pointer"
    >
      <Plus class="w-4 h-4" /> Buat Order Baru
    </button>
  </div>

  <!-- Filter Bar -->
  <div class="bg-white rounded-2xl border border-[#DDD8CE] p-4 grid sm:grid-cols-2 lg:grid-cols-7 gap-2.5 items-center">
    <div class="relative lg:col-span-2">
      <Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
      <input
        type="text"
        bind:value={search}
        onkeydown={(e) => e.key === 'Enter' && loadShipments(1)}
        placeholder="Cari resi, pengirim, penerima..."
        class="w-full pl-9 pr-3 py-2 rounded-xl border border-[#D4CFC4] text-sm focus:border-[#0D1321] focus:outline-none"
      />
    </div>
    <select bind:value={statusFilter} onchange={() => loadShipments(1)} class="rounded-xl border border-[#D4CFC4] px-2.5 py-2 text-xs bg-white">
      <option value="">Semua Status</option>
      <option value="booked">Order Dibuat</option>
      <option value="picked_up">Siap Berangkat</option>
      <option value="in_transit">Dalam Perjalanan</option>
      <option value="at_destination_hub">Cabang Tujuan</option>
      <option value="out_for_delivery">Diantar Kurir</option>
      <option value="delivered">Terkirim</option>
    </select>
    <select bind:value={paymentFilter} onchange={() => loadShipments(1)} class="rounded-xl border border-[#D4CFC4] px-2.5 py-2 text-xs bg-white">
      <option value="">Semua Bayar</option>
      <option value="paid">Lunas</option>
      <option value="partial">Sebagian</option>
      <option value="unpaid">Belum Lunas</option>
    </select>
    <select bind:value={originFilter} onchange={() => loadShipments(1)} class="rounded-xl border border-[#D4CFC4] px-2.5 py-2 text-xs bg-white">
      <option value="">Semua Asal</option>
      {#each branches as b}<option value={String(b.id)}>{b.city} ({b.code})</option>{/each}
    </select>
    <input type="date" bind:value={dateFrom} onchange={() => loadShipments(1)} class="rounded-xl border border-[#D4CFC4] px-2.5 py-2 text-xs font-mono" title="Dari tanggal" />
    <input type="date" bind:value={dateTo} onchange={() => loadShipments(1)} class="rounded-xl border border-[#D4CFC4] px-2.5 py-2 text-xs font-mono" title="Sampai tanggal" />
    <div class="flex gap-1.5 lg:col-span-7 justify-end">
      <button type="button" onclick={resetFilters} class="px-3.5 py-2 rounded-xl border border-[#D4CFC4] bg-white text-slate-600 text-xs font-semibold cursor-pointer">
        Reset
      </button>
      <button type="button" onclick={() => loadShipments(1)} class="px-4 py-2 rounded-xl bg-[#0D1321] text-white text-xs font-semibold cursor-pointer">
        Terapkan Filter
      </button>
    </div>
  </div>

  <!-- Bulk Action Bar -->
  {#if selectedIds.length > 0}
    <div class="bg-[#0D1321] text-white rounded-2xl px-5 py-3 flex flex-wrap items-center justify-between gap-3 shadow-sm">
      <div class="text-xs font-mono flex items-center gap-2">
        <CheckSquare class="w-4 h-4 text-[#FF6B42]" />
        <span><strong>{selectedIds.length}</strong> order terpilih</span>
      </div>
      <div class="flex flex-wrap gap-2">
        <button
          type="button"
          onclick={() => (showBulkModal = true)}
          class="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-lg bg-[#FF4D1C] hover:bg-[#E03D10] text-white text-xs font-semibold cursor-pointer"
        >
          <Truck class="w-3.5 h-3.5" /> Update Status / Transit Massal
        </button>
        <button
          type="button"
          onclick={openBatchLabelsPdf}
          class="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-white text-xs font-semibold cursor-pointer"
        >
          <Printer class="w-3.5 h-3.5" /> Cetak Label Thermal ({selectedIds.length})
        </button>
      </div>
    </div>
  {/if}

  <!-- Table -->
  <div class="bg-white rounded-2xl border border-[#DDD8CE] shadow-xs overflow-hidden">
    {#if loading}
      <div class="p-8 text-sm font-mono text-slate-500">Memuat data order...</div>
    {:else if shipments.length === 0}
      <div class="p-8 text-center text-sm text-slate-500">Belum ada order yang sesuai filter.</div>
    {:else}
      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="bg-[#F6F4EF] text-[11px] font-mono text-slate-500 uppercase border-b border-[#DDD8CE]">
            <tr>
              <th class="px-3 py-3 text-center w-10">
                <input type="checkbox" checked={selectedIds.length === shipments.length && shipments.length > 0} onchange={toggleSelectAll} class="rounded border-slate-300" />
              </th>
              <th class="text-left px-3 py-3">Resi & Tanggal</th>
              <th class="text-left px-3 py-3">Pengirim &rarr; Penerima</th>
              <th class="text-left px-3 py-3">Rute & Berat</th>
              <th class="text-left px-3 py-3">Status</th>
              <th class="text-right px-3 py-3">Biaya</th>
              <th class="text-left px-3 py-3">Pembayaran</th>
              <th class="text-right px-4 py-3">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[#EFECE6]">
            {#each shipments as s}
              <tr class="hover:bg-[#F6F4EF]/50">
                <td class="px-3 py-3 text-center">
                  <input type="checkbox" checked={selectedIds.includes(s.id)} onchange={() => toggleSelect(s.id)} class="rounded border-slate-300" />
                </td>
                <td class="px-3 py-3">
                  <div class="font-mono font-bold text-[#0D1321]">{s.tracking_number}</div>
                  <div class="text-[11px] font-mono text-slate-500">{formatDateTime(s.created_at)}</div>
                </td>
                <td class="px-3 py-3">
                  <div class="font-semibold text-[#0D1321]">{s.sender_name}</div>
                  <div class="text-xs text-slate-500">&rarr; {s.receiver_name}</div>
                </td>
                <td class="px-3 py-3">
                  <div class="font-mono text-xs font-bold text-[#0D1321]">{s.origin_branch_code} &rarr; {s.destination_branch_code} ({s.service_code})</div>
                  <div class="text-xs text-slate-500">{s.colly_count} Koli &bull; {formatWeight(s.chargeable_weight_kg)}</div>
                </td>
                <td class="px-3 py-3"><StatusBadge value={s.status} /></td>
                <td class="px-3 py-3 text-right font-mono font-bold text-[#0D1321] tabular-nums">{formatIDR(s.total_cost)}</td>
                <td class="px-3 py-3">
                  <StatusBadge kind="payment" value={s.payment_status} />
                  <div class="text-[11px] text-slate-500 mt-0.5">{PAYMENT_METHOD_LABELS[s.payment_method] || s.payment_method}</div>
                </td>
                <td class="px-4 py-3 text-right space-x-1 whitespace-nowrap">
                  <button
                    type="button"
                    onclick={() => openSinglePdf(s, 'label')}
                    class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-[#0D1321] hover:bg-slate-800 text-white text-xs font-semibold cursor-pointer"
                    title="Cetak Resi / Label PDF"
                  >
                    <Printer class="w-3.5 h-3.5 text-[#FF6B42]" /> PDF
                  </button>
                  <button
                    type="button"
                    onclick={() => openDetail(s.id)}
                    class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-[#F6F4EF] border border-[#D4CFC4] hover:border-[#0D1321] text-[#0D1321] text-xs font-semibold cursor-pointer"
                  >
                    <Eye class="w-3.5 h-3.5" /> Detail
                  </button>
                  <button
                    type="button"
                    onclick={() => openEdit(s)}
                    class="p-1.5 rounded-lg text-slate-600 hover:bg-[#F6F4EF] cursor-pointer"
                    title="Edit"
                  >
                    <Edit3 class="w-4 h-4" />
                  </button>
                  {#if !s.invoice_id}
                    <button
                      type="button"
                      onclick={() => deleteOrder(s.id, s.tracking_number)}
                      class="p-1.5 rounded-lg text-rose-600 hover:bg-rose-50 cursor-pointer"
                      title="Hapus"
                    >
                      <Trash2 class="w-4 h-4" />
                    </button>
                  {/if}
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
      <Pagination {meta} onChange={loadShipments} />
    {/if}
  </div>
</div>

<!-- Dedicated PDF Preview Modal -->
<PdfPreviewModal
  open={pdfOpen}
  title={pdfTitle}
  url={pdfUrl}
  formats={pdfShipmentId ? [
    { key: 'label', label: 'Label Thermal (100×150mm)' },
    { key: 'a5', label: 'Surat Jalan (A5)' },
  ] : []}
  activeFormat={pdfFormat}
  onFormatChange={(fmt) => (pdfFormat = fmt as 'label' | 'a5')}
  onClose={() => (pdfOpen = false)}
/>

<!-- Bulk Update Tracking Modal -->
{#if showBulkModal}
  <div class="fixed inset-0 z-50 bg-[#0D1321]/70 flex items-center justify-center p-4">
    <div class="bg-white rounded-2xl shadow-2xl w-full max-w-md p-6 space-y-4">
      <div class="flex justify-between items-center border-b border-[#EFECE6] pb-3">
        <h2 class="font-bold text-lg">Update Tracking Massal ({selectedIds.length} Order)</h2>
        <button type="button" onclick={() => (showBulkModal = false)} class="cursor-pointer"><X class="w-5 h-5" /></button>
      </div>
      <form onsubmit={submitBulkTracking} class="space-y-3 text-sm">
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-semibold mb-1" for="b_br">Cabang Posisi</label>
            <select id="b_br" bind:value={bulkForm.branch_id} onchange={() => {
              const b = branches.find((x) => x.id === Number(bulkForm.branch_id));
              if (b) bulkForm.location = b.name;
            }} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2">
              {#each branches as b}<option value={b.id}>{b.name}</option>{/each}
            </select>
          </div>
          <div>
            <label class="block text-xs font-semibold mb-1" for="b_st">Status Baru</label>
            <select id="b_st" bind:value={bulkForm.status} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2">
              <option value="picked_up">Siap Berangkat</option>
              <option value="in_transit">Dalam Perjalanan</option>
              <option value="at_destination_hub">Tiba di Cabang Tujuan</option>
              <option value="out_for_delivery">Sedang Diantar Kurir</option>
              <option value="delivered">Terkirim</option>
            </select>
          </div>
        </div>
        <input type="text" required placeholder="Lokasi (mis. Hub Transit Semarang)" bind:value={bulkForm.location} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2" />
        <input type="text" required placeholder="Keterangan milestone" bind:value={bulkForm.description} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2" />
        {#if bulkError}<div class="text-xs text-rose-700 bg-rose-50 border border-rose-200 rounded-xl px-3 py-2">{bulkError}</div>{/if}
        <div class="flex justify-end gap-2 pt-2">
          <button type="button" onclick={() => (showBulkModal = false)} class="px-4 py-2 rounded-xl border border-[#D4CFC4] cursor-pointer">Batal</button>
          <button type="submit" disabled={bulkSaving} class="px-5 py-2 rounded-xl bg-[#FF4D1C] text-white font-semibold cursor-pointer">
            {bulkSaving ? 'Memproses...' : 'Terapkan ke Semua'}
          </button>
        </div>
      </form>
    </div>
  </div>
{/if}

<!-- Edit Order Modal -->
{#if showEdit}
  <div class="fixed inset-0 z-50 bg-[#0D1321]/70 flex items-center justify-center p-4 overflow-y-auto">
    <div class="bg-white rounded-2xl shadow-2xl w-full max-w-2xl p-6 space-y-4">
      <div class="flex justify-between items-center border-b border-[#EFECE6] pb-3">
        <h2 class="font-bold text-lg">Edit Data Order</h2>
        <button type="button" onclick={() => (showEdit = false)} class="cursor-pointer"><X class="w-5 h-5" /></button>
      </div>
      <form onsubmit={submitEdit} class="space-y-4 text-sm">
        <div class="grid sm:grid-cols-2 gap-3">
          <div class="space-y-2">
            <div class="text-xs font-mono font-bold text-slate-500">PENGIRIM</div>
            <input type="text" required bind:value={editForm.sender_name} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2" />
            <input type="text" required bind:value={editForm.sender_phone} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2" />
            <input type="text" required bind:value={editForm.sender_address} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2" />
          </div>
          <div class="space-y-2">
            <div class="text-xs font-mono font-bold text-slate-500">PENERIMA</div>
            <input type="text" required bind:value={editForm.receiver_name} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2" />
            <input type="text" required bind:value={editForm.receiver_phone} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2" />
            <input type="text" required bind:value={editForm.receiver_address} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2" />
          </div>
        </div>
        <div class="grid grid-cols-3 gap-3">
          <input type="text" required bind:value={editForm.item_description} class="col-span-2 rounded-xl border border-[#D4CFC4] px-3 py-2" placeholder="Deskripsi barang" />
          <input type="number" min="1" bind:value={editForm.colly_count} class="rounded-xl border border-[#D4CFC4] px-3 py-2" placeholder="Koli" />
        </div>
        {#if !editLockedPricing}
          <div class="grid grid-cols-3 gap-3">
            <div><label class="text-xs" for="e_ins">Asuransi</label><input id="e_ins" type="number" min="0" bind:value={editForm.insurance_cost} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2" /></div>
            <div><label class="text-xs" for="e_pck">Packing</label><input id="e_pck" type="number" min="0" bind:value={editForm.packing_cost} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2" /></div>
            <div><label class="text-xs" for="e_dsc">Diskon</label><input id="e_dsc" type="number" min="0" bind:value={editForm.discount_amount} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2" /></div>
          </div>
        {/if}
        <input type="text" placeholder="Catatan" bind:value={editForm.notes} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2" />
        {#if editError}<div class="text-xs text-rose-700">{editError}</div>{/if}
        <div class="flex justify-end gap-2 pt-2">
          <button type="button" onclick={() => (showEdit = false)} class="px-4 py-2 rounded-xl border border-[#D4CFC4] cursor-pointer">Batal</button>
          <button type="submit" class="px-5 py-2 rounded-xl bg-[#FF4D1C] text-white font-semibold cursor-pointer">Simpan Perubahan</button>
        </div>
      </form>
    </div>
  </div>
{/if}

<!-- Create Order Modal -->
{#if showCreate}
  <div class="fixed inset-0 z-50 bg-[#0D1321]/70 flex items-center justify-center p-4 overflow-y-auto">
    <div class="bg-white rounded-2xl shadow-2xl w-full max-w-4xl max-h-[92vh] overflow-y-auto p-6 space-y-5">
      <div class="flex items-center justify-between border-b border-[#EFECE6] pb-3">
        <h2 class="text-lg font-bold text-[#0D1321]">Buat Order Pengiriman Baru</h2>
        <button type="button" onclick={() => (showCreate = false)} class="p-1.5 rounded-lg hover:bg-slate-100 cursor-pointer">
          <X class="w-5 h-5" />
        </button>
      </div>

      <form onsubmit={submitCreate} class="space-y-5">
        <div class="grid sm:grid-cols-4 gap-3">
          <div class="sm:col-span-2">
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="c_cust">Pelanggan (Opsional)</label>
            <select id="c_cust" bind:value={form.customer_id} onchange={onCustomerChange} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm">
              <option value={0}>-- Walk-in / Retail --</option>
              {#each customers as c}
                <option value={c.id}>{c.name} ({c.type})</option>
              {/each}
            </select>
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="c_orig">Cabang Asal</label>
            <select id="c_orig" bind:value={form.origin_branch_id} onchange={recalcTariff} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm">
              {#each branches as b}<option value={b.id}>{b.city} ({b.code})</option>{/each}
            </select>
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="c_dest">Cabang Tujuan</label>
            <select id="c_dest" bind:value={form.destination_branch_id} onchange={recalcTariff} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm">
              {#each branches as b}<option value={b.id}>{b.city} ({b.code})</option>{/each}
            </select>
          </div>
        </div>

        <div class="grid sm:grid-cols-2 gap-4 bg-[#F6F4EF] p-4 rounded-xl border border-[#DDD8CE]">
          <div class="space-y-2.5">
            <div class="text-xs font-mono font-bold uppercase text-slate-500">Data Pengirim</div>
            <input type="text" required placeholder="Nama Pengirim" bind:value={form.sender_name} class="w-full rounded-lg border border-[#D4CFC4] px-3 py-2 text-sm bg-white" />
            <input type="text" required placeholder="No. HP / Telp Pengirim" bind:value={form.sender_phone} class="w-full rounded-lg border border-[#D4CFC4] px-3 py-2 text-sm bg-white" />
            <input type="text" required placeholder="Alamat Pengirim" bind:value={form.sender_address} class="w-full rounded-lg border border-[#D4CFC4] px-3 py-2 text-sm bg-white" />
          </div>
          <div class="space-y-2.5">
            <div class="text-xs font-mono font-bold uppercase text-slate-500">Data Penerima</div>
            <input type="text" required placeholder="Nama Penerima" bind:value={form.receiver_name} class="w-full rounded-lg border border-[#D4CFC4] px-3 py-2 text-sm bg-white" />
            <input type="text" required placeholder="No. HP / Telp Penerima" bind:value={form.receiver_phone} class="w-full rounded-lg border border-[#D4CFC4] px-3 py-2 text-sm bg-white" />
            <input type="text" required placeholder="Alamat Lengkap Penerima" bind:value={form.receiver_address} class="w-full rounded-lg border border-[#D4CFC4] px-3 py-2 text-sm bg-white" />
          </div>
        </div>

        <div class="grid sm:grid-cols-6 gap-3">
          <div class="sm:col-span-2">
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="c_desc">Deskripsi Barang</label>
            <input id="c_desc" type="text" required bind:value={form.item_description} placeholder="Mis. 3 Dus Sparepart" class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm" />
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="c_svc">Layanan</label>
            <select id="c_svc" bind:value={form.service_type_id} onchange={recalcTariff} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm">
              {#each services as s}<option value={s.id}>{s.name}</option>{/each}
            </select>
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="c_col">Koli</label>
            <input id="c_col" type="number" min="1" bind:value={form.colly_count} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm" />
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="c_w">Berat (kg)</label>
            <input id="c_w" type="number" min="0.1" step="0.1" bind:value={form.actual_weight_kg} onchange={recalcTariff} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm" />
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="c_len">P / L / T (cm)</label>
            <div class="grid grid-cols-3 gap-1">
              <input id="c_len" type="number" min="0" bind:value={form.length_cm} onchange={recalcTariff} class="w-full rounded-lg border border-[#D4CFC4] px-1.5 py-2 text-xs" placeholder="P" />
              <input type="number" min="0" bind:value={form.width_cm} onchange={recalcTariff} class="w-full rounded-lg border border-[#D4CFC4] px-1.5 py-2 text-xs" placeholder="L" />
              <input type="number" min="0" bind:value={form.height_cm} onchange={recalcTariff} class="w-full rounded-lg border border-[#D4CFC4] px-1.5 py-2 text-xs" placeholder="T" />
            </div>
          </div>
        </div>

        {#if quoteInfo}
          <div class="text-xs font-mono font-medium text-[#B82D08] bg-[#FF4D1C]/10 border border-[#FF4D1C]/30 rounded-xl px-3.5 py-2">
            {quoteInfo}
          </div>
        {/if}

        <div class="grid sm:grid-cols-5 gap-3">
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="c_shipcost">Ongkos Kirim</label>
            <input id="c_shipcost" type="number" min="0" bind:value={form.shipping_cost} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm font-mono font-bold" />
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="c_ins">Asuransi</label>
            <input id="c_ins" type="number" min="0" bind:value={form.insurance_cost} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm font-mono" />
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="c_pack">Packing</label>
            <input id="c_pack" type="number" min="0" bind:value={form.packing_cost} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm font-mono" />
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="c_disc">Diskon</label>
            <input id="c_disc" type="number" min="0" bind:value={form.discount_amount} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm font-mono" />
          </div>
          <div class="bg-[#0D1321] text-white rounded-xl px-3.5 py-2 flex flex-col justify-center">
            <span class="text-[11px] font-mono text-slate-400">TOTAL TAGIHAN</span>
            <span class="text-base font-extrabold font-mono text-[#FF6B42]">{formatIDR(grandTotal)}</span>
          </div>
        </div>

        <div class="grid sm:grid-cols-3 gap-3 items-end">
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="c_pm">Metode Pembayaran</label>
            <select id="c_pm" bind:value={form.payment_method} class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm">
              <option value="cash">Tunai</option>
              <option value="transfer">Transfer Bank</option>
              <option value="qris">QRIS</option>
              <option value="cod">COD (Bayar di Tujuan)</option>
              <option value="invoice">Invoice / Tempo Korporat</option>
            </select>
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1" for="c_ref">Referensi / Catatan</label>
            <input id="c_ref" type="text" bind:value={form.reference_no} placeholder="No. ref transfer / catatan" class="w-full rounded-xl border border-[#D4CFC4] px-3 py-2 text-sm" />
          </div>
          <div class="pb-2">
            {#if form.payment_method === 'cash' || form.payment_method === 'transfer' || form.payment_method === 'qris'}
              <label class="inline-flex items-center gap-2 text-sm font-medium text-slate-700 cursor-pointer">
                <input type="checkbox" bind:checked={form.mark_paid} class="rounded border-slate-300 text-[#FF4D1C]" />
                <span>Tandai Lunas & Catat Kas Masuk</span>
              </label>
            {/if}
          </div>
        </div>

        {#if createError}
          <div class="rounded-xl bg-rose-50 border border-rose-200 px-4 py-2.5 text-sm text-rose-700">{createError}</div>
        {/if}

        <div class="flex justify-end gap-2 pt-2 border-t border-[#EFECE6]">
          <button type="button" onclick={() => (showCreate = false)} class="px-4 py-2.5 rounded-xl border border-[#D4CFC4] text-sm font-semibold cursor-pointer">
            Batal
          </button>
          <button type="submit" disabled={creating} class="px-6 py-2.5 rounded-xl bg-[#FF4D1C] hover:bg-[#E03D10] text-white text-sm font-semibold cursor-pointer">
            {creating ? 'Menyimpan...' : 'Simpan Order & Generate Resi'}
          </button>
        </div>
      </form>
    </div>
  </div>
{/if}

<!-- Order Detail Modal -->
{#if selectedDetail}
  {@const s = selectedDetail.shipment}
  <div class="fixed inset-0 z-50 bg-[#0D1321]/70 flex items-center justify-center p-4 overflow-y-auto">
    <div class="bg-white rounded-2xl shadow-2xl w-full max-w-4xl max-h-[92vh] overflow-y-auto p-6 space-y-6">
      <div class="flex flex-wrap items-center justify-between gap-3 border-b border-[#EFECE6] pb-3">
        <div>
          <span class="text-xs font-mono text-slate-500">DETAIL ORDER PENGIRIMAN</span>
          <h2 class="text-xl font-extrabold font-mono text-[#0D1321]">{s.tracking_number}</h2>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <button type="button" onclick={() => openSinglePdf(s, 'label')} class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-[#0D1321] text-white text-xs font-semibold cursor-pointer">
            <Printer class="w-4 h-4 text-[#FF6B42]" /> Label Thermal (PDF)
          </button>
          <button type="button" onclick={() => openSinglePdf(s, 'a5')} class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-[#F6F4EF] border border-[#D4CFC4] text-[#0D1321] text-xs font-semibold cursor-pointer">
            <Printer class="w-4 h-4" /> Surat Jalan A5 (PDF)
          </button>
          <button type="button" onclick={() => (selectedDetail = null)} class="p-1.5 rounded-lg hover:bg-slate-100 cursor-pointer">
            <X class="w-5 h-5" />
          </button>
        </div>
      </div>

      <div class="grid sm:grid-cols-3 gap-4 text-xs bg-[#F6F4EF] border border-[#DDD8CE] rounded-xl p-4">
        <div>
          <div class="font-mono text-slate-500 uppercase">Pengirim</div>
          <div class="font-bold text-sm text-[#0D1321] mt-0.5">{s.sender_name}</div>
          <div>{s.sender_phone} &bull; {s.origin_branch_name}</div>
        </div>
        <div>
          <div class="font-mono text-slate-500 uppercase">Penerima</div>
          <div class="font-bold text-sm text-[#0D1321] mt-0.5">{s.receiver_name}</div>
          <div>{s.receiver_phone} &bull; {s.destination_branch_name}</div>
        </div>
        <div>
          <div class="font-mono text-slate-500 uppercase">Muatan & Tagihan</div>
          <div class="font-bold text-sm text-[#0D1321] mt-0.5">{s.item_description}</div>
          <div class="font-mono">{s.colly_count} Koli &bull; {formatWeight(s.chargeable_weight_kg)} &bull; <strong>{formatIDR(s.total_cost)}</strong></div>
        </div>
      </div>

      {#if detailMsg}
        <div class="rounded-xl bg-emerald-50 border border-emerald-200 px-4 py-2.5 text-sm text-emerald-800">{detailMsg}</div>
      {/if}

      <div class="grid md:grid-cols-2 gap-6">
        <form onsubmit={submitTracking} class="bg-[#F6F4EF] rounded-xl border border-[#DDD8CE] p-4 space-y-3">
          <h3 class="font-bold text-sm text-[#0D1321] flex items-center gap-1.5">
            <Truck class="w-4 h-4 text-[#FF4D1C]" /> Update Posisi & Status Tracking
          </h3>
          <div class="grid grid-cols-2 gap-2.5">
            <select bind:value={trackingForm.branch_id} onchange={() => {
              const b = branches.find((x) => x.id === Number(trackingForm.branch_id));
              if (b) trackingForm.location = b.name;
            }} class="w-full rounded-lg border border-[#D4CFC4] px-2.5 py-2 text-xs bg-white">
              {#each branches as b}<option value={b.id}>{b.name}</option>{/each}
            </select>
            <select bind:value={trackingForm.status} class="w-full rounded-lg border border-[#D4CFC4] px-2.5 py-2 text-xs bg-white">
              <option value="picked_up">Siap Berangkat</option>
              <option value="in_transit">Dalam Perjalanan</option>
              <option value="at_destination_hub">Tiba di Cabang Tujuan</option>
              <option value="out_for_delivery">Sedang Diantar Kurir</option>
              <option value="delivered">Terkirim / Diterima</option>
              <option value="cancelled">Dibatalkan</option>
            </select>
          </div>
          <input type="text" required placeholder="Lokasi Detail" bind:value={trackingForm.location} class="w-full rounded-lg border border-[#D4CFC4] px-3 py-2 text-xs bg-white" />
          <input type="text" required placeholder="Keterangan milestone" bind:value={trackingForm.description} class="w-full rounded-lg border border-[#D4CFC4] px-3 py-2 text-xs bg-white" />
          {#if trackingForm.status === 'delivered'}
            <input type="text" required placeholder="Nama Penerima (POD)" bind:value={trackingForm.received_by} class="w-full rounded-lg border border-[#D4CFC4] px-3 py-2 text-xs bg-white" />
          {/if}
          <button type="submit" disabled={detailBusy} class="w-full py-2.5 rounded-lg bg-[#0D1321] hover:bg-slate-800 text-white text-xs font-semibold cursor-pointer">
            Simpan Update Tracking
          </button>
        </form>

        <div class="bg-[#F6F4EF] rounded-xl border border-[#DDD8CE] p-4 space-y-3">
          <h3 class="font-bold text-sm text-[#0D1321] flex items-center gap-1.5">
            <CreditCard class="w-4 h-4 text-emerald-600" /> Status Pembayaran Order
          </h3>
          <div class="text-xs font-mono space-y-1 bg-white p-3 rounded-lg border border-[#DDD8CE]">
            <div class="flex justify-between"><span>Total Tagihan:</span><strong>{formatIDR(s.total_cost)}</strong></div>
            <div class="flex justify-between"><span>Sudah Dibayar:</span><strong class="text-emerald-700">{formatIDR(s.paid_amount)}</strong></div>
            <div class="flex justify-between"><span>Sisa Tagihan:</span><strong class="text-rose-700">{formatIDR(s.total_cost - s.paid_amount)}</strong></div>
          </div>

          {#if s.invoice_id}
            <div class="text-xs text-slate-700 bg-amber-50 border border-amber-200 p-3 rounded-lg">
              Tergabung di Invoice <strong>{s.invoice_number}</strong>. Pelunasan dicatat di menu Invoice.
            </div>
          {:else if s.total_cost - s.paid_amount > 0}
            <form onsubmit={submitPayment} class="space-y-2.5">
              <div class="grid grid-cols-2 gap-2">
                <input type="number" min="1" max={s.total_cost - s.paid_amount} bind:value={payForm.amount} class="rounded-lg border border-[#D4CFC4] px-2.5 py-2 text-xs bg-white font-mono" />
                <select bind:value={payForm.method} class="rounded-lg border border-[#D4CFC4] px-2.5 py-2 text-xs bg-white">
                  <option value="cash">Tunai</option>
                  <option value="transfer">Transfer</option>
                  <option value="qris">QRIS</option>
                  <option value="cod">COD</option>
                </select>
              </div>
              <input type="text" placeholder="No. Referensi (opsional)" bind:value={payForm.reference_no} class="w-full rounded-lg border border-[#D4CFC4] px-3 py-2 text-xs bg-white" />
              <button type="submit" disabled={detailBusy} class="w-full py-2.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-semibold cursor-pointer">
                Catat Pembayaran Masuk
              </button>
            </form>
          {/if}
        </div>
      </div>

      <div>
        <h3 class="font-bold text-sm text-[#0D1321] mb-2">Riwayat Milestone ({selectedDetail.trackings.length})</h3>
        <div class="space-y-2 max-h-56 overflow-y-auto">
          {#each selectedDetail.trackings as t}
            <div class="flex items-start justify-between gap-4 text-xs bg-[#F6F4EF] border border-[#DDD8CE] rounded-lg p-3">
              <div>
                <div class="font-bold text-[#0D1321]">{t.location} &mdash; <span class="font-mono text-[#FF4D1C]">{t.status}</span></div>
                <div class="text-slate-600 mt-0.5">{t.description}</div>
              </div>
              <div class="font-mono text-slate-500 whitespace-nowrap">{formatDateTime(t.tracked_at)}</div>
            </div>
          {/each}
        </div>
      </div>
    </div>
  </div>
{/if}
