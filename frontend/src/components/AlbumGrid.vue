<template>
  <div class="grid">
    <div v-for="item in items" :key="item.id" class="album">
      <div class="art">
        <Cover :src="item.image_url" :name="item.name" :size="size" />
        <span class="count">{{ playsLabel(item.count) }}</span>
      </div>
      <div class="name ellipsis" :title="item.name">{{ item.name }}</div>
      <div class="artist ellipsis">{{ item.artist }}</div>
    </div>
    <div v-if="!items.length" class="empty">Нет альбомов за период</div>
  </div>
</template>

<script setup>
import Cover from './Cover.vue'
import { playsLabel } from '../format'

defineProps({
  items: { type: Array, required: true },
  size: { type: Number, default: 150 },
})
</script>

<style scoped>
.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
  gap: 18px 16px;
}

.art {
  position: relative;
  aspect-ratio: 1;
}

.art :deep(.cover) {
  width: 100% !important;
  height: 100% !important;
  font-size: 30px !important;
  border-radius: 8px;
}

.count {
  position: absolute;
  left: 8px;
  bottom: 8px;
  padding: 2px 8px;
  border-radius: 12px;
  background: rgba(0, 0, 0, 0.62);
  color: #fff;
  font-size: 11px;
}

.name {
  margin-top: 8px;
  font-weight: 500;
  font-size: 14px;
}

.artist {
  color: var(--muted);
  font-size: 13px;
}

.empty {
  grid-column: 1 / -1;
}
</style>
