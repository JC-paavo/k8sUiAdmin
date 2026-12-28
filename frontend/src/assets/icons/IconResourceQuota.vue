<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 32 32"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
  >
    <path d="M6 22A10.5 10.5 0 0 1 27 22" :stroke="color" stroke-width="1.8" stroke-linecap="round" />
    <path d="M16.5 21L22 13" :stroke="color" stroke-width="1.8" stroke-linecap="round" />
    <circle cx="16.5" cy="21.5" r="2" :fill="color" />
    <line x1="5" y1="26.5" x2="27" y2="26.5" :stroke="color" stroke-width="1.8" stroke-linecap="round" />
    <path d="M9 17.5L7 15.5M16 15V12.5M23 17.5L25 15.5" :stroke="color" stroke-width="1.5" stroke-linecap="round" />
  </svg>
</template>

<script setup>
defineProps({
  size: { type: [Number, String], default: 32 },
  color: { type: String, default: '#F56C6C' }
})
</script>
