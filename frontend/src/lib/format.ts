export function formatIDR(amount: number | null | undefined): string {
  const val = Number(amount ?? 0);
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(val);
}

export function formatWeight(kg: number | null | undefined): string {
  const val = Number(kg ?? 0);
  return `${val.toLocaleString('id-ID', { maximumFractionDigits: 2 })} kg`;
}

export function formatDateTime(iso: string | null | undefined): string {
  if (!iso) return '-';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
}

export function formatDate(dateStr: string | null | undefined): string {
  if (!dateStr || dateStr === '-') return '-';
  const d = new Date(dateStr.length === 10 ? `${dateStr}T00:00:00` : dateStr);
  if (Number.isNaN(d.getTime())) return dateStr;
  return d.toLocaleDateString('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
  });
}

export const SHIPMENT_STATUS_MAP: Record<string, { label: string; color: string; step: number }> = {
  booked: { label: 'Order Dibuat', color: 'bg-slate-100 text-slate-700 border-slate-200', step: 1 },
  picked_up: { label: 'Siap Berangkat', color: 'bg-sky-100 text-sky-800 border-sky-200', step: 2 },
  in_transit: { label: 'Dalam Perjalanan', color: 'bg-amber-100 text-amber-800 border-amber-200', step: 3 },
  at_destination_hub: { label: 'Tiba di Cabang Tujuan', color: 'bg-indigo-100 text-indigo-800 border-indigo-200', step: 4 },
  out_for_delivery: { label: 'Sedang Diantar Kurir', color: 'bg-orange-100 text-orange-800 border-orange-200', step: 5 },
  delivered: { label: 'Terkirim / Diterima', color: 'bg-emerald-100 text-emerald-800 border-emerald-200', step: 6 },
  cancelled: { label: 'Dibatalkan', color: 'bg-rose-100 text-rose-800 border-rose-200', step: 0 },
};

export const PAYMENT_STATUS_MAP: Record<string, { label: string; color: string }> = {
  paid: { label: 'Lunas', color: 'bg-emerald-100 text-emerald-800 border-emerald-200' },
  partial: { label: 'Sebagian', color: 'bg-amber-100 text-amber-800 border-amber-200' },
  unpaid: { label: 'Belum Lunas', color: 'bg-rose-100 text-rose-800 border-rose-200' },
  overdue: { label: 'Jatuh Tempo', color: 'bg-rose-200 text-rose-900 border-rose-300' },
  void: { label: 'Dibatalkan', color: 'bg-slate-100 text-slate-500 border-slate-200' },
};

export const PAYMENT_METHOD_LABELS: Record<string, string> = {
  cash: 'Tunai',
  transfer: 'Transfer Bank',
  qris: 'QRIS',
  cod: 'COD (Bayar di Tempat)',
  invoice: 'Invoice / Tempo',
  giro: 'Giro / Cek',
};

export const EXPENSE_CATEGORIES: Record<string, string> = {
  fuel: 'BBM / Solar Armada',
  toll_parking: 'Tol & Parkir',
  courier_commission: 'Komisi & Insentif Kurir',
  vehicle_maintenance: 'Perawatan & Servis Armada',
  warehouse_rent: 'Sewa Gudang & Agen',
  salary: 'Gaji & Tunjangan',
  utilities: 'Listrik, Air & Internet',
  packaging: 'Perlengkapan Packing & Lakban',
  other: 'Biaya Operasional Lainnya',
};
