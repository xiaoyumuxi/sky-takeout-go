import request from './request'

// 文件上传：multipart/form-data，字段名 file，返回图片 URL（data 为字符串）。
export const uploadFile = (file: File) => {
  const form = new FormData()
  form.append('file', file)
  return request<string>({
    url: '/admin/common/upload',
    method: 'post',
    data: form,
    headers: { 'Content-Type': 'multipart/form-data' },
  })
}
