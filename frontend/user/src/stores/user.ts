import { defineStore } from 'pinia'
import { ref } from 'vue'
import { clearToken, getToken, setToken } from '@/api/request'

const ID_KEY = 'sky_user_id'
const OPENID_KEY = 'sky_user_openid'

// 用户端登录态，持久化到 uni storage。
export const useUserStore = defineStore('user', () => {
  const token = ref(getToken())
  const userId = ref<number>(uni.getStorageSync(ID_KEY) || 0)
  const openid = ref<string>(uni.getStorageSync(OPENID_KEY) || '')

  function setLogin(payload: { token: string; id: number; openid: string }) {
    token.value = payload.token
    userId.value = payload.id
    openid.value = payload.openid
    setToken(payload.token)
    uni.setStorageSync(ID_KEY, payload.id)
    uni.setStorageSync(OPENID_KEY, payload.openid)
  }

  function logout() {
    token.value = ''
    userId.value = 0
    openid.value = ''
    clearToken()
    uni.removeStorageSync(ID_KEY)
    uni.removeStorageSync(OPENID_KEY)
  }

  function isLogin() {
    return !!token.value
  }

  return { token, userId, openid, setLogin, logout, isLogin }
})
