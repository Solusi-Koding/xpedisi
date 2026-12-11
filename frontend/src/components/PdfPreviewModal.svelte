<script lang="ts">
  import { Download, ExternalLink, Printer, X } from '@lucide/svelte';

  let {
    open = false,
    title = 'Pratinjau Dokumen PDF',
    url = '',
    formats = [],
    activeFormat = '',
    onFormatChange,
    onClose,
  }: {
    open: boolean;
    title: string;
    url: string;
    formats?: { key: string; label: string }[];
    activeFormat?: string;
    onFormatChange?: (key: string) => void;
    onClose: () => void;
  } = $props();

  let frameEl = $state<HTMLIFrameElement | null>(null);

  const downloadUrl = $derived(
    url ? (url.includes('?') ? `${url}&download=1` : `${url}?download=1`) : ''
  );

  function printFrame() {
    if (frameEl?.contentWindow) {
      try {
        frameEl.contentWindow.focus();
        frameEl.contentWindow.print();
        return;
      } catch {
        // Fallback when browser restricts scripted iframe printing on embedded PDFs
      }
    }
    if (url) {
      window.open(url, '_blank');
    }
  }
</script>

<svelte:window
  onkeydown={(e) => {
    if (open && e.key === 'Escape') {
      onClose();
    }
  }}
/>

{#if open && url}
  <div
    role="dialog"
    aria-modal="true"
    tabindex="-1"
    onclick={(e) => {
      if (e.target === e.currentTarget) onClose();
    }}
    onkeydown={(e) => {
      if (e.key === 'Escape') onClose();
    }}
    class="fixed inset-0 z-[80] bg-[#0D1321]/75 backdrop-blur-xs flex items-center justify-center p-4"
  >
    <div class="bg-[#F6F4EF] rounded-2xl border border-slate-700 shadow-2xl w-full max-w-5xl h-[90vh] flex flex-col overflow-hidden">
      <div class="bg-[#0D1321] text-white px-5 py-3.5 flex flex-wrap items-center justify-between gap-3">
        <div>
          <div class="text-[11px] font-semibold uppercase tracking-wider text-[#FF8C6B]">Pratinjau Dokumen Siap Cetak</div>
          <h3 class="font-bold text-sm sm:text-base">{title}</h3>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          {#if formats.length > 0 && onFormatChange}
            <div class="flex bg-slate-900 rounded-lg p-0.5 border border-slate-700 text-xs font-mono">
              {#each formats as fmt}
                <button
                  type="button"
                  onclick={() => onFormatChange(fmt.key)}
                  class="px-3 py-1.5 rounded-md cursor-pointer transition-colors {activeFormat === fmt.key
                    ? 'bg-[#FF4D1C] text-white font-semibold'
                    : 'text-slate-300 hover:text-white'}"
                >
                  {fmt.label}
                </button>
              {/each}
            </div>
          {/if}

          <button
            type="button"
            onclick={printFrame}
            class="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-lg bg-[#FF4D1C] hover:bg-[#E03D10] text-white text-xs font-semibold cursor-pointer"
          >
            <Printer class="w-3.5 h-3.5" /> Print
          </button>

          <a
            href={downloadUrl}
            class="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-white text-xs font-semibold"
          >
            <Download class="w-3.5 h-3.5" /> Download PDF
          </a>

          <a
            href={url}
            target="_blank"
            rel="noopener"
            class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 text-xs"
            title="Buka di tab baru"
          >
            <ExternalLink class="w-3.5 h-3.5" />
          </a>

          <button
            type="button"
            onclick={onClose}
            class="p-1.5 rounded-lg hover:bg-slate-800 text-slate-300 cursor-pointer"
            aria-label="Tutup"
          >
            <X class="w-5 h-5" />
          </button>
        </div>
      </div>

      <div class="flex-1 bg-slate-800 p-2 sm:p-3">
        <iframe bind:this={frameEl} src={url} title={title} class="w-full h-full rounded-lg bg-white border-0"></iframe>
      </div>
    </div>
  </div>
{/if}
