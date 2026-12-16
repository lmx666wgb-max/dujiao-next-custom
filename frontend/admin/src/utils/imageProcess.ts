/**
 * 后台上传前的浏览器端图片处理（P1-1）
 *
 * JPEG / WebP / PNG：
 *  - 最长边 > 2560 或体积 > 1.5MB 时，用 canvas 等比缩到最长边 2560 后重新编码；
 *  - JPEG 质量 0.85，WebP 质量 0.9，PNG 保持透明（不传质量参数）；
 *  - 小图原样上传，不重新编码；
 *  - canvas 重绘会按 EXIF 方向摆正并清除 EXIF/GPS 元数据；
 *  - 压缩失败或浏览器不支持该格式编码时回退原图，不阻断上传。
 * GIF（保留动图）、ICO、SVG 不处理，原样上传。
 */

export const IMAGE_PROCESS_MAX_EDGE = 2560
export const IMAGE_COMPRESS_THRESHOLD_BYTES = Math.floor(1.5 * 1024 * 1024)

export interface ProcessedImage {
  file: File
  compressed: boolean
}

interface DecodedImage {
  source: CanvasImageSource
  width: number
  height: number
  release: () => void
}

function loadImageElement(file: File): Promise<HTMLImageElement | null> {
  return new Promise((resolve) => {
    const url = URL.createObjectURL(file)
    const img = new Image()
    img.onload = () => {
      URL.revokeObjectURL(url)
      resolve(img)
    }
    img.onerror = () => {
      URL.revokeObjectURL(url)
      resolve(null)
    }
    img.src = url
  })
}

async function decodeImage(file: File): Promise<DecodedImage | null> {
  if (typeof createImageBitmap === 'function') {
    try {
      const bitmap = await createImageBitmap(file, { imageOrientation: 'from-image' })
      return {
        source: bitmap,
        width: bitmap.width,
        height: bitmap.height,
        release: () => bitmap.close(),
      }
    } catch {
      try {
        const bitmap = await createImageBitmap(file)
        return {
          source: bitmap,
          width: bitmap.width,
          height: bitmap.height,
          release: () => bitmap.close(),
        }
      } catch {
        // 落到 <img> 解码兜底
      }
    }
  }
  const img = await loadImageElement(file)
  if (!img || !img.naturalWidth || !img.naturalHeight) return null
  return {
    source: img,
    width: img.naturalWidth,
    height: img.naturalHeight,
    release: () => {},
  }
}

function extensionOf(name: string): string {
  const index = name.lastIndexOf('.')
  return index >= 0 ? name.slice(index).toLowerCase() : ''
}

function canvasToBlob(canvas: HTMLCanvasElement, type: string, quality?: number): Promise<Blob | null> {
  return new Promise((resolve) => {
    canvas.toBlob((blob) => resolve(blob), type, quality)
  })
}

export async function processImageForUpload(file: File): Promise<ProcessedImage> {
  const ext = extensionOf(file.name)
  let targetType = ''
  let quality: number | undefined
  switch (ext) {
    case '.jpg':
    case '.jpeg':
      targetType = 'image/jpeg'
      quality = 0.85
      break
    case '.webp':
      targetType = 'image/webp'
      quality = 0.9
      break
    case '.png':
      targetType = 'image/png'
      break
    default:
      // GIF 保留动图，ICO / SVG 为图标矢量格式，均不处理
      return { file, compressed: false }
  }

  const decoded = await decodeImage(file)
  if (!decoded) return { file, compressed: false }

  try {
    const longestEdge = Math.max(decoded.width, decoded.height)
    const needsResize = longestEdge > IMAGE_PROCESS_MAX_EDGE
    const needsReencode = needsResize || file.size > IMAGE_COMPRESS_THRESHOLD_BYTES
    if (!needsReencode) return { file, compressed: false }

    const scale = needsResize ? IMAGE_PROCESS_MAX_EDGE / longestEdge : 1
    const targetWidth = Math.max(1, Math.round(decoded.width * scale))
    const targetHeight = Math.max(1, Math.round(decoded.height * scale))

    const canvas = document.createElement('canvas')
    canvas.width = targetWidth
    canvas.height = targetHeight
    const ctx = canvas.getContext('2d')
    if (!ctx) return { file, compressed: false }
    if (targetType === 'image/jpeg') {
      // JPEG 不支持透明，先铺白底避免透明区域变黑
      ctx.fillStyle = '#ffffff'
      ctx.fillRect(0, 0, targetWidth, targetHeight)
    }
    ctx.drawImage(decoded.source, 0, 0, targetWidth, targetHeight)

    const blob = await canvasToBlob(canvas, targetType, quality)
    // 释放 canvas 占用（移动端 Safari 内存敏感）
    canvas.width = 0
    canvas.height = 0
    if (!blob || blob.size === 0) return { file, compressed: false }
    // 浏览器不支持编码 WebP 时会返回 PNG/JPEG，这种情况直接放弃压缩，保持原格式
    if (targetType === 'image/webp' && blob.type !== 'image/webp') {
      return { file, compressed: false }
    }
    // 尺寸没变、文件反而更大时保留原图
    if (!needsResize && blob.size >= file.size) {
      return { file, compressed: false }
    }
    const processed = new File([blob], file.name, {
      type: targetType,
      lastModified: file.lastModified || Date.now(),
    })
    return { file: processed, compressed: true }
  } catch {
    return { file, compressed: false }
  } finally {
    decoded.release()
  }
}