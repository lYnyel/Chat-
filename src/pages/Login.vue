<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'

const username = ref('')
const password = ref('')
const isLogin = ref(true)

const router = useRouter()
const handleSubmit = async () => {
  const endpoint = isLogin.value ? '/login' : '/register'

  try {
    const res = await fetch(`http://localhost:8080${endpoint}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        username: username.value,
        password: password.value,
      }),
    })

    if (res.ok) {
      const data = await res.json()
      console.log('✅ Успех:', data)
      localStorage.setItem('username', username.value)
      router.push('/chat')
    } else {
      const err = await res.text()
      alert('❌ Error: ' + err)
    }
  } catch (error) {
    console.error('Ошибка сети:', error)
    alert('⚠️ Сервер недоступен')
  }
}
</script>

<template>
  <div class="auth-container">
    <h2>{{ isLogin ? 'Вход' : 'Регистрация' }}</h2>
    <form @submit.prevent="handleSubmit">
      <input v-model="username" type="text" placeholder="Введите имя пользователя" required />

      <input v-model="password" type="password" placeholder="Введите пароль" required />

      <button type="submit">{{ isLogin ? 'Войти' : 'Зарегистрироваться' }}</button>
    </form>
    <p class="toggle-text">
      {{ isLogin ? 'Нет аккаунта?' : 'Уже есть аккаунт?' }}
      <span @click="isLogin = !isLogin">{{ isLogin ? 'Регистрация' : 'Войти' }} </span>
    </p>
  </div>
</template>

<style scoped>
.auth-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100vh;
  gap: 1rem;
}

form {
  display: flex;
  flex-direction: column;
  gap: 0.8rem;
  width: 250px;
}

input {
  padding: 10px;
  border: 1px solid #ccc;
  border-radius: 8px;
}

button {
  background: #3b459c;
  color: white;
  border: none;
  padding: 10px;
  border-radius: 8px;
  cursor: pointer;
}

button:hover {
  background: #9885ff;
}

.toggle-text {
  font-size: 0.9rem;
  color: #666;
}

.toggle-text span {
  color: #6c8ccf;
  cursor: pointer;
  margin-left: 5px;
}
</style>
