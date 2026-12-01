<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 32 32"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
  >
    <rect x="5" y="5" width="22" height="8" rx="2" :stroke="color" stroke-width="1.8" />
    <rect x="5" y="19" width="22" height="8" rx="2" :stroke="color" stroke-width="1.8" />
    <line x1="5" y1="16" x2="27" y2="16" :stroke="color" stroke-width="1.5" stroke-dasharray="2.5 2" />
    <circle cx="10" cy="9" r="1.3" :fill="color" />
    <circle cx="10" cy="23" r="1.3" :fill="color" />
    <line x1="14" y1="9" x2="23" y2="9" :stroke="color" stroke-width="1.3" stroke-linecap="round" />
    <line x1="14" y1="23" x2="23" y2="23" :stroke="color" stroke-width="1.3" stroke-linecap="round" />
  </svg>
</template>

<script setup>
defineProps({
  size: { type: [Number, String], default: 32 },
  color: { type: String, default: '#8B5CF6' }
})
</script>
