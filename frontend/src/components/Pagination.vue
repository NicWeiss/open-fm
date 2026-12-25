<template>
  <nav v-if="totalPages > 1" class="pagination">
    <button class="btn btn-ghost btn-small" :disabled="page <= 1" @click="go(page - 1)">
      <Icon name="left" :size="16" />
    </button>
    <template v-for="item in items" :key="item.key">
      <span v-if="item.gap" class="gap">…</span>
      <button v-else class="btn btn-small" :class="item.page === page ? 'btn-primary' : 'btn-ghost'" @click="go(item.page)">
        {{ item.page }}
      </button>
    </template>
    <button class="btn btn-ghost btn-small" :disabled="page >= totalPages" @click="go(page + 1)">
      <Icon name="right" :size="16" />
    </button>
  </nav>
</template>

<script setup>
import { computed } from 'vue'
import Icon from './Icon.vue'

const props = defineProps({
  page: { type: Number, required: true },
  totalPages: { type: Number, required: true },
})
const emit = defineEmits(['change'])

const items = computed(() => {
  const { page, totalPages } = props
  const pages = new Set([1, totalPages, page, page - 1, page + 1, page - 2, page + 2])
  const sorted = [...pages].filter((p) => p >= 1 && p <= totalPages).sort((a, b) => a - b)

  const result = []
  sorted.forEach((p, i) => {
    if (i > 0 && p - sorted[i - 1] > 1) result.push({ gap: true, key: 'gap' + p })
    result.push({ page: p, key: p })
  })
  return result
})

function go(page) {
  if (page !== props.page) emit('change', page)
}
</script>

<style scoped>
.pagination {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  align-items: center;
  gap: 6px;
  margin-top: 22px;
}

.btn-small {
  min-width: 34px;
  padding: 0 10px;
}

.gap {
  color: var(--muted);
  padding: 0 4px;
}
</style>
