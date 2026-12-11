<script lang="ts">
  import { formatDate, formatIDR } from '../lib/format';

  interface Point {
    date: string;
    cash_in: number;
    cash_out: number;
    net: number;
  }

  let { points = [] }: { points: Point[] } = $props();

  const maxVal = $derived.by(() => {
    let m = 1;
    for (const p of points) {
      if (p.cash_in > m) m = p.cash_in;
      if (p.cash_out > m) m = p.cash_out;
    }
    return m;
  });
</script>

{#if points.length === 0}
  <div class="h-44 flex items-center justify-center text-xs font-mono text-slate-400 border border-dashed border-[#DDD8CE] rounded-xl">
    Belum ada transaksi arus kas pada periode ini.
  </div>
{:else}
  <div class="space-y-3">
    <div class="flex items-center gap-5 text-xs font-mono">
      <span class="inline-flex items-center gap-1.5 text-slate-700">
        <span class="w-3 h-3 rounded-xs bg-emerald-600 inline-block"></span> Kas Masuk
      </span>
      <span class="inline-flex items-center gap-1.5 text-slate-700">
        <span class="w-3 h-3 rounded-xs bg-[#FF4D1C] inline-block"></span> Biaya / Kas Keluar
      </span>
    </div>

    <div class="grid gap-2.5 pt-1">
      {#each points as pt}
        {@const inPct = Math.round((pt.cash_in / maxVal) * 100)}
        {@const outPct = Math.round((pt.cash_out / maxVal) * 100)}
        <div class="grid grid-cols-12 items-center gap-3 text-xs">
          <div class="col-span-3 sm:col-span-2 font-mono text-slate-600 truncate">{formatDate(pt.date)}</div>
          <div class="col-span-6 sm:col-span-7 space-y-1">
            <div class="h-2.5 bg-[#F6F4EF] rounded-full overflow-hidden">
              <div class="h-full bg-emerald-600 rounded-full transition-all" style="width: {inPct}%"></div>
            </div>
            <div class="h-2.5 bg-[#F6F4EF] rounded-full overflow-hidden">
              <div class="h-full bg-[#FF4D1C] rounded-full transition-all" style="width: {outPct}%"></div>
            </div>
          </div>
          <div class="col-span-3 text-right font-mono tabular-nums">
            <div class="text-emerald-700 font-semibold">+{formatIDR(pt.cash_in)}</div>
            <div class="text-[#B82D08]">-{formatIDR(pt.cash_out)}</div>
          </div>
        </div>
      {/each}
    </div>
  </div>
{/if}
