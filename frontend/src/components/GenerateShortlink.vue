<script setup>
import { ref } from 'vue'
import axios from 'axios'

const longURL = ref('')
const shortURL = ref('')
const loading = ref(false)
const message = ref('')
const messageType = ref('') // success, error, info

// 生成短链接
const generateShortlink = async () => {
  if (!longURL.value.trim()) {
    showMessage('请输入有效的URL地址', 'error')
    return
  }

  // 简单的URL格式验证
  try {
    new URL(longURL.value)
  } catch (e) {
    // 尝试添加http://前缀
    try {
      new URL('http://' + longURL.value)
      longURL.value = 'http://' + longURL.value
    } catch (e) {
      showMessage('URL格式不正确，请检查输入', 'error')
      return
    }
  }

  loading.value = true
  message.value = ''
  shortURL.value = ''

  try {
    const response = await axios.get('/api/generate', {
      params: {
        url: longURL.value
      }
    })

    if (response.data && response.data.success) {
      shortURL.value = response.data.shortURL
      showMessage('短链接生成成功！', 'success')
    } else {
      showMessage(response.data?.message || '生成失败，请稍后重试', 'error')
    }
  } catch (error) {
    showMessage('网络错误，请检查后端服务是否运行', 'error')
    console.error('Generate shortlink error:', error)
  } finally {
    loading.value = false
  }
}

// 复制短链接
const copyToClipboard = async () => {
  if (!shortURL.value) return

  try {
    await navigator.clipboard.writeText(shortURL.value)
    showMessage('短链接已复制到剪贴板！', 'success')
  } catch (err) {
    // 降级方案：选中输入框内容
    const input = document.getElementById('shortlink-input')
    if (input) {
      input.select()
      document.execCommand('copy')
      showMessage('短链接已复制到剪贴板！', 'success')
    } else {
      showMessage('复制失败，请手动复制', 'error')
    }
  }
}

// 清空输入
const clearInput = () => {
  longURL.value = ''
  shortURL.value = ''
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
</script>

<template>
  <div class="generate-container">
    <div class="card">
      <h2 class="card-title">生成短链接</h2>
      <p class="card-description">输入长链接，一键生成短链接</p>

      <!-- 输入表单 -->
      <div class="input-group">
        <input
          v-model="longURL"
          type="text"
          placeholder="请输入要缩短的URL"
          class="url-input"
          :disabled="loading"
          @keyup.enter="generateShortlink"
        />
        <button
          class="generate-button"
          @click="generateShortlink"
          :disabled="loading || !longURL.trim()"
        >
          <span v-if="loading" class="loading-spinner"></span>
          {{ loading ? '生成中...' : '生成短链接' }}
        </button>
        <button
          class="clear-button"
          @click="clearInput"
          :disabled="loading || !longURL.trim()"
        >
          清空
        </button>
      </div>

      <!-- 生成结果 -->
      <div v-if="shortURL" class="result-group">
        <div class="result-label">生成的短链接：</div>
        <div class="result-input-group">
          <input
            id="shortlink-input"
            :value="shortURL"
            type="text"
            class="result-input"
            readonly
          />
          <button
            class="copy-button"
            @click="copyToClipboard"
            title="复制到剪贴板"
          >
            📋 复制
          </button>
        </div>
      </div>

      <!-- 消息提示 -->
      <div v-if="message" :class="['message', messageType]">
        {{ message }}
      </div>

      <!-- 操作提示 -->
      <div class="tips">
        <p>💡 使用提示：</p>
        <ul>
          <li>生成的短链接有效期为30天</li>
          <li>支持HTTP和HTTPS协议</li>
          <li>如果URL没有协议前缀，系统会自动添加http://</li>
        </ul>
      </div>
    </div>
  </div>
</template>

<style scoped>
.generate-container {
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
  margin-bottom: 2rem;
}

.url-input {
  padding: 1rem 1.2rem;
  font-size: 1rem;
  border: 2px solid #e0e0e0;
  border-radius: 12px;
  outline: none;
  transition: all 0.3s ease;
  background: white;
}

.url-input:focus {
  border-color: #4a6cf7;
  box-shadow: 0 0 0 3px rgba(74, 108, 247, 0.1);
}

.url-input:disabled {
  background: #f5f5f5;
  cursor: not-allowed;
}

.generate-button {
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

.generate-button:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 6px 20px rgba(74, 108, 247, 0.3);
}

.generate-button:disabled {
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

.result-group {
  margin-bottom: 1.5rem;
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

.result-label {
  font-size: 0.9rem;
  color: #666;
  margin-bottom: 0.5rem;
  font-weight: 500;
}

.result-input-group {
  display: flex;
  gap: 1rem;
}

.result-input {
  flex: 1;
  padding: 0.8rem 1rem;
  font-size: 0.9rem;
  border: 2px solid #e0e0e0;
  border-radius: 10px;
  background: #f9f9f9;
  color: #4a6cf7;
  font-weight: 600;
}

.copy-button {
  padding: 0.8rem 1.2rem;
  font-size: 0.9rem;
  color: #4a6cf7;
  background: white;
  border: 2px solid #4a6cf7;
  border-radius: 10px;
  cursor: pointer;
  transition: all 0.3s ease;
  white-space: nowrap;
}

.copy-button:hover {
  background: #4a6cf7;
  color: white;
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

.tips {
  background: rgba(255, 193, 7, 0.05);
  border: 1px solid rgba(255, 193, 7, 0.2);
  border-radius: 12px;
  padding: 1rem;
}

.tips p {
  margin: 0 0 0.5rem 0;
  font-size: 0.9rem;
  color: #f57c00;
  font-weight: 500;
}

.tips ul {
  margin: 0;
  padding-left: 1.5rem;
  font-size: 0.85rem;
  color: #666;
}

.tips li {
  margin-bottom: 0.25rem;
}

@media (max-width: 768px) {
  .card {
    padding: 1.5rem;
  }

  .input-group {
    gap: 0.75rem;
  }

  .result-input-group {
    flex-direction: column;
  }

  .copy-button {
    width: 100%;
  }
}
</style>