// 后端基础地址。
// H5 开发环境走 vite 代理，用相对路径即可；
// 其它平台（微信小程序/App）无法用相对路径，需填后端地址
// （开发时在微信开发者工具勾选「不校验合法域名」）。
// 用 uni 注入的 UNI_PLATFORM 编译期常量区分，避免条件编译注释导致 tsc 重复声明报错。
export const BASE_URL = process.env.UNI_PLATFORM === 'h5' ? '' : 'http://localhost:8080'
