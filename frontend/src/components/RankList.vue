<template>
  <ol class="ranks">
    <li v-for="item in items" :key="item.id" class="rank">
      <span class="num">{{ item.rank }}</span>
      <Cover :src="item.image_url" :name="item.name" :size="compact ? 36 : 42" :round="kind === 'artists'" />
      <div class="body">
        <div class="name ellipsis">
          {{ item.name }}<span v-if="item.artist" class="by"> — {{ item.artist }}</span>
        </div>
        <div class="bar">
          <div class="fill" :style="{ width: Math.max(3, (item.count / max) * 100) + '%' }">
            <span>{{ playsLabel(item.count) }}</span>
          </div>
        </div>
      </div>
    </li>
    <li v-if="!items.length" class="empty">{{ emptyText }}</li>
  </ol>
</template>

<script setup>
import { computed } from 'vue'
import Cover from './Cover.vue'
import { playsLabel } from '../format'

const props = defineProps({
  items: { type: Array, required: true },
  kind: { type: String, default: 'tracks' },
  compact: { type: Boolean, default: false },
  // the max of the whole top, so the bars of the next pages are comparable
  maxCount: { type: Number, default: 0 },
  emptyText: { type: String, default: 'Нет данных за период' },
})

const max = computed(() => props.maxCount || Math.max(1, ...props.items.map((i) => i.count)))
</script>

<style scoped>
.ranks {
  list-style: none;
  margin: 0;
  padding: 0;
}

.rank {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 6px 4px;
}

.num {
  width: 28px;
  flex: none;
  text-align: right;
  color: var(--muted);
  font-size: 13px;
  font-weight: 500;
}

.body {
  flex: 1;
  min-width: 0;
}

.name {
  font-weight: 500;
  font-size: 14px;
}

.by {
  font-weight: 400;
  color: var(--muted);
}

.bar {
  margin-top: 4px;
  height: 22px;
  background: #f3f1ee;
  border-radius: 5px;
  overflow: hidden;
}

.fill {
  height: 100%;
  min-width: max-content;
  padding: 0 8px;
  display: flex;
  align-items: center;
  border-radius: 5px;
  background: linear-gradient(90deg, var(--primary-soft), #f3b98f);
  font-size: 12px;
  color: #6e3410;
  white-space: nowrap;
}
</style>
