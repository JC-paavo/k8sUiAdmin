<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 32 32"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
  >
    <circle cx="16" cy="16" r="11" :stroke="color" stroke-width="1.8" />
    <circle cx="16" cy="13" r="3.5" :stroke="color" stroke-width="1.6" />
    <path d="M9.5 23.5C10.5 19.5 13 18 16 18C19 18 21.5 19.5 22.5 23.5" :stroke="color" stroke-width="1.6" stroke-linecap="round" />
  </svg>
</template>

<script setup>
defineProps({
  size: { type: [Number, String], default: 32 },
  color: { type: String, default: '#00B2A9' }
})
</script>
