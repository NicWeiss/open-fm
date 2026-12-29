<template>
  <div v-if="visible" class="tooltip" :class="align" :style="{ left: x + 'px', top: y + 'px' }" role="status">
    <div v-if="title" class="title">{{ title }}</div>
    <div v-for="row in rows" :key="row.name" class="row">
      <i v-if="row.color" class="key" :style="{ background: row.color }" />
      <b>{{ row.value }}</b>
      <span v-if="row.name">{{ row.name }}</span>
    </div>
    <div v-if="hint" class="hint">{{ hint }}</div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

// x, y - the point the tooltip points to, in the pixels of the chart box
const props = defineProps({
  visible: { type: Boolean, default: false },
  x: { type: Number, default: 0 },
  y: { type: Number, default: 0 },
  width: { type: Number, default: 0 },
  title: { type: String, default: '' },
  rows: { type: Array, default: () => [] },
  hint: { type: String, default: '' },
})

// near the edges the tooltip is shifted inside the chart
const align = computed(() => {
  if (props.width && props.x < 90) return 'left'
  if (props.width && props.x > props.width - 90) return 'right'
  return 'center'
})
</script>

<style scoped>
.tooltip {
  position: absolute;
  z-index: 5;
  pointer-events: none;
  padding: 8px 12px;
  border-radius: 8px;
  background: #262626;
  color: #fff;
  font-size: 12px;
  line-height: 1.45;
  white-space: nowrap;
  box-shadow: 0 6px 20px rgba(0, 0, 0, 0.18);
  transform: translate(-50%, calc(-100% - 10px));
  animation: pop 0.12s ease-out;
}

.tooltip.left {
  transform: translate(-14px, calc(-100% - 10px));
}

.tooltip.right {
  transform: translate(calc(-100% + 14px), calc(-100% - 10px));
}

.title {
  color: #c9c9c9;
  margin-bottom: 2px;
}

.row {
  display: flex;
  align-items: center;
  gap: 6px;
}

.row b {
  font-size: 14px;
  font-weight: 600;
}

.row span {
  color: #c9c9c9;
}

.key {
  width: 12px;
  height: 3px;
  border-radius: 2px;
}

.hint {
  margin-top: 4px;
  color: #a5a5a5;
  font-size: 11px;
}

@keyframes pop {
  from {
    opacity: 0;
  }
}
</style>
