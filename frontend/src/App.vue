<script setup>
import { ref } from 'vue'
import axios from 'axios'
import GenerateShortlink from './components/GenerateShortlink.vue'
import RedirectTest from './components/RedirectTest.vue'

const activeTab = ref('generate')

// 配置axios基础URL
axios.defaults.baseURL = 'http://localhost:8080'
</script>

<template>
  <div class="app-container">
    <!-- 顶部导航栏 -->
    <header class="app-header">
      <h1 class="app-title">短链接系统</h1>
      <p class="app-subtitle">简单高效的短链接生成与管理</p>
    </header>

    <!-- 标签页导航 -->
    <div class="tab-container">
      <button 
        :class="['tab-button', { active: activeTab === 'generate' }]"
        @click="activeTab = 'generate'"
      >
        生成短链接
      </button>
      <button 
        :class="['tab-button', { active: activeTab === 'redirect' }]"
        @click="activeTab = 'redirect'"
      >
        测试重定向
      </button>
    </div>

    <!-- 主内容区 -->
    <main class="app-main">
      <GenerateShortlink v-if="activeTab === 'generate'" />
      <RedirectTest v-else-if="activeTab === 'redirect'" />
    </main>

    <!-- 底部信息 -->
    <footer class="app-footer">
      <p>© 2025 短链接系统 - 基于 Go Kitex + Redis + Vue 3 构建</p>
      <p>@copyright Neaya</p>
    </footer>
  </div>
</template>

<style scoped>
.app-container {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background: linear-gradient(135deg, #f5f7fa 0%, #c3cfe2 100%);
}

.app-header {
  text-align: center;
  padding: 2rem 1rem;
  background: rgba(255, 255, 255, 0.95);
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
  border-radius: 0 0 20px 20px;
  margin-bottom: 2rem;
}

.app-title {
  font-size: 2.5rem;
  color: #333;
  margin: 0 0 0.5rem 0;
  font-weight: 700;
}

.app-subtitle {
  font-size: 1.1rem;
  color: #666;
  margin: 0;
}

.tab-container {
  display: flex;
  justify-content: center;
  gap: 1rem;
  margin-bottom: 2rem;
}

.tab-button {
  padding: 0.8rem 2rem;
  font-size: 1rem;
  border: none;
  background: rgba(255, 255, 255, 0.8);
  border-radius: 25px;
  cursor: pointer;
  transition: all 0.3s ease;
  font-weight: 500;
  color: #666;
  box-shadow: 0 2px 5px rgba(0, 0, 0, 0.1);
}

.tab-button:hover {
  background: rgba(255, 255, 255, 1);
  transform: translateY(-2px);
  box-shadow: 0 4px 10px rgba(0, 0, 0, 0.15);
}

.tab-button.active {
  background: #4a6cf7;
  color: white;
  box-shadow: 0 4px 15px rgba(74, 108, 247, 0.3);
}

.app-main {
  flex: 1;
  display: flex;
  justify-content: center;
  align-items: flex-start;
  padding: 0 1rem 2rem;
}

.app-footer {
  text-align: center;
  padding: 1.5rem;
  background: rgba(255, 255, 255, 0.9);
  border-radius: 20px 20px 0 0;
  margin-top: auto;
  font-size: 0.9rem;
  color: #666;
}
</style>
