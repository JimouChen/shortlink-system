<script setup>
import { ref } from 'vue'
import axios from 'axios'

const shortCode = ref('')
const loading = ref(false)
const message = ref('')
const messageType = ref('') // success, error, info
const redirectURL = ref('')
const showResult = ref(false)

// 测试短链接
const testRedirect = () => {
  if (!shortCode.value.trim()) {
    showMessage('请输入短链接码', 'error')
    return
  }

  loading.value = true
  message.value = ''
  showResult.value = false
  redirectURL.value = ''

  // 实际调用后端API获取短链接对应的长链接
  axios.get(`/api/redirect/${shortCode.value.trim()}`)
    .then(response => {
      loading.value = false
      
      if (response.data && response.data.success) {
        redirectURL.value = response.data.url
        showResult.value = true
        showMessage('短链接查询成功！', 'success')
      } else {
        showMessage(response.data?.message || '短链接不存在或已过期', 'error')
      }
    })
    .catch(error => {
      loading.value = false
      console.error('查询短链接失败:', error)
      showMessage('查询失败，请检查网络连接或后端服务', 'error')
    })
}

// 访问短链接
const visitShortlink = () => {
  if (redirectURL.value) {
    window.open(redirectURL.value, '_blank')
    showMessage('正在跳转到目标页面...', 'info')
  }
}

// 复制完整短链接
const copyFullShortlink = async () => {
  const fullShortlink = `http://localhost:8080/r/${shortCode.value.trim()}`
  
  try {
    await navigator.clipboard.writeText(fullShortlink)
    showMessage('短链接已复制到剪贴板！', 'success')
  } catch (err) {
    showMessage('复制失败，请手动复制', 'error')
  }
}

// 清空输入
const clearInput = () => {
  shortCode.value = ''
  redirectURL.value = ''
  showResult.value = false
  message.value = ''
}

// 显示消息
const showMessage = (msg, type) => {
  message.value = msg
  messageType.value = type

  // 3秒后自动清除消息
  setTimeout(() => {
    message.value = ''
  }, 3000)
}

// 自动填充示例短链接码
const fillExample = (code) => {
  shortCode.value = code
}
</script>

<template>
  <div class="redirect-container">
    <div class="card">
      <h2 class="card-title">测试短链接</h2>
      <p class="card-description">输入短链接码，测试重定向功能</p>

      <!-- 输入表单 -->
      <div class="input-group">
        <div class="input-wrapper">
          <span class="url-prefix">http://localhost:8080/r/</span>
          <input
            v-model="shortCode"
            type="text"
            placeholder="输入短链接码"
            class="shortcode-input"
            :disabled="loading"
            @keyup.enter="testRedirect"
          />
        </div>
        <button
          class="test-button"
          @click="testRedirect"
          :disabled="loading || !shortCode.trim()"
        >
          <span v-if="loading" class="loading-spinner"></span>
          {{ loading ? '查询中...' : '测试重定向' }}
        </button>
        <button
          class="clear-button"
          @click="clearInput"
          :disabled="loading"
        >
          清空
        </button>
      </div>

      <!-- 示例短链接 -->
      <div class="examples">
        <p class="examples-label">示例短链接码：</p>
        <div class="examples-list">
          <button
            class="example-button"
            @click="fillExample('NyPeNy')"
            :disabled="loading"
          >
            NyPeNy
          </button>
        </div>
      </div>

      <!-- 查询结果 -->
      <div v-if="showResult" class="result-section">
        <h3 class="result-title">查询结果</h3>
        
        <div class="result-item">
          <span class="result-label">短链接码：</span>
          <span class="result-value">{{ shortCode }}</span>
        </div>
        
        <div class="result-item">
          <span class="result-label">完整短链接：</span>
          <div class="result-value with-action">
            <code class="shortlink-code">http://localhost:8080/r/{{ shortCode }}</code>
            <button
              class="copy-action"
              @click="copyFullShortlink"
              title="复制短链接"
            >
              📋
            </button>
          </div>
        </div>
        
        <div class="result-item">
          <span class="result-label">目标URL：</span>
          <a
            :href="redirectURL"
            :title="redirectURL"
            target="_blank"
            rel="noopener noreferrer"
            class="result-value url-link"
            @click.stop="visitShortlink"
          >
            {{ redirectURL }}
          </a>
        </div>
        
        <div class="action-buttons">
          <button
            class="visit-button"
            @click="visitShortlink"
          >
            🔗 访问目标页面
          </button>
          <button
            class="test-another-button"
            @click="clearInput"
          >
            测试另一个
          </button>
        </div>
      </div>

      <!-- 消息提示 -->
      <div v-if="message" :class="['message', messageType]">
        {{ message }}
      </div>

      <!-- 工作原理说明 -->
      <div class="working-principle">
        <h3 class="principle-title">💡 短链接工作原理</h3>
        <div class="principle-steps">
          <div class="step-item">
            <div class="step-number">1</div>
            <div class="step-content">
              <p>用户访问短链接 <code>http://localhost:8080/r/xxxxxx</code></p>
            </div>
          </div>
          <div class="step-arrow">↓</div>
          <div class="step-item">
            <div class="step-number">2</div>
            <div class="step-content">
              <p>服务器查询Redis获取对应的长链接</p>
            </div>
          </div>
          <div class="step-arrow">↓</div>
          <div class="step-item">
            <div class="step-number">3</div>
            <div class="step-content">
              <p>服务器返回301重定向到原始长链接</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.redirect-container {
  width: 100%;
  max-width: 800px;
}

.card {
  background: rgba(255, 255, 255, 0.95);
  border-radius: 20px;
  padding: 2rem;
  box-shadow: 0 10px 30px rgba(0, 0, 0, 0.1);
  backdrop-filter: blur(10px);
}

.card-title {
  font-size: 1.8rem;
  color: #333;
  margin: 0 0 0.5rem 0;
  text-align: center;
}

.card-description {
  font-size: 1rem;
  color: #666;
  margin: 0 0 2rem 0;
  text-align: center;
}

.input-group {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  margin-bottom: 1.5rem;
}

.input-wrapper {
  display: flex;
  align-items: center;
  border: 2px solid #e0e0e0;
  border-radius: 12px;
  overflow: hidden;
  transition: all 0.3s ease;
}

.input-wrapper:focus-within {
  border-color: #4a6cf7;
  box-shadow: 0 0 0 3px rgba(74, 108, 247, 0.1);
}

.url-prefix {
  padding: 1rem 0.5rem 1rem 1.2rem;
  font-size: 1rem;
  color: #999;
  background: #f9f9f9;
  border-right: 1px solid #e0e0e0;
  white-space: nowrap;
}

.shortcode-input {
  flex: 1;
  padding: 1rem;
  font-size: 1rem;
  border: none;
  outline: none;
  background: white;
  font-family: 'Courier New', monospace;
  font-weight: 600;
  color: #333;
}

.shortcode-input:disabled {
  background: #f5f5f5;
  cursor: not-allowed;
}

.test-button {
  padding: 1rem 2rem;
  font-size: 1rem;
  font-weight: 600;
  color: white;
  background: linear-gradient(135deg, #4a6cf7 0%, #5c8eff 100%);
  border: none;
  border-radius: 12px;
  cursor: pointer;
  transition: all 0.3s ease;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
}

.test-button:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 6px 20px rgba(74, 108, 247, 0.3);
}

.test-button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.clear-button {
  padding: 0.8rem 1.5rem;
  font-size: 0.9rem;
  color: #666;
  background: #f0f0f0;
  border: none;
  border-radius: 10px;
  cursor: pointer;
  transition: all 0.3s ease;
  align-self: flex-start;
}

.clear-button:hover:not(:disabled) {
  background: #e0e0e0;
}

.loading-spinner {
  width: 16px;
  height: 16px;
  border: 2px solid rgba(255, 255, 255, 0.3);
  border-radius: 50%;
  border-top-color: white;
  animation: spin 1s ease-in-out infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.examples {
  margin-bottom: 2rem;
  padding: 1rem;
  background: rgba(240, 244, 248, 0.7);
  border-radius: 12px;
}

.examples-label {
  font-size: 0.9rem;
  color: #666;
  margin: 0 0 0.75rem 0;
  font-weight: 500;
}

.examples-list {
  display: flex;
  gap: 0.75rem;
  flex-wrap: wrap;
}

.example-button {
  padding: 0.5rem 1rem;
  font-size: 0.85rem;
  background: white;
  border: 1px solid #e0e0e0;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.3s ease;
  font-family: 'Courier New', monospace;
  color: #4a6cf7;
}

.example-button:hover:not(:disabled) {
  background: #4a6cf7;
  color: white;
  border-color: #4a6cf7;
}

.example-button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.result-section {
  margin-bottom: 2rem;
  padding: 1.5rem;
  background: rgba(74, 108, 247, 0.05);
  border-radius: 15px;
  border: 1px solid rgba(74, 108, 247, 0.2);
  animation: fadeIn 0.5s ease;
}

@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.result-title {
  font-size: 1.2rem;
  color: #333;
  margin: 0 0 1.5rem 0;
  text-align: center;
}

.result-item {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  margin-bottom: 1rem;
}

.result-item:last-child {
  margin-bottom: 0;
}

.result-label {
  font-size: 0.85rem;
  color: #666;
  font-weight: 500;
}

.result-value {
  font-size: 1rem;
  color: #333;
  word-break: break-all;
}

.result-value.with-action {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  flex-wrap: wrap;
}

.shortlink-code {
  background: #f5f5f5;
  padding: 0.25rem 0.5rem;
  border-radius: 6px;
  font-family: 'Courier New', monospace;
  font-size: 0.9rem;
  color: #4a6cf7;
}

.copy-action {
  padding: 0.25rem 0.5rem;
  background: white;
  border: 1px solid #e0e0e0;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.3s ease;
  font-size: 1rem;
}

.copy-action:hover {
  background: #f0f0f0;
}

.url-link {
  color: #4a6cf7;
  text-decoration: none;
  transition: all 0.3s ease;
  word-break: break-all;
}

.url-link:hover {
  text-decoration: underline;
  color: #3a5ce7;
}

.action-buttons {
  display: flex;
  gap: 1rem;
  margin-top: 1.5rem;
  justify-content: center;
}

.visit-button, .test-another-button {
  padding: 0.8rem 1.5rem;
  font-size: 0.9rem;
  border: none;
  border-radius: 10px;
  cursor: pointer;
  transition: all 0.3s ease;
  font-weight: 500;
}

.visit-button {
  background: linear-gradient(135deg, #4a6cf7 0%, #5c8eff 100%);
  color: white;
}

.visit-button:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 15px rgba(74, 108, 247, 0.3);
}

.test-another-button {
  background: #f0f0f0;
  color: #666;
}

.test-another-button:hover {
  background: #e0e0e0;
}

.message {
  padding: 1rem;
  border-radius: 10px;
  font-size: 0.9rem;
  margin-bottom: 1.5rem;
  text-align: center;
  animation: slideIn 0.3s ease;
}

@keyframes slideIn {
  from {
    opacity: 0;
    transform: translateY(-10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.message.success {
  background: rgba(72, 187, 120, 0.1);
  color: #2e7d32;
  border: 1px solid rgba(72, 187, 120, 0.3);
}

.message.error {
  background: rgba(229, 57, 53, 0.1);
  color: #c62828;
  border: 1px solid rgba(229, 57, 53, 0.3);
}

.message.info {
  background: rgba(33, 150, 243, 0.1);
  color: #1565c0;
  border: 1px solid rgba(33, 150, 243, 0.3);
}

.working-principle {
  margin-top: 2rem;
  padding: 1.5rem;
  background: rgba(255, 193, 7, 0.05);
  border-radius: 15px;
  border: 1px solid rgba(255, 193, 7, 0.2);
}

.principle-title {
  font-size: 1rem;
  color: #f57c00;
  margin: 0 0 1rem 0;
  text-align: center;
}

.principle-steps {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.5rem;
}

.step-item {
  display: flex;
  align-items: center;
  gap: 1rem;
  width: 100%;
  max-width: 400px;
}

.step-number {
  width: 24px;
  height: 24px;
  background: #4a6cf7;
  color: white;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 0.8rem;
  font-weight: 600;
  flex-shrink: 0;
}

.step-content {
  flex: 1;
}

.step-content p {
  margin: 0;
  font-size: 0.85rem;
  color: #666;
}

.step-arrow {
  color: #999;
  font-size: 1rem;
}

code {
  font-family: 'Courier New', monospace;
  background: #f5f5f5;
  padding: 0.15rem 0.3rem;
  border-radius: 4px;
  font-size: 0.9em;
}

@media (max-width: 768px) {
  .card {
    padding: 1.5rem;
  }

  .url-prefix {
    padding: 0.8rem 0.5rem 0.8rem 1rem;
    font-size: 0.9rem;
  }

  .shortcode-input {
    padding: 0.8rem;
    font-size: 0.9rem;
  }

  .action-buttons {
    flex-direction: column;
  }

  .visit-button, .test-another-button {
    width: 100%;
  }
}
</style>