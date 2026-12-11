<script lang="ts">
  import { SHIPMENT_STATUS_MAP, PAYMENT_STATUS_MAP } from '../lib/format';

  let { kind = 'shipment', value }: { kind?: 'shipment' | 'payment'; value: string } = $props();

  const meta = $derived(
    kind === 'payment'
      ? PAYMENT_STATUS_MAP[value] ?? { label: value, color: 'bg-slate-100 text-slate-700 border-slate-200' }
      : SHIPMENT_STATUS_MAP[value] ?? { label: value, color: 'bg-slate-100 text-slate-700 border-slate-200' }
  );
</script>

<span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-semibold border {meta.color}">
  {meta.label}
</span>
