<template>
  <div class="page notfound">
    <div class="code">404</div>
    <p>Такой страницы нет.</p>
    <RouterLink to="/" class="btn btn-primary">На главную</RouterLink>
  </div>
</template>

<style scoped>
.notfound {
  text-align: center;
  padding-top: 120px;
}

.code {
  font-size: 84px;
  font-weight: 700;
  color: var(--primary);
  line-height: 1;
}
</style>
