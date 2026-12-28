<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 32 32"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
  >
    <ellipse cx="13" cy="9" rx="8" ry="3" :stroke="color" stroke-width="1.8" />
    <path d="M5 9V23C5 24.66 8.58 26 13 26C17.42 26 21 24.66 21 23V9" :stroke="color" stroke-width="1.8" />
    <path d="M5 16C5 17.66 8.58 19 13 19C17.42 19 21 17.66 21 16" :stroke="color" stroke-width="1.5" />
    <circle cx="24.5" cy="22.5" r="4.5" :stroke="color" stroke-width="1.6" fill="var(--bg-primary, #fff)" />
    <path d="M24.5 20.5V24.5M22.5 22.5H26.5" :stroke="color" stroke-width="1.6" stroke-linecap="round" />
  </svg>
</template>

<script setup>
defineProps({
  size: { type: [Number, String], default: 32 },
  color: { type: String, default: '#E6A23C' }
})
</script>
