interface ImageLoaderParams {
  src: string
  width: number
  quality?: number
}

/**
 * Custom image loader that bypasses Next.js Image Optimization for uploaded files.
 * Uploaded images are served directly by nginx (with 7-day cache), so no need
 * for _next/image optimization. Static images in /images/ still get optimized.
 */
export default function imageLoader({ src, width, quality }: ImageLoaderParams): string {
  // Uploaded files: serve directly via nginx → backend proxy
  if (src.startsWith('/uploads/')) {
    return src
  }

  // Everything else: use Next.js built-in image optimization
  const params = new URLSearchParams()
  params.set('url', src)
  params.set('w', width.toString())
  params.set('q', (quality || 75).toString())
  return `/_next/image?${params.toString()}`
}
