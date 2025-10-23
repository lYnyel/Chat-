<script setup>
import { nextTick, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()
const username = localStorage.getItem('username') || ''
if (!username) router.push('/')

const socket = ref(null)
const messages = ref([{ user: 'System', text: '👋 Weclom to the chat' }])
const newMessage = ref('')
const chatBox = ref(null)
const onlineUsers = ref([])
const getAvatar = (user) => {
  const u = onlineUsers.value.find((u) => u.username === user)
  return u?.avatar || '../public/avatar.jpg'
}

const sendMessage = () => {
  if (!newMessage.value.trim()) return
  const msg = {
    type: 'message',
    user: username,
    text: newMessage.value.trim(),
  }
  socket.value.send(JSON.stringify(msg))
  newMessage.value = ''
}

onMounted(() => {
  const wsUrl = 'ws://localhost:8080/ws'
  socket.value = new WebSocket(wsUrl)

  socket.value.onopen = () => {
    console.log('✅ Connected to the WebSocket')

    socket.value.send(JSON.stringify({ type: 'join', user: username }))
  }

  socket.value.onmessage = (event) => {
    const msg = JSON.parse(event.data)

    if (msg.users) {
      onlineUsers.value = msg.users.map((user) => {
        if (typeof user === 'string') {
          return { username: user, avatar: '../public/avatar.jpg' }
        }
        return user
      })
    }

    if (msg.text) {
      messages.value.push(msg)
      nextTick(() => {
        chatBox.value.scrollTop = chatBox.value.scrollHeight
      })
    }
  }

  socket.value.onclose = () => {
    console.log('❌ Соединение закрыто')
  }
})
</script>

<template>
  <div class="chat-wrapper">
    <div class="chat-container">
      <div class="chat-header">
        <h2>💬 Чат</h2>
        <span class="user">👤 {{ username }}</span>
      </div>

      <div class="chat-box" ref="chatBox">
        <div
          v-for="(msg, index) in messages"
          :key="index"
          class="message"
          :class="{ mine: msg.user === username, system: msg.user === 'System' }"
        >
          <template v-if="msg.user !== 'System'">
            <img :src="getAvatar(msg.user)" alt="" class="avatar" />
            <span class="user">{{ msg.user }}:</span>
            <span class="text">{{ msg.text }}</span>
          </template>
          <template v-else>
            <em class="system">{{ msg.text }}</em>
          </template>
        </div>
      </div>

      <form class="chat-input" @submit.prevent="sendMessage">
        <input
          v-model="newMessage"
          type="text"
          placeholder="Введите сообщение..."
          autocomplete="off"
        />
        <button type="submit">Отправить</button>
      </form>
    </div>

    <div class="sidebar">
      <h3>Онлайн</h3>
      <ul>
        <li v-for="user in onlineUsers" :key="user.username" class="online-user">
          <img :src="avatar" alt="" class="avatar" />
          <span>{{ user.username }}</span>
        </li>
      </ul>
    </div>
  </div>
</template>

<style scoped>
.chat-wrapper {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 20px;
  height: 100vh;
  background: #eef2f3;
}
.chat-container {
  display: flex;
  flex-direction: column;
  width: 600px;
  height: 500px;
  background: #ffffff;
  border: 1px solid #ddd;
  border-radius: 12px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.1);
  overflow: hidden;
}

.chat-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: #9885ff;
  color: white;
  padding: 10px 15px;
  border-bottom: 1px solid #9885ff;
}

.chat-box {
  flex: 1;
  padding: 10px;
  overflow-y: auto;
  background: #f9f9f9;
}

.message {
  padding: 6px 10px;
  margin: 5px 0;
  border-radius: 8px;
  background: #eaeaea;
  max-width: 80%;
  word-wrap: break-word;
}

.message.mine {
  background: #c9c3ee;
  align-self: flex-end;
}

.message.system {
  text-align: center;
  color: #777;
  font-style: italic;
}

.chat-input {
  display: flex;
  border-top: 1px solid #ddd;
}

.chat-input input {
  flex: 1;
  border: none;
  padding: 10px;
  outline: none;
  font-size: 14px;
}

.chat-input button {
  background: #9885ff;
  color: white;
  border: none;
  padding: 10px 15px;
  cursor: pointer;
  font-weight: bold;
}

.chat-input button:hover {
  background: #3b459c;
}

.sidebar {
  background: white;
  border: 1px solid #ddd;
  border-radius: 12px;
  width: 200px;
  height: 470px;
  padding: 15px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.1);
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  justify-content: flex-start;
}

.sidebar ul {
  list-style: none;
  padding: 0;
  margin: 0;
}

.sidebar li {
  margin: 8px 0;
  display: flex;
  align-items: center;
  gap: 8px;
}

.sidebar li::before {
  content: '-';
}

.avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  margin-right: 8px;
  object-fit: cover;
  vertical-align: middle;
}

.online-user {
  display: flex;
  align-items: center;
  margin-bottom: 8px;
}

.message {
  display: flex;
  align-items: flex-start;
  gap: 8px;
}
</style>
