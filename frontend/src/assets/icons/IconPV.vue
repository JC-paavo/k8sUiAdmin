<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 32 32"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
  >
    <ellipse cx="16" cy="7.5" rx="10" ry="3.5" :stroke="color" stroke-width="1.8" />
    <path d="M6 7.5V24.5C6 26.43 10.48 28 16 28C21.52 28 26 26.43 26 24.5V7.5" :stroke="color" stroke-width="1.8" />
    <path d="M6 13.2C6 15.13 10.48 16.7 16 16.7C21.52 16.7 26 15.13 26 13.2" :stroke="color" stroke-width="1.5" />
    <path d="M6 19C6 20.93 10.48 22.5 16 22.5C21.52 22.5 26 20.93 26 19" :stroke="color" stroke-width="1.5" />
  </svg>
</template>

<script setup>
defineProps({
  size: { type: [Number, String], default: 32 },
  color: { type: String, default: '#909399' }
})
</script>
