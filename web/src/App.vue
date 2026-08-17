<script setup lang="ts">
import { RouterLink, RouterView } from 'vue-router'
</script>

<template>
  <div class="layout">
    <aside class="sidebar">
      <h1>社区厨房平台</h1>
      <nav>
        <RouterLink to="/">厨房总览</RouterLink>
        <RouterLink to="/incidents">异常上报</RouterLink>
        <RouterLink to="/inspections">巡检执行</RouterLink>
        <RouterLink to="/repairs">维护协作</RouterLink>
        <RouterLink to="/recovery">复检</RouterLink>
        <RouterLink to="/alerts">风险中心</RouterLink>
        <RouterLink to="/profiles">设备档案</RouterLink>
      </nav>
    </aside>
    <main class="main">
      <RouterView />
    </main>
  </div>
</template>
