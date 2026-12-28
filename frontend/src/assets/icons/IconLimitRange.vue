<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 32 32"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
  >
    <line x1="5" y1="10" x2="27" y2="10" :stroke="color" stroke-width="1.8" stroke-linecap="round" />
    <line x1="5" y1="22" x2="27" y2="22" :stroke="color" stroke-width="1.8" stroke-linecap="round" />
    <rect x="12" y="7" width="8" height="6" rx="1.5" fill="var(--bg-primary, #fff)" :stroke="color" stroke-width="1.6" />
    <rect x="8" y="19" width="12" height="6" rx="1.5" fill="var(--bg-primary, #fff)" :stroke="color" stroke-width="1.6" />
    <path d="M26 4V28M26 4L23.5 6.5M26 4L28.5 6.5" :stroke="color" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round" />
  </svg>
</template>

<script setup>
defineProps({
  size: { type: [Number, String], default: 32 },
  color: { type: String, default: '#D48263' }
})
</script>
