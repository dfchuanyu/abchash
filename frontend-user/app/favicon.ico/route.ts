import { ImageResponse } from 'next/og'
import { renderLogoIcon } from './render'

export const runtime = 'nodejs'

const ICON_SIZES = [16, 32, 48, 64] as const

type IcoPngImage = {
  size: number
  bytes: Uint8Array
}

function buildIco(images: IcoPngImage[]) {
  const headerSize = 6
  const entrySize = 16
  let offset = headerSize + entrySize * images.length
  const totalSize = offset + images.reduce((sum, img) => sum + img.bytes.length, 0)

  const out = new Uint8Array(totalSize)
  const view = new DataView(out.buffer)

  // ICONDIR
  view.setUint16(0, 0, true) // reserved
  view.setUint16(2, 1, true) // type (1 = icon)
  view.setUint16(4, images.length, true) // count

  images.forEach((img, i) => {
    const entryOffset = headerSize + entrySize * i
    const w = img.size >= 256 ? 0 : img.size
    const h = img.size >= 256 ? 0 : img.size

    // ICONDIRENTRY
    view.setUint8(entryOffset + 0, w)
    view.setUint8(entryOffset + 1, h)
    view.setUint8(entryOffset + 2, 0) // color count
    view.setUint8(entryOffset + 3, 0) // reserved
    view.setUint16(entryOffset + 4, 1, true) // planes
    view.setUint16(entryOffset + 6, 32, true) // bit count
    view.setUint32(entryOffset + 8, img.bytes.length, true) // bytes in res
    view.setUint32(entryOffset + 12, offset, true) // image offset

    out.set(img.bytes, offset)
    offset += img.bytes.length
  })

  return out
}

export async function GET() {
  const images = await Promise.all(
    ICON_SIZES.map(async (size) => {
      const png = await new ImageResponse(renderLogoIcon(size), {
        width: size,
        height: size,
      }).arrayBuffer()

      return { size, bytes: new Uint8Array(png) }
    }),
  )

  const icoBytes = buildIco(images)

  return new Response(icoBytes, {
    headers: {
      'Content-Type': 'image/x-icon',
      'Cache-Control': 'public, max-age=86400',
    },
  })
}

