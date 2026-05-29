/// <reference types="@dcloudio/types" />

declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<Record<string, unknown>, Record<string, unknown>, unknown>
  export default component
}

// uni-app 在编译期注入的平台标识常量。
declare const process: {
  env: {
    UNI_PLATFORM?: string
    [key: string]: string | undefined
  }
}

