<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 32 32"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
  >
    <!-- ReferenceGrant：跨命名空间引用授权（两方经握手关联） -->
    <rect x="4" y="8" width="9" height="7" rx="1.5" :stroke="color" stroke-width="1.8" />
    <rect x="19" y="17" width="9" height="7" rx="1.5" :stroke="color" stroke-width="1.8" />
    <path d="M13 14L19 17" :stroke="color" stroke-width="1.5" stroke-linecap="round" />
    <path d="M15 24H8V20" :stroke="color" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" />
    <path d="M17 8H24V12" :stroke="color" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" />
  </svg>
</template>

<script setup>
defineProps({
  size: { type: [Number, String], default: 32 },
  color: { type: String, default: '#909399' }
})
</script>
