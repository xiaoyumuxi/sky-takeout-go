import { defineStore } from 'pinia'
import { ref } from 'vue'

const TOKEN_KEY = 'sky_admin_token'
const NAME_KEY = 'sky_admin_name'
const USERNAME_KEY = 'sky_admin_username'
const ID_KEY = 'sky_admin_id'

// 管理端登录态，持久化到 localStorage。
export const useUserStore = defineStore('user', () => {
  const token = ref(localStorage.getItem(TOKEN_KEY) || '')
  const name = ref(localStorage.getItem(NAME_KEY) || '')
  const username = ref(localStorage.getItem(USERNAME_KEY) || '')
  const employeeId = ref(Number(localStorage.getItem(ID_KEY) || 0))

  function setLogin(payload: { token: string; name: string; userName: string; id: number }) {
    token.value = payload.token
    name.value = payload.name
    username.value = payload.userName
    employeeId.value = payload.id
    localStorage.setItem(TOKEN_KEY, payload.token)
    localStorage.setItem(NAME_KEY, payload.name)
    localStorage.setItem(USERNAME_KEY, payload.userName)
    localStorage.setItem(ID_KEY, String(payload.id))
  }

  function reset() {
    token.value = ''
    name.value = ''
    username.value = ''
    employeeId.value = 0
    localStorage.removeItem(TOKEN_KEY)
    localStorage.removeItem(NAME_KEY)
    localStorage.removeItem(USERNAME_KEY)
    localStorage.removeItem(ID_KEY)
  }

  return { token, name, username, employeeId, setLogin, reset }
})
