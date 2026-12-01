<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 32 32"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
  >
    <circle cx="16" cy="16" r="11" :stroke="color" stroke-width="1.8" />
    <path d="M16 9V16L21 19" :stroke="color" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" />
    <path d="M4.5 10C6.5 6 10.5 3.5 16 3.5" :stroke="color" stroke-width="1.5" stroke-linecap="round" />
    <path d="M27.5 22C25.5 26 21.5 28.5 16 28.5" :stroke="color" stroke-width="1.5" stroke-linecap="round" />
    <path d="M4.5 10V6M4.5 10H8.5" :stroke="color" stroke-width="1.5" stroke-linecap="round" />
    <path d="M27.5 22V26M27.5 22H23.5" :stroke="color" stroke-width="1.5" stroke-linecap="round" />
  </svg>
</template>

<script setup>
defineProps({
  size: { type: [Number, String], default: 32 },
  color: { type: String, default: '#67C23A' }
})
</script>
