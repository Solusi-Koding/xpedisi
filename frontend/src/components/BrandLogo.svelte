<script lang="ts">
  let { size = 40, logoUrl = '' }: { size?: number; logoUrl?: string } = $props();
</script>

{#if logoUrl}
  <img
    src={logoUrl}
    alt="Logo Nusantara Xpedisi"
    width={size}
    height={size}
    style={`width:${size}px;height:${size}px`}
    class="rounded-xl object-contain shrink-0 bg-white/95 p-0.5"
  />
{:else}
  <svg width={size} height={size} viewBox="0 0 64 64" fill="none" aria-hidden="true" class="shrink-0">
    <rect width="64" height="64" rx="16" fill="#0A1628" />
    <path d="M32 11L51 21.5L32 32L13 21.5L32 11Z" fill="#FF4D1C" />
    <path d="M13 24.5L30.5 34.2V53L13 43.3V24.5Z" fill="#F6F4EF" />
    <path d="M51 24.5L33.5 34.2V53L51 43.3V24.5Z" fill="#CBD5E1" />
    <path d="M22.5 16.2L41.5 26.8L45.5 24.5L26.5 14L22.5 16.2Z" fill="#FFFFFF" fill-opacity="0.9" />
  </svg>
{/if}
