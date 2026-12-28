<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 32 32"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
  >
    <rect x="5" y="7" width="22" height="18" rx="3.5" :stroke="color" stroke-width="1.8" />
    <path d="M5 12.5H27" :stroke="color" stroke-width="1.6" />
    <path d="M9.5 17.5H17.5" :stroke="color" stroke-width="1.6" stroke-linecap="round" />
    <path d="M9.5 21H14" :stroke="color" stroke-width="1.6" stroke-linecap="round" />
    <circle cx="21" cy="20" r="2.6" :stroke="color" stroke-width="1.6" />
    <path d="M21 22.6V25.5" :stroke="color" stroke-width="1.6" stroke-linecap="round" />
  </svg>
</template>

<script setup>
defineProps({
  size: { type: [Number, String], default: 32 },
  color: { type: String, default: '#00B2A9' }
})
</script>
