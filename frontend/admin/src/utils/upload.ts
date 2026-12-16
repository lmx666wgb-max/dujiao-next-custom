import { adminAPI } from '@/api/admin'
import { processImageForUpload } from './imageProcess'

export const DEFAULT_UPLOAD_MAX_SIZE_BYTES = 10 * 1024 * 1024
export const DEFAULT_UPLOAD_MAX_WIDTH = 4096
export const DEFAULT_UPLOAD_MAX_HEIGHT = 4096
export const DEFAULT_UPLOAD_EXTENSIONS = ['.jpg', '.jpeg', '.png', '.gif', '.webp', '.ico']

export const UPLOAD_ACCEPT = 'image/*,.ico'

export interface UploadPolicy {
  max_size: number
  max_width: number
  max_height: number
  allowed_types: string[]
  allowed_extensions: string[]
}

export function formatFileSizeLimit(bytes: number): string {
  if (bytes >= 1024 * 1024) {
    return `${Math.floor(bytes / 1024 / 1024)} MB`
  }
  if (bytes >= 1024) {
    return `${Math.floor(bytes / 1024)} KB`
  }
  return `${bytes} B`
}

export function splitFilesBySize(files: File[], maxSize = DEFAULT_UPLOAD_MAX_SIZE_BYTES) {
  const accepted: File[] = []
  const rejected: File[] = []
  files.forEach((file) => {
    if (file.size > maxSize) {
      rejected.push(file)
    } else {
      accepted.push(file)
    }
  })
  return { accepted, rejected }
}

function normalizeUploadPolicy(raw: any): UploadPolicy {
  const maxSize = Number(raw?.max_size)
  const maxWidth = Number(raw?.max_width)
  const maxHeight = Number(raw?.max_height)
  const extensions = Array.isArray(raw?.allowed_extensions)
    ? raw.allowed_extensions
        .map((ext: unknown) => String(ext).trim().toLowerCase())
        .filter((ext: string) => ext.startsWith('.') && ext.length > 1)
    : []
  const types = Array.isArray(raw?.allowed_types)
    ? raw.allowed_types.map((type: unknown) => String(type).trim().toLowerCase()).filter(Boolean)
    : []
  return {
    max_size: maxSize > 0 ? maxSize : DEFAULT_UPLOAD_MAX_SIZE_BYTES,
    max_width: maxWidth > 0 ? maxWidth : DEFAULT_UPLOAD_MAX_WIDTH,
    max_height: maxHeight > 0 ? maxHeight : DEFAULT_UPLOAD_MAX_HEIGHT,
    allowed_types: types.length > 0
      ? types
      : ['image/jpeg', 'image/png', 'image/gif', 'image/webp', 'image/x-icon'],
    allowed_extensions: extensions.length > 0 ? extensions : DEFAULT_UPLOAD_EXTENSIONS,
  }
}

let cachedPolicy: UploadPolicy | null = null
let pendingPolicy: Promise<UploadPolicy> | null = null

/** 读取服务端公开的上传限制（缓存一次，失败时回退默认值且不长期缓存） */
export async function getUploadPolicy(): Promise<UploadPolicy> {
  if (cachedPolicy) return cachedPolicy
  if (!pendingPolicy) {
    pendingPolicy = adminAPI.getPublicConfig()
      .then((res) => {
        cachedPolicy = normalizeUploadPolicy((res.data?.data as any)?.upload)
        return cachedPolicy
      })
      .catch(() => normalizeUploadPolicy(null))
      .finally(() => {
        pendingPolicy = null
      })
  }
  return pendingPolicy
}

export type TranslateFn = (key: string, params?: Record<string, unknown>) => string

export interface UploadRejected {
  file: File
  code: 'tooLarge' | 'processedTooLarge' | 'unsupportedType' | 'heic' | 'dimensions'
  ext?: string
  format?: string
  max?: string
  sizeMB?: string
  width?: number
  height?: number
  maxWidth?: number
  maxHeight?: number
}

export interface PreparedUpload {
  accepted: File[]
  rejected: UploadRejected[]
}

const HEIC_EXTENSIONS: Record<string, string> = {
  '.heic': 'HEIC',
  '.heif': 'HEIF',
  '.avif': 'AVIF',
}

function readImageSize(file: File): Promise<{ width: number; height: number } | null> {
  return new Promise((resolve) => {
    const url = URL.createObjectURL(file)
    const img = new Image()
    img.onload = () => {
      const size = { width: img.naturalWidth, height: img.naturalHeight }
      URL.revokeObjectURL(url)
      resolve(size)
    }
    img.onerror = () => {
      URL.revokeObjectURL(url)
      resolve(null)
    }
    img.src = url
  })
}

const MAX_IMAGE_PROCESS_INPUT_BYTES = 40 * 1024 * 1024

/** 上传前本地预检 + 图片压缩（P1-1）：先按扩展名拦截不支持格式，再压缩 JPEG/PNG/WebP，最后校验大小和尺寸 */
export async function prepareUploadFiles(files: File[], policy: UploadPolicy): Promise<PreparedUpload> {
  const accepted: File[] = []
  const rejected: UploadRejected[] = []

  await Promise.all(files.map(async (file) => {
    const ext = (file.name.includes('.') ? file.name.slice(file.name.lastIndexOf('.')).toLowerCase() : '')
    const unsupportedLabel = HEIC_EXTENSIONS[ext]
    if (unsupportedLabel) {
      rejected.push({ file, code: 'heic', format: unsupportedLabel })
      return
    }
    if (policy.allowed_extensions.length > 0 && (!ext || !policy.allowed_extensions.includes(ext))) {
      rejected.push({ file, code: 'unsupportedType', ext: ext || file.name })
      return
    }

    // 超大原图先拦一道，避免浏览器解码耗尽内存；正常手机照片远低于这个值
    if (file.size > MAX_IMAGE_PROCESS_INPUT_BYTES) {
      rejected.push({ file, code: 'tooLarge', max: formatFileSizeLimit(policy.max_size) })
      return
    }

    let candidate = file
    let compressed = false
    if (['.jpg', '.jpeg', '.png', '.webp'].includes(ext)) {
      const processed = await processImageForUpload(file)
      candidate = processed.file
      compressed = processed.compressed
    }

    if (candidate.size > policy.max_size) {
      if (compressed) {
        rejected.push({
          file,
          code: 'processedTooLarge',
          sizeMB: (candidate.size / 1024 / 1024).toFixed(1),
          max: formatFileSizeLimit(policy.max_size),
        })
      } else {
        rejected.push({ file, code: 'tooLarge', max: formatFileSizeLimit(policy.max_size) })
      }
      return
    }

    // SVG 为矢量图、ICO 最大 256px，无需预检像素尺寸；其余位图读取真实宽高
    if (ext !== '.svg' && ext !== '.ico') {
      const size = await readImageSize(candidate)
      if (size && (size.width > policy.max_width || size.height > policy.max_height)) {
        rejected.push({
          file,
          code: 'dimensions',
          width: size.width,
          height: size.height,
          maxWidth: policy.max_width,
          maxHeight: policy.max_height,
        })
        return
      }
    }
    accepted.push(candidate)
  }))

  return { accepted, rejected }
}

export function describeUploadReject(reject: UploadRejected, translate: TranslateFn): string {
  switch (reject.code) {
    case 'tooLarge':
      return translate('admin.media.errors.fileTooLargeOne', { name: reject.file.name, max: reject.max || '' })
    case 'processedTooLarge':
      return translate('admin.media.errors.processedTooLarge', { name: reject.file.name, size: reject.sizeMB || '' })
    case 'unsupportedType':
      return translate('admin.media.errors.unsupportedType', { ext: reject.ext || '' })
    case 'heic':
      return translate('admin.media.errors.heicUnsupported', { format: reject.format || 'HEIC' })
    case 'dimensions':
      return translate('admin.media.errors.dimensionsTooLarge', {
        name: reject.file.name,
        width: reject.width,
        height: reject.height,
        maxWidth: reject.maxWidth,
        maxHeight: reject.maxHeight,
      })
    default:
      return translate('admin.media.errors.unknownReason')
  }
}