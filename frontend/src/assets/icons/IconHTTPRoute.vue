<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 32 32"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
  >
    <!-- HTTPRoute：请求路径分支路由图形 -->
    <circle cx="6" cy="16" r="2.5" :stroke="color" stroke-width="1.8" />
    <path d="M8.5 16H16" :stroke="color" stroke-width="1.8" stroke-linecap="round" />
    <path d="M16 16V8" :stroke="color" stroke-width="1.8" stroke-linecap="round" />
    <path d="M16 16V24" :stroke="color" stroke-width="1.8" stroke-linecap="round" />
    <path d="M16 8H23" :stroke="color" stroke-width="1.8" stroke-linecap="round" />
    <path d="M16 24H23" :stroke="color" stroke-width="1.8" stroke-linecap="round" />
    <path d="M20 5L23 8L20 11" :stroke="color" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" />
    <path d="M20 21L23 24L20 27" :stroke="color" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" />
  </svg>
</template>

<script setup>
defineProps({
  size: { type: [Number, String], default: 32 },
  color: { type: String, default: '#909399' }
})
</script>
