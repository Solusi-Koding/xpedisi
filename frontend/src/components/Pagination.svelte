<script lang="ts">
  import { ChevronLeft, ChevronRight } from '@lucide/svelte';

  export interface PageMeta {
    page: number;
    per_page: number;
    total: number;
    last_page: number;
  }

  let {
    meta,
    onChange,
  }: {
    meta: PageMeta;
    onChange: (page: number, perPage: number) => void;
  } = $props();

  const startItem = $derived(meta.total === 0 ? 0 : (meta.page - 1) * meta.per_page + 1);
  const endItem = $derived(Math.min(meta.total, meta.page * meta.per_page));

  const pages = $derived.by(() => {
    const totalPages = Math.max(1, meta.last_page);
    const cur = meta.page;
    const out: number[] = [];
    const from = Math.max(1, cur - 2);
    const to = Math.min(totalPages, cur + 2);
    for (let i = from; i <= to; i++) out.push(i);
    return out;
  });
</script>

<div class="px-4 py-3 bg-[#F6F4EF]/70 border-t border-[#DDD8CE] flex flex-wrap items-center justify-between gap-3 text-xs">
  <div class="flex items-center gap-3 text-slate-600 font-mono">
    <span>Menampilkan <strong class="text-[#0D1321]">{startItem}–{endItem}</strong> dari <strong class="text-[#0D1321]">{meta.total}</strong> data</span>
    <select
      value={meta.per_page}
      onchange={(e) => onChange(1, Number((e.currentTarget as HTMLSelectElement).value))}
      class="rounded-lg border border-[#D4CFC4] bg-white px-2 py-1 text-xs font-mono text-[#0D1321]"
    >
      <option value={10}>10 / hal</option>
      <option value={15}>15 / hal</option>
      <option value={25}>25 / hal</option>
      <option value={50}>50 / hal</option>
    </select>
  </div>

  <div class="flex items-center gap-1">
    <button
      type="button"
      disabled={meta.page <= 1}
      onclick={() => onChange(meta.page - 1, meta.per_page)}
      class="p-1.5 rounded-lg border border-[#D4CFC4] bg-white hover:border-[#0D1321] disabled:opacity-40 cursor-pointer"
      aria-label="Sebelumnya"
    >
      <ChevronLeft class="w-4 h-4" />
    </button>

    {#each pages as p}
      <button
        type="button"
        onclick={() => onChange(p, meta.per_page)}
        class="min-w-8 h-8 px-2 rounded-lg font-mono font-semibold border cursor-pointer {p === meta.page
          ? 'bg-[#0D1321] text-white border-[#0D1321]'
          : 'bg-white text-slate-700 border-[#D4CFC4] hover:border-[#0D1321]'}"
      >
        {p}
      </button>
    {/each}

    <button
      type="button"
      disabled={meta.page >= meta.last_page}
      onclick={() => onChange(meta.page + 1, meta.per_page)}
      class="p-1.5 rounded-lg border border-[#D4CFC4] bg-white hover:border-[#0D1321] disabled:opacity-40 cursor-pointer"
      aria-label="Berikutnya"
    >
      <ChevronRight class="w-4 h-4" />
    </button>
  </div>
</div>
