<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 32 32"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
  >
    <!-- Gateway：菱形网关图形，中间穿行箭头 -->
    <path d="M16 3L29 16L16 29L3 16L16 3Z" :stroke="color" stroke-width="1.8" stroke-linejoin="round" />
    <path d="M6 16H26" :stroke="color" stroke-width="1.5" stroke-linecap="round" />
    <path d="M12 16L16 12L20 16L16 20L12 16Z" :stroke="color" stroke-width="1.8" stroke-linejoin="round" />
    <path d="M10 26L16 20" :stroke="color" stroke-width="1.2" stroke-linecap="round" />
    <path d="M22 26L16 20" :stroke="color" stroke-width="1.2" stroke-linecap="round" />
  </svg>
</template>

<script setup>
defineProps({
  size: { type: [Number, String], default: 32 },
  color: { type: String, default: '#909399' }
})
</script>
