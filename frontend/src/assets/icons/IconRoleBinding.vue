<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 32 32"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
  >
    <circle cx="9" cy="16" r="5" :stroke="color" stroke-width="1.8" />
    <circle cx="23" cy="16" r="5" :stroke="color" stroke-width="1.8" />
    <path d="M14 16H18" :stroke="color" stroke-width="1.8" stroke-linecap="round" />
    <path d="M9 13.5V16L10.8 17.8" :stroke="color" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" />
    <path d="M23 13.5V16L21.2 17.8" :stroke="color" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" />
  </svg>
</template>

<script setup>
defineProps({
  size: { type: [Number, String], default: 32 },
  color: { type: String, default: '#00B2A9' }
})
</script>
