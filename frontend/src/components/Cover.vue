<template>
  <div class="cover" :class="{ round }" :style="style">
    <img v-if="src && !failed" :src="src" alt="" loading="lazy" @error="failed = true" />
    <span v-else>{{ letters }}</span>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'

const props = defineProps({
  src: { type: String, default: '' },
  name: { type: String, default: '' },
  size: { type: Number, default: 44 },
  round: { type: Boolean, default: false },
})

const failed = ref(false)

const letters = computed(() =>
  props.name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((word) => word[0].toUpperCase())
    .join(''),
)

// a stable warm color by the name
const hue = computed(() => {
  let hash = 0
  for (const char of props.name) hash = (hash * 31 + char.charCodeAt(0)) | 0
  return 10 + (Math.abs(hash) % 40)
})

const style = computed(() => ({
  width: props.size + 'px',
  height: props.size + 'px',
  fontSize: Math.max(11, props.size / 3) + 'px',
  background: `linear-gradient(135deg, hsl(${hue.value} 75% 62%), hsl(${hue.value + 12} 70% 45%))`,
}))
</script>

<style scoped>
.cover {
  flex: none;
  display: grid;
  place-items: center;
  overflow: hidden;
  border-radius: 6px;
  color: rgba(255, 255, 255, 0.92);
  font-weight: 600;
  letter-spacing: 0.5px;
}

.cover.round {
  border-radius: 50%;
}

img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  background: #eee;
}
</style>
