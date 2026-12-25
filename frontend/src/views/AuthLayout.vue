<template>
  <div class="auth-page">
    <div class="auth-box">
      <div class="head">
        <Logo />
        <p>Открытый скробблер с совместимым API last.fm</p>
      </div>
      <div class="body">
        <slot />
      </div>
    </div>
  </div>
</template>

<script setup>
import Logo from '../components/Logo.vue'
</script>

<style scoped>
.auth-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
  background:
    radial-gradient(circle at 15% 20%, rgba(229, 170, 131, 0.35), transparent 45%),
    radial-gradient(circle at 85% 80%, rgba(222, 108, 32, 0.18), transparent 40%),
    var(--bg);
}

.auth-box {
  width: 100%;
  max-width: 440px;
  background: #fff;
  border-radius: 14px;
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.08);
  overflow: hidden;
}

.head {
  padding: 26px 32px 18px;
  border-bottom: 3px solid var(--primary);
  text-align: center;
}

.head p {
  margin: 8px 0 0;
  color: var(--muted);
  font-size: 13px;
}

.body {
  padding: 26px 32px 30px;
}

@media (max-width: 480px) {
  .head,
  .body {
    padding-left: 20px;
    padding-right: 20px;
  }
}
</style>
